package handlers_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mortenvistisen/config"
	"mortenvistisen/domains"
	"mortenvistisen/handlers"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/anduin"
)

func TestIndexNowKeyIsServedAtRoot(t *testing.T) {
	const key = "4zd8j69sf3ju2hnfxmebr3czub8uu63m"
	assets, err := handlers.NewAssetsHandler(config.App{Protocol: "https", Domain: "example.com"}, domains.Articles{}, domains.Projects{}, domains.Newsletters{})
	if err != nil {
		t.Fatal(err)
	}
	router := anduin.NewRouter()
	assets.Register(router)

	response := httptest.NewRecorder()
	router.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/"+key+".txt", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "text/plain; charset=utf-8" || response.Body.String() != key {
		t.Fatalf("status = %d, content type = %q, body = %q", response.Code, response.Header().Get("Content-Type"), response.Body.String())
	}
}

func TestRegisteredPublicFeedsUsePublishedArticles(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles := domains.NewArticles(db)
	text := func(s string) domains.NullString { return domains.NullString{String: s, Valid: true} }
	for _, article := range []domains.Article{
		{Title: "Published article", Slug: "published-article", Published: true,
			FirstPublishedAt: domains.NullTime{Time: time.Now(), Valid: true},
			Excerpt:          text("Summary"), MetaTitle: text("Published article"), MetaDescription: text("Summary"),
			Content: text("Published content"), ImageLink: text("https://example.com/image.png"),
			ReadTime: domains.NullInt32{Int32: 1, Valid: true}},
		{Title: "Draft article", Slug: "draft-article", Excerpt: text("Hidden")},
	} {
		if _, err := articles.Create(t.Context(), article); err != nil {
			t.Fatal(err)
		}
	}
	assets, err := handlers.NewAssetsHandler(config.App{Protocol: "https", Domain: "example.com"}, articles, domains.NewProjects(db), domains.NewNewsletters(db))
	if err != nil {
		t.Fatal(err)
	}
	router := anduin.NewRouter()
	assets.Register(router)
	for _, path := range []string{"/rss.xml", "/sitemap.xml"} {
		response := httptest.NewRecorder()
		router.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		body := response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(body, "https://example.com/posts/published-article") || strings.Contains(body, "draft-article") {
			t.Errorf("%s: status %d body %s", path, response.Code, body)
		}
	}
}

func TestSitemapIncludesOnlyExistingArchivePages(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles := domains.NewArticles(db)
	text := func(s string) domains.NullString { return domains.NullString{String: s, Valid: true} }
	assets, err := handlers.NewAssetsHandler(config.App{Protocol: "https", Domain: "example.com"}, articles, domains.NewProjects(db), domains.NewNewsletters(db))
	if err != nil {
		t.Fatal(err)
	}
	router := anduin.NewRouter()
	assets.Register(router)
	for count := 0; count <= 25; count++ {
		if count > 0 {
			slug := fmt.Sprintf("article-%d", count)
			_, err := articles.Create(t.Context(), domains.Article{Title: slug, Slug: slug, Published: true,
				FirstPublishedAt: domains.NullTime{Time: time.Now(), Valid: true}, Excerpt: text("Summary"),
				MetaTitle: text("Title"), MetaDescription: text("Summary"), Content: text("Content"),
				ImageLink: text("https://example.com/image"), ReadTime: domains.NullInt32{Int32: 1, Valid: true}})
			if err != nil {
				t.Fatal(err)
			}
		}
		if count != 0 && count != 12 && count != 13 && count != 24 && count != 25 {
			continue
		}
		response := httptest.NewRecorder()
		router.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("count %d: status %d", count, response.Code)
		}
		body := response.Body.String()
		for page := 2; page <= 4; page++ {
			url := fmt.Sprintf("https://example.com/posts?page=%d", page)
			if got, want := strings.Contains(body, url), (page-1)*12 < count; got != want {
				t.Errorf("count %d: %s present = %v, want %v", count, url, got, want)
			}
		}
		if strings.Contains(body, "/posts?page=1") || strings.Contains(body, "/projects?page=2") || strings.Contains(body, "/newsletters?page=2") {
			t.Errorf("count %d: unexpected pagination: %s", count, body)
		}
	}
}
