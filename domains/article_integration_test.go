package domains_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"
	"mortenvistisen/queue/jobs"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func TestPublishedArticleNeighborsAndArchive(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles := domains.NewArticles(db)
	ctx := t.Context()
	at := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	text := func(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }
	var items []domains.Article
	for i := range 25 {
		slug := fmt.Sprintf("article-%02d", i)
		item, err := articles.Create(ctx, domains.Article{Title: slug, Slug: slug, Published: true,
			FirstPublishedAt: sql.NullTime{Time: at, Valid: true}, Excerpt: text("excerpt"),
			MetaTitle: text("title"), MetaDescription: text("description"), ImageLink: text("https://example.com/image"),
			Content: text("content"), ReadTime: sql.NullInt32{Int32: 1, Valid: true}})
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}
	if _, err := articles.Create(ctx, domains.Article{Title: "draft", Slug: "draft", FirstPublishedAt: sql.NullTime{Time: at, Valid: true}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		index, page int
		neighbors   []int
	}{{0, 3, []int{1, 2, 3}}, {12, 2, []int{13, 11, 14}}, {24, 1, []int{23, 22, 21}}} {
		got, err := articles.PublishedNeighbors(ctx, items[tc.index].ID)
		if err != nil || len(got) != len(tc.neighbors) {
			t.Fatalf("neighbors %d: %+v, %v", tc.index, got, err)
		}
		for i, index := range tc.neighbors {
			if got[i].ID != items[index].ID {
				t.Fatalf("neighbors %d: %+v", tc.index, got)
			}
		}
		page, err := articles.PublishedArchivePage(ctx, items[tc.index], 12)
		if err != nil || page != int64(tc.page) {
			t.Fatalf("archive %d: %d, %v", tc.index, page, err)
		}
		listing, err := articles.PaginatePublished(ctx, page, 12)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, item := range listing.Articles {
			found = found || item.ID == items[tc.index].ID
		}
		if !found {
			t.Fatalf("article %d missing from page %d", tc.index, page)
		}
	}
}

func TestArticlesPublishedAndTagTransactions(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	ctx := t.Context()
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	makeArticle := func(slug string, published bool, at time.Time) domains.Article {
		return domains.Article{Title: slug, Slug: slug, Published: published,
			FirstPublishedAt: sql.NullTime{Time: at, Valid: published},
			Excerpt:          sql.NullString{String: "excerpt", Valid: true},
			MetaTitle:        sql.NullString{String: "meta title", Valid: true},
			MetaDescription:  sql.NullString{String: "description", Valid: true},
			ImageLink:        sql.NullString{String: "https://example.com/image.png", Valid: true},
			Content:          sql.NullString{String: "content", Valid: true},
			ReadTime:         sql.NullInt32{Int32: 1, Valid: true}}
	}
	old, err := articles.Create(ctx, makeArticle("old", true, time.Now().Add(-time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	newer, err := articles.Create(ctx, makeArticle("new", true, time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := articles.Create(ctx, makeArticle("draft", false, time.Time{})); err != nil {
		t.Fatal(err)
	}
	items, err := articles.LatestPublished(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != newer.ID || items[1].ID != old.ID {
		t.Fatalf("unexpected ordering: %+v", items)
	}
	page, err := articles.PaginatePublished(ctx, 99, 1)
	if err != nil {
		t.Fatal(err)
	}
	if page.Page != 2 || page.TotalCount != 2 || len(page.Articles) != 1 || page.Articles[0].ID != old.ID {
		t.Fatalf("unexpected page: %+v", page)
	}
	if _, err := articles.FindPublishedBySlug(ctx, "draft"); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("draft lookup: %v", err)
	}
	tag, err := tags.Create(ctx, " Go ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tags.Create(ctx, "go"); err == nil {
		t.Fatal("duplicate tag accepted")
	}
	err = storage.AtomicOps(ctx, storage.NewTransactor(db), func(ctx context.Context, tx storage.Tx) error {
		return tags.InTx(tx).ReplaceForArticle(ctx, old.ID, []int32{tag.ID})
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tags.ForArticle(ctx, old.ID)
	if err != nil || len(got) != 1 || got[0].Title != "Go" {
		t.Fatalf("tags=%+v err=%v", got, err)
	}
	err = storage.AtomicOps(ctx, storage.NewTransactor(db), func(ctx context.Context, tx storage.Tx) error {
		if err := tags.InTx(tx).ReplaceForArticle(ctx, old.ID, nil); err != nil {
			return err
		}
		return errors.New("rollback")
	})
	if err == nil {
		t.Fatal("expected rollback")
	}
	got, err = tags.ForArticle(ctx, old.ID)
	if err != nil || len(got) != 1 {
		t.Fatalf("rollback tags=%+v err=%v", got, err)
	}
}

type articlePublicationProbe struct {
	calls int
	fail  bool
}

func (p *articlePublicationProbe) EnqueueArticlePublication(_ context.Context, _ storage.Tx, _ domains.Article) error {
	p.calls++
	if p.fail {
		return errors.New("queue unavailable")
	}
	return nil
}

func TestArticleServicePublicationAndRollback(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	ctx := t.Context()
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	publisher := &articlePublicationProbe{}
	svc := services.NewArticleService(articles, tags, storage.NewTransactor(db), nil, publisher)
	item := domains.Article{Title: "First", Slug: "first", Excerpt: sql.NullString{String: "excerpt", Valid: true},
		MetaTitle: sql.NullString{String: "meta", Valid: true}, MetaDescription: sql.NullString{String: "description", Valid: true},
		ImageLink: sql.NullString{String: "https://example.com/a.png", Valid: true}, ReadTime: sql.NullInt32{Int32: 2, Valid: true},
		Content: sql.NullString{String: "content", Valid: true}}
	created, err := svc.Create(ctx, item, services.ArticleTagSelection{NewTagTitles: []string{"Go", " go "}}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if publisher.calls != 0 {
		t.Fatal("draft queued publication")
	}
	created.Published = true
	// With no upload, updates retain the stored image.
	published, err := svc.Update(ctx, created, services.ArticleTagSelection{NewTagTitles: []string{"Go"}}, nil, nil, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if publisher.calls != 1 || !published.FirstPublishedAt.Valid {
		t.Fatalf("publication=%+v calls=%d", published, publisher.calls)
	}
	published.Published = false
	draft, err := svc.Update(ctx, published, services.ArticleTagSelection{}, nil, nil, false, false)
	if err != nil {
		t.Fatal(err)
	}
	draft.Published = true
	if _, err := svc.Update(ctx, draft, services.ArticleTagSelection{}, nil, nil, false, false); err != nil {
		t.Fatal(err)
	}
	if publisher.calls != 1 {
		t.Fatalf("republished queued %d jobs", publisher.calls)
	}
	publisher.fail = true
	item.Slug = "rollback"
	item.Published = true
	if _, err := svc.Create(ctx, item, services.ArticleTagSelection{NewTagTitles: []string{"Rolled back"}}, nil, nil); err == nil {
		t.Fatal("expected queue error")
	}
	if _, err := articles.FindPublishedBySlug(ctx, "rollback"); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("article was not rolled back: %v", err)
	}
	if _, err := tags.FindByTitle(ctx, "Rolled back"); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("tag was not rolled back: %v", err)
	}
}

type articleQueueProbe struct{ jobs []river.InsertManyParams }

func (q *articleQueueProbe) InTx(storage.Tx) storage.InsertQueue { return q }
func (q *articleQueueProbe) Insert(context.Context, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	return nil, nil
}
func (q *articleQueueProbe) InsertMany(_ context.Context, jobs []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	q.jobs = append(q.jobs, jobs...)
	return nil, nil
}
func (q *articleQueueProbe) InsertManyFast(context.Context, []river.InsertManyParams) (int, error) {
	return 0, nil
}

func TestArticlePublicationQueuesVerifiedSubscribers(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	ctx := t.Context()
	_, err := db.Exec(ctx, `INSERT INTO subscribers (created_at,updated_at,email,subscribed_at,is_verified) VALUES (now(),now(),'yes@example.com',now(),true),(now(),now(),'no@example.com',now(),false),(now(),now(),'unsubscribed@example.com',NULL,true)`)
	if err != nil {
		t.Fatal(err)
	}
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	queue := &articleQueueProbe{}
	publication := services.NewArticlePublicationQueue(articles, queue, "https://example.com", "sender@example.com")
	service := services.NewArticleService(articles, tags, storage.NewTransactor(db), nil, publication)
	item := domains.Article{Title: "Published", Slug: "published", Published: true, Excerpt: sql.NullString{String: "excerpt", Valid: true},
		MetaTitle: sql.NullString{String: "meta", Valid: true}, MetaDescription: sql.NullString{String: "description", Valid: true},
		ImageLink: sql.NullString{String: "https://example.com/a.png", Valid: true}, ReadTime: sql.NullInt32{Int32: 2, Valid: true},
		Content: sql.NullString{String: "content", Valid: true}}
	if _, err := service.Create(ctx, item, services.ArticleTagSelection{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(queue.jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(queue.jobs))
	}
	args, ok := queue.jobs[0].Args.(jobs.SendMarketingEmailArgs)
	if !ok || len(args.Data.To) != 1 || args.Data.To[0] != "yes@example.com" || args.Data.Subject != "New article: Published" {
		t.Fatalf("unexpected marketing job: %#v", queue.jobs[0].Args)
	}
}
