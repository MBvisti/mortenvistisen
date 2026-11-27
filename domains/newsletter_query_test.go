package domains_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/storage"
)

func TestNewsletterQueriesNullsOrderingAndTransactions(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	n := domains.NewNewsletters(db)
	ctx := t.Context()
	draft, err := n.Save(ctx, domains.Newsletter{Title: "Draft", Slug: sql.NullString{String: "draft", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if draft.IsPublished.Valid || draft.Content.Valid || draft.ImageLink.Valid || draft.ReleasedAt.Valid {
		t.Fatalf("null values not preserved: %+v", draft)
	}
	for i, slug := range []string{"older", "newer"} {
		_, err = n.Save(ctx, domains.Newsletter{
			Title: slug, Slug: sql.NullString{String: slug, Valid: true},
			MetaTitle: "title", MetaDescription: "description",
			IsPublished: sql.NullBool{Bool: true, Valid: true},
			ReleasedAt:  sql.NullTime{Time: time.Date(2024, 1, i+1, 0, 0, 0, 0, time.UTC), Valid: true},
			Content:     sql.NullString{String: "body", Valid: true},
			ImageLink:   sql.NullString{String: "https://example.com/image", Valid: true},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	latest, err := n.LatestPublished(ctx, 0)
	if err != nil || len(latest) != 2 || latest[0].Slug.String != "newer" || latest[1].Slug.String != "older" {
		t.Fatalf("latest: %+v %v", latest, err)
	}
	page, err := n.PaginatePublished(ctx, 99, 1)
	if err != nil || page.Page != 2 || page.TotalCount != 2 || len(page.Newsletters) != 1 || page.Newsletters[0].Slug.String != "older" {
		t.Fatalf("page: %+v %v", page, err)
	}
	rollback := errors.New("rollback")
	err = storage.AtomicOps(ctx, storage.NewTransactor(db), func(ctx context.Context, tx storage.Tx) error {
		scoped := n.InTx(tx)
		item, err := scoped.FindForUpdate(ctx, draft.ID)
		if err != nil {
			return err
		}
		item.Title = "Changed"
		if _, err = scoped.Save(ctx, item); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	got, err := n.Find(ctx, draft.ID)
	if err != nil || got.Title != "Draft" || got.IsPublished.Valid {
		t.Fatalf("rollback: %+v %v", got, err)
	}
	if err := n.Destroy(ctx, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Find(ctx, draft.ID); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("deleted: %v", err)
	}
}
