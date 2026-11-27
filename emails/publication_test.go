package emails

import (
	"strings"
	"testing"
)

func TestPublicationTemplatesRenderAndEscape(t *testing.T) {
	article := ArticlePublished{
		Title: `<script>alert("title")</script>`, Excerpt: `Tom & Jerry`,
		ImageURL: `https://example.test/image?a=1&b=2`, UnsubscribeURL: `javascript:alert(1)`,
	}
	html, err := article.ToHTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`&lt;script&gt;`, `Tom &amp; Jerry`, `src="https://example.test/image?a=1&amp;b=2"`, `href="#ZgotmplZ"`, `A new article has just been published.`, `#f6f9fc`} {
		if !strings.Contains(html, want) {
			t.Errorf("article HTML missing %q", want)
		}
	}
	text, err := article.ToText()
	if err != nil || !strings.Contains(text, article.Title) || !strings.Contains(text, article.Excerpt) {
		t.Fatalf("article text = %q, error %v", text, err)
	}

	confirmation := SubscriberConfirmation{ConfirmationURL: `https://example.test/confirm?a=1&b="two"`, VerificationCode: "012345"}
	html, err = confirmation.ToHTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`href="https://example.test/confirm?a=1&amp;b=&#34;two&#34;"`, "012345", "Confirm My Email", "Or copy and paste this link", "#625afa"} {
		if !strings.Contains(html, want) {
			t.Errorf("confirmation HTML missing %q", want)
		}
	}
	text, err = confirmation.ToText()
	if err != nil || !strings.Contains(text, "012345") || !strings.Contains(text, confirmation.ConfirmationURL) {
		t.Fatalf("confirmation text = %q, error %v", text, err)
	}
}

func TestUnsafeConfirmationURL(t *testing.T) {
	html, err := (SubscriberConfirmation{ConfirmationURL: "javascript:alert(1)", VerificationCode: "123456"}).ToHTML()
	if err != nil || !strings.Contains(html, `href="#ZgotmplZ"`) {
		t.Fatalf("unsafe URL: HTML = %q, error %v", html, err)
	}
}
