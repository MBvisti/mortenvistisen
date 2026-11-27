package domains

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type Article struct {
	ID               int32          `andurel:"id"`
	CreatedAt        time.Time      `andurel:"created_at"`
	UpdatedAt        time.Time      `andurel:"updated_at"`
	FirstPublishedAt sql.NullTime   `andurel:"first_published_at"`
	Published        bool           `andurel:"published"`
	Title            string         `andurel:"title"`
	Excerpt          sql.NullString `andurel:"excerpt"`
	MetaTitle        sql.NullString `andurel:"meta_title"`
	MetaDescription  sql.NullString `andurel:"meta_description"`
	Slug             string         `andurel:"slug"`
	ImageLink        sql.NullString `andurel:"image_link"`
	ReadTime         sql.NullInt32  `andurel:"read_time"`
	Content          sql.NullString `andurel:"content"`
	MetaImageLink    sql.NullString `andurel:"meta_image_link"`
}

type Articles struct{ queries *queries.Queries }

func NewArticles(db storage.Connection) Articles { return Articles{queries: queries.New(db)} }
func (a Articles) InTx(tx storage.Tx) Articles {
	return Articles{queries: queries.New(storage.Unwrap(tx))}
}

func (a Article) validationBuilder() *validation.ValidationBuilder {
	b := validation.NewBuilder()
	b.Required("title", a.Title)
	b.MaxLen("title", a.Title, 60)
	b.RecommendedLenBetween("title", 50, 60)
	b.Required("slug", a.Slug)
	b.RequiredWhen(a.Published, "firstPublishedAt", a.FirstPublishedAt)
	b.RequiredWhen(a.Published, "excerpt", a.Excerpt)
	b.RequiredWhen(a.Published, "metaTitle", a.MetaTitle)
	b.RequiredWhen(a.Published, "metaDescription", a.MetaDescription)
	b.RequiredWhen(a.Published, "imageLink", a.ImageLink)
	b.RequiredWhen(a.Published, "readTime", a.ReadTime)
	b.RequiredWhen(a.Published, "content", a.Content)
	b.MaxLen("metaTitle", a.MetaTitle, 60)
	b.RecommendedLenBetween("metaTitle", 50, 60)
	b.MaxLen("metaDescription", a.MetaDescription, 160)
	b.RecommendedLenBetween("metaDescription", 120, 160)
	b.URL("imageLink", a.ImageLink)
	b.URL("metaImageLink", a.MetaImageLink)
	if a.Published {
		b.MinInt("readTime", a.ReadTime, 1)
	} else {
		b.MinInt("readTime", a.ReadTime, 0)
	}
	return b
}
func (a Article) Validate() error { return a.validationBuilder().Err() }
func ArticleValidationRules(published bool) validation.Rules {
	return (Article{Published: published}).validationBuilder().Rules()
}

func normalizeArticle(a Article) Article {
	for _, value := range []*sql.NullString{&a.Excerpt, &a.MetaTitle, &a.MetaDescription, &a.ImageLink, &a.MetaImageLink, &a.Content} {
		if !value.Valid || strings.TrimSpace(value.String) == "" {
			*value = sql.NullString{}
		}
	}
	return a
}

func (a Articles) Find(ctx context.Context, id int32) (Article, error) {
	return storage.Row(a.queries.GetArticle[Article](ctx, id))
}
func (a Articles) FindForUpdate(ctx context.Context, id int32) (Article, error) {
	return storage.Row(a.queries.GetArticleForUpdate[Article](ctx, id))
}
func (a Articles) FindForUpdateBySlug(ctx context.Context, slug string) (Article, error) {
	return storage.Row(a.queries.GetArticleForUpdateBySlug[Article](ctx, slug))
}
func (a Articles) Create(ctx context.Context, e Article) (Article, error) {
	e = normalizeArticle(e)
	if err := e.Validate(); err != nil {
		return Article{}, err
	}
	now := time.Now()
	return storage.Row(a.queries.CreateArticle[Article](ctx, queries.CreateArticleParams{
		CreatedAt: now, FirstPublishedAt: pgtype.Timestamptz{Time: e.FirstPublishedAt.Time, Valid: e.FirstPublishedAt.Valid},
		Published: e.Published, Title: e.Title, Excerpt: articleText(e.Excerpt), MetaTitle: articleText(e.MetaTitle),
		MetaDescription: articleText(e.MetaDescription), Slug: e.Slug, ImageLink: articleText(e.ImageLink),
		ReadTime: pgtype.Int4{Int32: e.ReadTime.Int32, Valid: e.ReadTime.Valid}, Content: articleText(e.Content), MetaImageLink: articleText(e.MetaImageLink),
	}))
}

