package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/emails"
	"mortenvistisen/queue/jobs"

	"github.com/mbvlabs/andurel/pkg/postmand"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

var ErrSubscriberAlreadyVerified = errors.New("subscriber email is already verified")

type SubscriberConfirmation struct {
	transactor                          storage.Transactor
	subscribers                         domains.Subscribers
	queue                               storage.InsertQueue
	signingKey, sender, confirmationURL string
}

func NewSubscriberConfirmation(subscribers domains.Subscribers, transactor storage.Transactor, queue storage.InsertQueue, signingKey, sender, confirmationURL string) SubscriberConfirmation {
	return SubscriberConfirmation{transactor, subscribers, queue, signingKey, sender, confirmationURL}
}

func (s SubscriberConfirmation) Subscribe(ctx context.Context, email, referer string) error {
	return storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		subscribers := s.subscribers.InTx(tx)
		subscriber, err := subscribers.UpsertSubscription(ctx, domains.Subscriber{
			Email:        domains.NullString{String: email, Valid: true},
			SubscribedAt: domains.NullTime{Time: time.Now(), Valid: true},
			Referer:      domains.NullString{String: referer, Valid: referer != ""},
		})
		if err != nil {
			return err
		}
		if subscriber.IsVerified.Bool {
			return nil
		}
		return s.send(ctx, tx, subscribers, subscriber)
	})
}

func (s SubscriberConfirmation) Send(ctx context.Context, id int32) error {
	return storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		subscribers := s.subscribers.InTx(tx)
		subscriber, err := subscribers.FindForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if subscriber.IsVerified.Bool {
			return ErrSubscriberAlreadyVerified
		}
		return s.send(ctx, tx, subscribers, subscriber)
	})
}

func (s SubscriberConfirmation) send(ctx context.Context, tx storage.Tx, subscribers domains.Subscribers, subscriber domains.Subscriber) error {
	code, err := subscribers.ReplaceConfirmationCode(ctx, subscriber, s.signingKey)
	if err != nil {
		return err
	}
	email := emails.SubscriberConfirmation{ConfirmationURL: s.confirmationURL, VerificationCode: code}
	body, err := email.ToHTML()
	if err != nil {
		return fmt.Errorf("render subscriber confirmation email: %w", err)
	}
	text, err := email.ToText()
	if err != nil {
		return fmt.Errorf("render subscriber confirmation text: %w", err)
	}
	_, err = s.queue.InTx(tx).Insert(ctx, jobs.SendTransactionalEmailArgs{Data: postmand.TransactionalData{
		To: subscriber.Email.String, From: s.sender, Subject: "Confirm your email address", HTMLBody: body, TextBody: text,
		Metadata: map[string]string{"subscriber_id": fmt.Sprint(subscriber.ID)},
	}}, nil)
	return err
}

func (s SubscriberConfirmation) Confirm(ctx context.Context, code string) (domains.Subscriber, error) {
	code = strings.TrimSpace(code)
	b := validation.NewBuilder()
	b.Required("code", code)
	if len(code) != 6 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		b.Add("code", "numeric", "must be a 6-digit code")
	}
	if err := b.Err(); err != nil {
		return domains.Subscriber{}, err
	}
	var subscriber domains.Subscriber
	err := storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		var err error
		subscriber, err = s.subscribers.InTx(tx).ConfirmCode(ctx, s.signingKey, code)
		return err
	})
	return subscriber, err
}
