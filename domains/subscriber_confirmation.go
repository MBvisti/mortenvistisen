package domains

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
	"uuid"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5"
	"github.com/mbvlabs/andurel/pkg/auth"
)

const SubscriberEmailVerification = "subscriber_email_verification"

var (
	ErrInvalidSubscriberConfirmation   = errors.New("invalid subscriber confirmation code")
	ErrExpiredSubscriberConfirmation   = errors.New("subscriber confirmation code has expired")
	ErrSubscriberConfirmationEmailDiff = errors.New("subscriber email no longer matches confirmation")
)

type subscriberConfirmationMetadata struct {
	SubscriberID int32  `json:"subscriber_id"`
	Email        string `json:"email"`
}

// ReplaceConfirmationCode must run in a transaction holding the subscriber
// row lock. Token metadata and HMAC match the original application.
func (s Subscribers) ReplaceConfirmationCode(ctx context.Context, subscriber Subscriber, secret string) (string, error) {
	metadata, err := json.Marshal(subscriberConfirmationMetadata{SubscriberID: subscriber.ID, Email: subscriber.Email.String})
	if err != nil {
		return "", err
	}
	// The code identifies the subscriber without an email address. Serialize
	// generation and avoid issuing the same live code to two subscribers.
	if err := s.queries.LockSubscriberConfirmationScope(ctx, SubscriberEmailVerification); err != nil {
		return "", err
	}
	if err := s.queries.DeleteSubscriberConfirmations(ctx, queries.DeleteSubscriberConfirmationsParams{
		Scope: SubscriberEmailVerification, Column2: []byte(fmt.Sprintf(`{"subscriber_id":%d}`, subscriber.ID)),
	}); err != nil {
		return "", err
	}
	var code string
	for range 100 {
		value, err := rand.Int(rand.Reader, big.NewInt(1000000))
		if err != nil {
			return "", err
		}
		code = fmt.Sprintf("%06d", value.Int64())
		exists, err := s.queries.SubscriberConfirmationHashExists(ctx, queries.SubscriberConfirmationHashExistsParams{
			Scope: SubscriberEmailVerification, Hash: auth.HashToken(code, secret),
		})
		if err != nil {
			return "", err
		}
		if !exists {
			break
		}
		code = ""
	}
	if code == "" {
		return "", errors.New("could not generate unique subscriber confirmation code")
	}
	now := time.Now()
	err = s.queries.CreateSubscriberConfirmation(ctx, queries.CreateSubscriberConfirmationParams{
		ID: uuid.New(), CreatedAt: now, Scope: SubscriberEmailVerification,
		ExpiresAt: now.Add(24 * time.Hour), Hash: auth.HashToken(code, secret), MetaData: metadata,
	})
	return code, err
}

// ConfirmCode must run inside a transaction; the token is consumed only when
// the subscriber still has the email address for which it was issued.
func (s Subscribers) ConfirmCode(ctx context.Context, secret, code string) (Subscriber, error) {
	token, err := s.queries.GetSubscriberConfirmation[struct {
		ID        uuid.UUID `andurel:"id"`
		ExpiresAt time.Time `andurel:"expires_at"`
		MetaData  []byte    `andurel:"meta_data"`
	}](ctx, queries.GetSubscriberConfirmationParams{
		Scope: SubscriberEmailVerification, Hash: auth.HashToken(strings.TrimSpace(code), secret),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscriber{}, ErrInvalidSubscriberConfirmation
	}
	if err != nil {
		return Subscriber{}, err
	}
	if !time.Now().Before(token.ExpiresAt) {
		return Subscriber{}, ErrExpiredSubscriberConfirmation
	}
	var metadata subscriberConfirmationMetadata
	if err := json.Unmarshal(token.MetaData, &metadata); err != nil {
		return Subscriber{}, err
	}
	subscriber, err := s.FindForUpdate(ctx, metadata.SubscriberID)
	if errors.Is(err, ErrNotFound) {
		return Subscriber{}, ErrInvalidSubscriberConfirmation
	}
	if err != nil {
		return Subscriber{}, err
	}
	expires, err := s.queries.LockSubscriberConfirmation(ctx, token.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscriber{}, ErrInvalidSubscriberConfirmation
	}
	if err != nil {
		return Subscriber{}, err
	}
	if !time.Now().Before(expires.Time) {
		return Subscriber{}, ErrExpiredSubscriberConfirmation
	}
	if !strings.EqualFold(subscriber.Email.String, metadata.Email) {
		return Subscriber{}, ErrSubscriberConfirmationEmailDiff
	}
	subscriber.IsVerified = sql.NullBool{Bool: true, Valid: true}
	subscriber, err = s.Save(ctx, subscriber)
	if err != nil {
		return Subscriber{}, err
	}
	if err := s.queries.DeleteToken(ctx, token.ID); err != nil {
		return Subscriber{}, err
	}
	return subscriber, nil
}
