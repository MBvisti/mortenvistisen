package markdown

import (
	"strings"
	"testing"
)

func TestRenderMarkdown(t *testing.T) {
	html, headings, err := RenderMarkdown("## First *heading*\n\n![Diagram](https://example.com/x.png)\n\n## First heading\n\n```go\nfunc main() {}\n```\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\n<script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}
	if len(headings) != 2 || headings[0].Text != "First heading" || headings[0].ID != "first-heading" || headings[1].ID != "first-heading-1" {
		t.Fatalf("unexpected headings: %#v", headings)
	}
	for _, want := range []string{`id="first-heading"`, `loading="lazy"`, `<span`, `<table>`, `<thead>`, `<tbody>`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	if strings.Contains(html, "<script>") {
		t.Fatalf("raw HTML was rendered: %s", html)
	}
}
