package handlers

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/routes"

	"github.com/mbvlabs/andurel/pkg/anduin"
)

func TestRSSResponseAndConditionalRequest(t *testing.T) {
	published := time.Date(2025, 1, 2, 12, 0, 0, 0, time.UTC)
	updated := published.Add(time.Hour)
	items := []domains.Article{{Title: "Go & systems", Slug: "go-systems", Excerpt: domains.NullString{String: "A < B", Valid: true}, FirstPublishedAt: domains.NullTime{Time: published, Valid: true}, UpdatedAt: updated}}
	router := anduin.NewRouter()
	router.Route(routes.RSS).Get(publicRSS("https://example.com/", func(_ context.Context, limit int) ([]domains.Article, error) {
		if limit != 0 {
			t.Errorf("limit = %d, want all articles", limit)
		}
		return items, nil
	}))
	request := httptest.NewRequest(http.MethodGet, "/rss.xml", nil)
	response := httptest.NewRecorder()
	router.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/rss+xml; charset=utf-8" {
		t.Errorf("content type = %q", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "public, max-age=900" {
		t.Errorf("cache control = %q", got)
	}
	if got := response.Header().Get("Vary"); !strings.Contains(got, "Accept-Encoding") {
		t.Errorf("vary = %q", got)
	}
	var feed struct {
		Version string `xml:"version,attr"`
		Channel struct {
			Link          string `xml:"link"`
			LastBuildDate string `xml:"lastBuildDate"`
			Items         []struct {
				Title       string `xml:"title"`
				Link        string `xml:"link"`
				Description string `xml:"description"`
				GUID        string `xml:"guid"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(response.Body.Bytes(), &feed); err != nil {
		t.Fatal(err)
	}
	if feed.Version != "2.0" || feed.Channel.Link != "https://example.com/" || feed.Channel.LastBuildDate != updated.Format(time.RFC1123Z) || len(feed.Channel.Items) != 1 {
		t.Fatalf("unexpected feed: %+v", feed)
	}
	item := feed.Channel.Items[0]
	if item.Title != "Go & systems" || item.Description != "A < B" || item.Link != "https://example.com/posts/go-systems" || item.GUID != item.Link {
		t.Fatalf("unexpected item: %+v", item)
	}
	etag := response.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	request = httptest.NewRequest(http.MethodGet, "/rss.xml", nil)
	request.Header.Set("If-None-Match", etag)
	response = httptest.NewRecorder()
	router.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusNotModified || response.Body.Len() != 0 || response.Header().Get("ETag") != etag {
		t.Fatalf("unexpected conditional response: %d %#v %q", response.Code, response.Header(), response.Body.String())
	}
}

func TestEmptyRSSOmitsDates(t *testing.T) {
	body, err := createRSS("https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "<lastBuildDate>") || strings.Contains(string(body), "<pubDate>") {
		t.Fatalf("unexpected dates in empty RSS: %s", body)
	}
}
