package domains

import (
	"context"
	"database/sql"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type Subscriber struct {
	ID           int32          `andurel:"id"`
	CreatedAt    time.Time      `andurel:"created_at"`
	UpdatedAt    time.Time      `andurel:"updated_at"`
	Email        sql.NullString `andurel:"email"`
	SubscribedAt sql.NullTime   `andurel:"subscribed_at"`
	Referer      sql.NullString `andurel:"referer"`
	IsVerified   sql.NullBool   `andurel:"is_verified"`
}

type Subscribers struct{ queries *queries.Queries }

func NewSubscribers(db storage.Connection) Subscribers { return Subscribers{queries: queries.New(db)} }
func (s Subscribers) InTx(tx storage.Tx) Subscribers {
	return Subscribers{queries: queries.New(storage.Unwrap(tx))}
}

func (s Subscriber) Validate() error {
	return s.validationBuilder().Err()
}

func (s Subscriber) validationBuilder() *validation.ValidationBuilder {
	b := validation.NewBuilder()
	b.Required("email", s.Email.String)
	b.MaxLen("email", s.Email.String, 254)
	b.Email("email", s.Email.String, "must be a valid email address")
	b.Required("subscribedAt", s.SubscribedAt)
	b.MaxLen("referer", s.Referer.String, 2048)
	return b
}

func SubscriberValidationRules() validation.Rules { return (Subscriber{}).validationBuilder().Rules() }
func (s Subscribers) Find(ctx context.Context, id int32) (Subscriber, error) {
	return storage.Row(s.queries.GetSubscriber[Subscriber](ctx, id))
}

func (s Subscribers) FindForUpdate(ctx context.Context, id int32) (Subscriber, error) {
	return storage.Row(s.queries.GetSubscriberForUpdate[Subscriber](ctx, id))
}

func (s Subscribers) Save(ctx context.Context, entity Subscriber) (Subscriber, error) {
	entity.Email.String = NormaliseEmail(entity.Email.String)
	entity.Email.Valid = entity.Email.String != ""
	if err := entity.Validate(); err != nil {
		return Subscriber{}, err
	}
	now := time.Now()
	if entity.ID == 0 {
		return storage.Row(s.queries.CreateSubscriber[Subscriber](ctx, queries.CreateSubscriberParams{
			CreatedAt: now, Email: pgtype.Text{String: entity.Email.String, Valid: entity.Email.Valid},
			SubscribedAt: pgtype.Timestamptz{Time: entity.SubscribedAt.Time, Valid: entity.SubscribedAt.Valid},
			Referer:      pgtype.Text{String: entity.Referer.String, Valid: entity.Referer.Valid},
			IsVerified:   pgtype.Bool{Bool: entity.IsVerified.Bool, Valid: entity.IsVerified.Valid},
		}))
	}
	return storage.Row(s.queries.UpdateSubscriber[Subscriber](ctx, queries.UpdateSubscriberParams{
		ID: entity.ID, UpdatedAt: now, Email: pgtype.Text{String: entity.Email.String, Valid: entity.Email.Valid},
		SubscribedAt: pgtype.Timestamptz{Time: entity.SubscribedAt.Time, Valid: entity.SubscribedAt.Valid},
		Referer:      pgtype.Text{String: entity.Referer.String, Valid: entity.Referer.Valid},
		IsVerified:   pgtype.Bool{Bool: entity.IsVerified.Bool, Valid: entity.IsVerified.Valid},
	}))
}

// UpsertSubscription preserves an existing subscriber's verification status.
func (s Subscribers) UpsertSubscription(ctx context.Context, entity Subscriber) (Subscriber, error) {
	entity.Email.String = NormaliseEmail(entity.Email.String)
	entity.Email.Valid = entity.Email.String != ""
	if err := entity.Validate(); err != nil {
		return Subscriber{}, err
	}
	return storage.Row(s.queries.UpsertSubscriber[Subscriber](ctx, queries.UpsertSubscriberParams{
		CreatedAt: time.Now(), Email: pgtype.Text{String: entity.Email.String, Valid: entity.Email.Valid},
		SubscribedAt: pgtype.Timestamptz{Time: entity.SubscribedAt.Time, Valid: entity.SubscribedAt.Valid},
		Referer:      pgtype.Text{String: entity.Referer.String, Valid: entity.Referer.Valid},
	}))
}

func (s Subscribers) Destroy(ctx context.Context, ids []int32) (int64, error) {
	return s.queries.DeleteSubscribers(ctx, ids)
}

func (s Subscribers) Verified(ctx context.Context) ([]Subscriber, error) {
	items, err := s.queries.ListVerifiedSubscribers[Subscriber](ctx)
	if err == nil && items == nil {
		items = []Subscriber{}
	}
	return items, err
}

func (s Subscribers) Paginate(ctx context.Context, page, pageSize int64) (storage.Paginated[Subscriber], error) {
	req := storage.Page(page, pageSize)
	count, err := s.queries.CountSubscribers(ctx)
	if err != nil {
		return storage.Paginated[Subscriber]{}, err
	}
	pages := (count + req.PageSize - 1) / req.PageSize
	if pages > 0 && req.Page > pages {
		req = storage.Page(pages, req.PageSize)
	}
	items, err := s.queries.ListSubscribers[Subscriber](ctx, queries.ListSubscribersParams{Limit: req.Limit, Offset: req.Offset})
	if err != nil {
		return storage.Paginated[Subscriber]{}, err
	}
	if items == nil {
		items = []Subscriber{}
	}
	return storage.NewPaginated(items, count, req), nil
}
