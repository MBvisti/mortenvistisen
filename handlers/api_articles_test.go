package handlers_test

import (
	"net/http"
	"strings"
	"testing"

	"mortenvistisen/domains"
	"mortenvistisen/handlers"
	"mortenvistisen/migrations"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/anduin/anduintest"
	"github.com/mbvlabs/andurel/pkg/storage"
)

func TestAPIArticlePatch(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	item, err := articles.Create(t.Context(), domains.Article{Title: "Before", Slug: "before"})
	if err != nil {
		t.Fatal(err)
	}
	service := services.NewArticleService(articles, tags, storage.NewTransactor(db), nil, nil)
	server := anduintest.New(t, func(rt *anduin.Router) { handlers.NewAPIArticlesHandler(service, "user", "password").Register(rt) })
	request := func(body string, auth bool) *anduintest.Response {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, server.URL("/api/articles/before"), strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.SetBasicAuth("user", "password")
		}
		return server.Do(req)
	}
	request(`{"title":"After"}`, false).AssertStatus(http.StatusUnauthorized)
	request(`{}`, true).AssertStatus(http.StatusBadRequest)
	resp := request(`{"title":"After"}`, true)
	resp.AssertStatus(http.StatusOK)
	var body map[string]any
	resp.JSON(&body)
	if body["title"] != "After" || body["slug"] != "before" {
		t.Fatalf("unexpected response: %#v", body)
	}
	updated, err := articles.Find(t.Context(), item.ID)
	if err != nil || updated.Title != "After" {
		t.Fatalf("stored = %+v, err=%v", updated, err)
	}
	request(`{"title":""}`, true).AssertStatus(http.StatusBadRequest)
}
