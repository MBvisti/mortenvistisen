package domains_test

import (
	"database/sql"
	"testing"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"
)

func TestArticleAndTagQueryMappings(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	ctx := t.Context()
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	draft, err := articles.Create(ctx, domains.Article{Title: "draft", Slug: "draft", Excerpt: sql.NullString{String: "  ", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Excerpt.Valid || draft.FirstPublishedAt.Valid {
		t.Fatalf("null fields: %+v", draft)
	}
	draft.MetaTitle = sql.NullString{String: "metadata", Valid: true}
	draft, err = articles.Save(ctx, draft)
	if err != nil || !draft.MetaTitle.Valid || draft.MetaTitle.String != "metadata" {
		t.Fatalf("save: %+v, %v", draft, err)
	}
	for _, filter := range []*bool{nil, new(bool)} {
		page, err := articles.Paginate(ctx, domains.ArticleFilter{Published: filter}, 1, 10)
		if err != nil || page.TotalCount != 1 || len(page.Articles) != 1 || page.Articles[0].ID != draft.ID {
			t.Fatalf("page: %+v, %v", page, err)
		}
	}
	published := true
	page, err := articles.Paginate(ctx, domains.ArticleFilter{Published: &published}, 1, 10)
	if err != nil || page.TotalCount != 0 || page.Articles == nil {
		t.Fatalf("empty page: %+v, %v", page, err)
	}
	tag, err := tags.Create(ctx, "Test")
	if err != nil {
		t.Fatal(err)
	}
	if err := tags.ReplaceForArticle(ctx, draft.ID, []int32{tag.ID}); err != nil {
		t.Fatal(err)
	}
	usage, err := tags.PaginateWithUsage(ctx, 1, 10)
	if err != nil || len(usage.Tags) != 1 || usage.Tags[0].ID != tag.ID || usage.Tags[0].Title != "Test" || usage.Tags[0].ArticleCount != 1 {
		t.Fatalf("usage: %+v, %v", usage, err)
	}
}