func articleText(value sql.NullString) pgtype.Text {
	return pgtype.Text{String: value.String, Valid: value.Valid}
}
func (a Articles) Save(ctx context.Context, e Article) (Article, error) {
	e = normalizeArticle(e)
	if err := e.Validate(); err != nil {
		return Article{}, err
	}
	return storage.Row(a.queries.UpdateArticle[Article](ctx, queries.UpdateArticleParams{
		ID: e.ID, UpdatedAt: time.Now(), FirstPublishedAt: pgtype.Timestamptz{Time: e.FirstPublishedAt.Time, Valid: e.FirstPublishedAt.Valid},
		Published: e.Published, Title: e.Title, Excerpt: articleText(e.Excerpt), MetaTitle: articleText(e.MetaTitle),
		MetaDescription: articleText(e.MetaDescription), Slug: e.Slug, ImageLink: articleText(e.ImageLink),
		ReadTime: pgtype.Int4{Int32: e.ReadTime.Int32, Valid: e.ReadTime.Valid}, Content: articleText(e.Content), MetaImageLink: articleText(e.MetaImageLink),
	}))
}
func (a Articles) Destroy(ctx context.Context, id int32) error {
	return a.queries.DeleteArticle(ctx, id)
}

type ArticleSubscriber struct {
	ID    int32  `andurel:"id"`
	Email string `andurel:"email"`
}

func (a Articles) VerifiedSubscribers(ctx context.Context) ([]ArticleSubscriber, error) {
	items, err := a.queries.ListVerifiedArticleSubscribers[ArticleSubscriber](ctx)
	if err == nil && items == nil {
		items = []ArticleSubscriber{}
	}
	return items, err
}

func (a Articles) FindPublishedBySlug(ctx context.Context, slug string) (Article, error) {
	return storage.Row(a.queries.GetPublishedArticleBySlug[Article](ctx, slug))
}

func (a Articles) LatestPublished(ctx context.Context, limit int) ([]Article, error) {
	items, err := a.queries.ListLatestPublishedArticles[Article](ctx, int64(limit))
	return articleList(items, err)
}

func articleList(items []Article, err error) ([]Article, error) {
	if err == nil && items == nil {
		items = []Article{}
	}
	return items, err
}

// PublishedNeighbors returns the closest articles in the same stable order as
// the public archive. The current article and unpublished articles are excluded.
func (a Articles) PublishedNeighbors(ctx context.Context, id int32) ([]Article, error) {
	return articleList(a.queries.ListPublishedArticleNeighbors[Article](ctx, id))
}

// PublishedArchivePage identifies the public archive page containing an article.
func (a Articles) PublishedArchivePage(ctx context.Context, item Article, size int64) (int64, error) {
	preceding, err := a.queries.CountPrecedingPublishedArticles(ctx, queries.CountPrecedingPublishedArticlesParams{
		FirstPublishedAt: pgtype.Timestamptz{Time: item.FirstPublishedAt.Time, Valid: true}, ID: item.ID,
	})
	if err != nil {
		return 0, err
	}
	return preceding/size + 1, nil
}

type PaginatedArticles struct {
	Articles                               []Article
	TotalCount, Page, PageSize, TotalPages int64
}

func articlePage(page, size, count int64) (int64, int64, int64) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	pages := (count + size - 1) / size
	if pages > 0 && page > pages {
		page = pages
	}
	return page, size, pages
}

func (a Articles) PaginatePublished(ctx context.Context, page, size int64) (PaginatedArticles, error) {
	count, err := a.queries.CountPublishedArticles(ctx)
	if err != nil {
		return PaginatedArticles{}, err
	}
	page, size, pages := articlePage(page, size, count)
	items, err := articleList(a.queries.ListPublishedArticlesPage[Article](ctx, queries.ListPublishedArticlesPageParams{Column1: size, Column2: (page - 1) * size}))
	if err != nil {
		return PaginatedArticles{}, err
	}
	return PaginatedArticles{items, count, page, size, pages}, nil
}

type ArticleFilter struct {
	Published *bool
}

func (a Articles) Paginate(ctx context.Context, filter ArticleFilter, page, size int64) (PaginatedArticles, error) {
	var count int64
	var err error
	if filter.Published == nil {
		count, err = a.queries.CountArticles(ctx)
	} else {
		count, err = a.queries.CountArticlesByPublication(ctx, *filter.Published)
	}
	if err != nil {
		return PaginatedArticles{}, err
	}
	page, size, pages := articlePage(page, size, count)
	var items []Article
	if filter.Published == nil {
		items, err = a.queries.ListArticlesPage[Article](ctx, queries.ListArticlesPageParams{Column1: size, Column2: (page - 1) * size})
	} else {
		items, err = a.queries.ListArticlesByPublicationPage[Article](ctx, queries.ListArticlesByPublicationPageParams{Published: *filter.Published, Column2: size, Column3: (page - 1) * size})
	}
	items, err = articleList(items, err)
	if err != nil {
		return PaginatedArticles{}, err
	}
	return PaginatedArticles{items, count, page, size, pages}, nil
}
