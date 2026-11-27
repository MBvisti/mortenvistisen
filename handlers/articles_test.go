package handlers_test

import (
	"net/http"
	"strings"
	"testing"

	"mortenvistisen/config"
	"mortenvistisen/domains"
	"mortenvistisen/handlers"
	"mortenvistisen/middleware"
	"mortenvistisen/migrations"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/anduin/anduintest"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/mbvlabs/andurel/pkg/routing"
	"github.com/mbvlabs/andurel/pkg/storage"
)

func TestArticleAndTagAdminIndexProps(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	articles, tags := domains.NewArticles(db), domains.NewTags(db)
	if _, err := articles.Create(t.Context(), domains.Article{Title: "A draft", Slug: "draft"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tags.Create(t.Context(), "Go"); err != nil {
		t.Fatal(err)
	}
	renderer := testRenderer(t)
	service := services.NewArticleService(articles, tags, storage.NewTransactor(db), nil, nil)
	keys := kiks.Keys{Authentication: []byte(strings.Repeat("a", 32)), Encryption: []byte(strings.Repeat("b", 32))}
	store, err := kiks.NewCookieStore(keys)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := kiks.NewJar(keys, store, middleware.CookieDefinitions(config.Session{Name: "test_session", MaxAge: config.DefaultSessionMaxAge}, false)...)
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := routing.NewHosts(map[routing.HostName]routing.HostSpec{
		routing.HostPrimary: {Hostname: "localhost", Protocol: "http"},
		config.HostAdmin:    {Hostname: "admin.localhost", Protocol: "http"},
	})
	if err != nil {
		t.Fatal(err)
	}
	server := anduintest.New(t, func(rt *anduin.Router) {
		rt.Host(config.HostAdmin).Isolate()
		handlers.NewArticlesHandler(articles, tags, service, renderer, 10<<20).Register(rt)
		handlers.NewTagsHandler(tags, renderer).Register(rt)
	}, anduintest.WithMiddleware(jar.Middleware()), anduintest.WithHosts(hosts))
	for _, test := range []struct{ path, component, title string }{
		{"/articles?status=draft", "Admin/Article/Index", "A draft"},
		{"/tags", "Admin/Tag/Index", "Go"},
	} {
		resp := server.Get(test.path, anduintest.Header{Name: "X-Inertia", Value: "true"}, anduintest.Header{Name: "Host", Value: "admin.localhost"})
		resp.AssertStatus(http.StatusOK)
		resp.AssertInertia(test.component)
		var page struct {
			Props struct {
				Items      []map[string]any `json:"items"`
				Pagination map[string]any   `json:"pagination"`
			} `json:"props"`
		}
		resp.JSON(&page)
		if len(page.Props.Items) != 1 || page.Props.Items[0]["Title"] != test.title || page.Props.Pagination["TotalCount"] != float64(1) {
			t.Fatalf("%s unexpected props: %+v", test.path, page.Props)
		}
	}
}
