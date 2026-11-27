package handlers_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"mortenvistisen/config"
	"mortenvistisen/domains"
	"mortenvistisen/handlers"
	"mortenvistisen/middleware"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/anduin/anduintest"
	"github.com/mbvlabs/andurel/pkg/kiks"
)

func TestPostShowProvidesPublishedNeighborsAndArchivePage(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles := domains.NewArticles(db)
	text := func(s string) domains.NullString { return domains.NullString{String: s, Valid: true} }
	for i := range 14 {
		slug := fmt.Sprintf("article-%02d", i)
		_, err := articles.Create(t.Context(), domains.Article{Title: slug, Slug: slug, Published: true,
			FirstPublishedAt: domains.NullTime{Time: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
			Excerpt:          text("Summary"), MetaTitle: text("Title"), MetaDescription: text("Summary"),
			Content: text("Content"), ImageLink: text("https://example.com/image"), ReadTime: domains.NullInt32{Int32: 1, Valid: true}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := articles.Create(t.Context(), domains.Article{Title: "draft", Slug: "draft"}); err != nil {
		t.Fatal(err)
	}
	keys := kiks.Keys{Authentication: []byte(strings.Repeat("a", 32)), Encryption: []byte(strings.Repeat("b", 32))}
	store, err := kiks.NewCookieStore(keys)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := kiks.NewJar(keys, store, middleware.CookieDefinitions(config.Session{Name: "test_session", MaxAge: config.DefaultSessionMaxAge}, false)...)
	if err != nil {
		t.Fatal(err)
	}
	server := anduintest.New(t, func(rt *anduin.Router) {
		handlers.NewPagesHandler(testRenderer(t), articles, domains.NewProjects(db), domains.NewNewsletters(db), domains.NewTags(db)).Register(rt)
	}, anduintest.WithMiddleware(jar.Middleware()))
	resp := server.Get("/posts/article-00", anduintest.Header{Name: "X-Inertia", Value: "true"})
	resp.AssertStatus(http.StatusOK)
	resp.AssertInertia("Public/Post")
	var page struct {
		Props struct {
			ArchivePage int `json:"archivePage"`
			Related     []struct {
				Slug string `json:"slug"`
			} `json:"related"`
		} `json:"props"`
	}
	resp.JSON(&page)
	if page.Props.ArchivePage != 2 || len(page.Props.Related) != 3 {
		t.Fatalf("unexpected props: %+v", page.Props)
	}
	for i, slug := range []string{"article-01", "article-02", "article-03"} {
		if page.Props.Related[i].Slug != slug {
			t.Fatalf("unexpected related: %+v", page.Props.Related)
		}
	}
	server.Get("/posts?page=2", anduintest.Header{Name: "X-Inertia", Value: "true"}).AssertStatus(http.StatusOK)
}
