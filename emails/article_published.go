package emails

import "github.com/mbvlabs/andurel/pkg/postmand"

type ArticlePublished struct {
	Title          string
	Excerpt        string
	ImageURL       string
	UnsubscribeURL string
}

var _ postmand.Transformer = (*ArticlePublished)(nil)

func (e ArticlePublished) ToHTML() (string, error) {
	e.ImageURL = safeURL(e.ImageURL)
	e.UnsubscribeURL = safeURL(e.UnsubscribeURL)
	return templates.HTML("article_published", e)
}

func (e ArticlePublished) ToText() (string, error) {
	return templates.Text("article_published", e)
}
