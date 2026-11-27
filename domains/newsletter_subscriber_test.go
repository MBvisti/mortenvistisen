package domains_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/mbvlabs/andurel/pkg/storage"
	"mortenvistisen/domains"
	"mortenvistisen/migrations"
)

func TestPublishedNewsletters(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	n := domains.NewNewsletters(db)
	ctx := t.Context()
	draft, err := n.Save(ctx, domains.Newsletter{Title: "Draft", Slug: sql.NullString{String: "draft", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = n.FindPublishedBySlug(ctx, draft.Slug.String)
	if !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("draft lookup: %v", err)
	}
	published, err := n.Save(ctx, domains.Newsletter{Title: "Published", Slug: sql.NullString{String: "published", Valid: true}, MetaTitle: "Title", MetaDescription: "Description", IsPublished: sql.NullBool{Bool: true, Valid: true}, Content: sql.NullString{String: "Body", Valid: true}, ImageLink: sql.NullString{String: "https://example.com/image.png", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !published.ReleasedAt.Valid {
		t.Fatal("missing first publication time")
	}
	got, err := n.FindPublishedBySlug(ctx, "published")
	if err != nil || got.ID != published.ID {
		t.Fatalf("lookup: %+v %v", got, err)
	}
	page, err := n.PaginatePublished(ctx, 1, 10)
	if err != nil || page.TotalCount != 1 || len(page.Newsletters) != 1 {
		t.Fatalf("page: %+v %v", page, err)
	}
	items, err := n.LatestPublished(ctx, 5)
	if err != nil || len(items) != 1 {
		t.Fatalf("latest: %+v %v", items, err)
	}
}

func TestSubscriberConfirmationLifecycle(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	s := domains.NewSubscribers(db)
	transactor := storage.NewTransactor(db)
	ctx := t.Context()
	data := domains.Subscriber{Email: sql.NullString{String: " Reader@Example.com ", Valid: true}, SubscribedAt: sql.NullTime{Time: time.Now(), Valid: true}}
	var code, oldCode string
	err := storage.AtomicOps(ctx, transactor, func(ctx context.Context, tx storage.Tx) error {
		scoped := s.InTx(tx)
		item, err := scoped.UpsertSubscription(ctx, data)
		if err != nil {
			return err
		}
		if item.Email.String != "reader@example.com" {
			t.Fatalf("normalization: %q", item.Email.String)
		}
		oldCode, err = scoped.ReplaceConfirmationCode(ctx, item, "secret")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = storage.AtomicOps(ctx, transactor, func(ctx context.Context, tx storage.Tx) error {
		scoped := s.InTx(tx)
		item, err := scoped.UpsertSubscription(ctx, data)
		if err != nil {
			return err
		}
		code, err = scoped.ReplaceConfirmationCode(ctx, item, "secret")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if oldCode != code {
		err = storage.AtomicOps(ctx, transactor, func(ctx context.Context, tx storage.Tx) error {
			_, err := s.InTx(tx).ConfirmCode(ctx, "secret", oldCode)
			return err
		})
		if !errors.Is(err, domains.ErrInvalidSubscriberConfirmation) {
			t.Fatalf("old code: %v", err)
		}
	}
	err = storage.AtomicOps(ctx, transactor, func(ctx context.Context, tx storage.Tx) error {
		item, err := s.InTx(tx).ConfirmCode(ctx, "secret", code)
		if err == nil && !item.IsVerified.Bool {
			t.Fatal("not verified")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = storage.AtomicOps(ctx, transactor, func(ctx context.Context, tx storage.Tx) error {
		_, err := s.InTx(tx).ConfirmCode(ctx, "secret", code)
		return err
	})
	if !errors.Is(err, domains.ErrInvalidSubscriberConfirmation) {
		t.Fatalf("replayed code: %v", err)
	}
	item, err := s.UpsertSubscription(ctx, data)
	if err != nil || !item.IsVerified.Bool {
		t.Fatalf("resubscribe: %+v %v", item, err)
	}
	verified, err := s.Verified(ctx)
	if err != nil || len(verified) != 1 {
		t.Fatalf("verified: %+v %v", verified, err)
	}
}
