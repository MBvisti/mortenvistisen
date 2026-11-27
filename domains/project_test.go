package domains_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/storage"
)

func TestProjectsPublishedAndCRUD(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	projects := domains.NewProjects(db)
	ctx := t.Context()
	cover := "https://example.com/cover.jpg"
	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	published := domains.Project{Published: true, Title: "Published", Slug: "published", StartedAt: &date, Status: "active", Description: "description", MetaTitle: "title", MetaDescription: "description", ImageLink: &cover, Content: "content"}
	item, err := projects.Create(ctx, published)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := projects.Create(ctx, domains.Project{Title: "Draft", Slug: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = projects.FindPublishedBySlug(ctx, "draft"); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("draft visible: %v", err)
	}
	found, err := projects.FindPublishedBySlug(ctx, "published")
	if err != nil || found.ID != item.ID {
		t.Fatalf("published lookup: %+v %v", found, err)
	}
	page, err := projects.PaginatePublished(ctx, 99, 1)
	if err != nil || page.TotalCount != 1 || page.Page != 1 || len(page.Projects) != 1 {
		t.Fatalf("published page: %+v %v", page, err)
	}
	latest, err := projects.LatestPublished(ctx, 5)
	if err != nil || len(latest) != 1 {
		t.Fatalf("latest: %+v %v", latest, err)
	}
	draft.Title = "Changed"
	if _, err := projects.Save(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if err := projects.Destroy(ctx, draft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := projects.Find(ctx, draft.ID); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("deleted lookup: %v", err)
	}
}

func TestProjectQueriesNullsOrderingAndTransactions(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	projects := domains.NewProjects(db)
	ctx := t.Context()
	blank := " "
	draft, err := projects.Create(ctx, domains.Project{Title: "Draft", Slug: "draft", ImageLink: &blank})
	if err != nil {
		t.Fatal(err)
	}
	if draft.StartedAt != nil || draft.ImageLink != nil || draft.MetaImageLink != nil || draft.ProjectUrl != nil {
		t.Fatalf("null fields: %+v", draft)
	}
	for i, slug := range []string{"older", "newer"} {
		date := time.Date(2024, 1, i+1, 0, 0, 0, 0, time.UTC)
		cover := "https://example.com/image"
		_, err = projects.Create(ctx, domains.Project{Published: true, Title: slug, Slug: slug,
			StartedAt: &date, Status: "active", Description: "description", MetaTitle: "title",
			MetaDescription: "description", ImageLink: &cover, Content: "body"})
		if err != nil {
			t.Fatal(err)
		}
	}
	latest, err := projects.LatestPublished(ctx, 0)
	if err != nil || len(latest) != 2 || latest[0].Slug != "newer" || latest[1].Slug != "older" {
		t.Fatalf("latest: %+v %v", latest, err)
	}
	page, err := projects.PaginatePublished(ctx, 99, 1)
	if err != nil || page.Page != 2 || page.TotalCount != 2 || len(page.Projects) != 1 || page.Projects[0].Slug != "older" {
		t.Fatalf("page: %+v %v", page, err)
	}
	rollback := errors.New("rollback")
	err = storage.AtomicOps(ctx, storage.NewTransactor(db), func(ctx context.Context, tx storage.Tx) error {
		scoped := projects.InTx(tx)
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
	got, err := projects.Find(ctx, draft.ID)
	if err != nil || got.Title != "Draft" || got.ImageLink != nil {
		t.Fatalf("rollback: %+v %v", got, err)
	}
}
