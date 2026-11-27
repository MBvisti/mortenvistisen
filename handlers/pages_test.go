package handlers

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/payloads"

	"github.com/mbvlabs/andurel/pkg/inertia"
)

func TestPublicPageExists(t *testing.T) {
	for _, tc := range []struct {
		page, total int64
		want        bool
	}{{1, 0, true}, {1, 1, true}, {2, 1, false}, {2, 2, true}} {
		if got := pageExists(tc.page, tc.total); got != tc.want {
			t.Errorf("pageExists(%d, %d) = %v", tc.page, tc.total, got)
		}
	}
}

func TestPublicPropsJSON(t *testing.T) {
	updated := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	article := domains.Article{Slug: "post", UpdatedAt: updated, Excerpt: domains.NullString{String: "", Valid: true}, ReadTime: domains.NullInt32{Int32: 0, Valid: true}}
	props := inertia.FromStruct(payloads.PublicPostProps{
		Item: postProp(article), Headings: propsOf([]struct{}(nil), func(struct{}) payloads.PublicHeading { return payloads.PublicHeading{} }),
		Related: propsOf([]domains.Article(nil), postProp), Tags: []payloads.PublicTag{},
	})
	data, err := json.Marshal(props)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"item": map[string]any{
			"slug": "post", "title": "", "excerpt": "", "firstPublishedAt": nil,
			"updatedAt": "2025-02-03T04:05:06Z", "readTime": float64(0), "imageLink": nil,
			"metaTitle": nil, "metaDescription": nil, "metaImageLink": nil,
		},
		"content": "", "headings": []any{}, "related": []any{}, "tags": []any{}, "archivePage": float64(0),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("public props JSON = %s", data)
	}
}

func TestPublicItemPropsIncludeUpdatedAt(t *testing.T) {
	updated := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	if got := projectProp(domains.Project{UpdatedAt: updated}).UpdatedAt; got != updated {
		t.Errorf("project updatedAt = %v", got)
	}
	if got := newsletterProp(domains.Newsletter{UpdatedAt: updated}).UpdatedAt; got != updated {
		t.Errorf("newsletter updatedAt = %v", got)
	}
}
