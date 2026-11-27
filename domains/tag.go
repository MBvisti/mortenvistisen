package domains

import (
	"context"
	"errors"
	"strings"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type Tag struct {
	ID        int32     `andurel:"id"`
	CreatedAt time.Time `andurel:"created_at"`
	UpdatedAt time.Time `andurel:"updated_at"`
	Title     string    `andurel:"title"`
}

type Tags struct{ queries *queries.Queries }

func NewTags(db storage.Connection) Tags { return Tags{queries: queries.New(db)} }
func (t Tags) InTx(tx storage.Tx) Tags   { return Tags{queries: queries.New(storage.Unwrap(tx))} }

func (t Tag) validationBuilder() *validation.ValidationBuilder {
	b := validation.NewBuilder()
	b.Required("title", t.Title)
	b.MaxLen("title", t.Title, 255)
	return b
}
func (t Tag) Validate() error              { return t.validationBuilder().Err() }
func TagValidationRules() validation.Rules { return (Tag{}).validationBuilder().Rules() }

func tagError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return validation.Field("title", "unique", "A tag with this title already exists.")
	}
	return err
}
func (t Tags) Find(ctx context.Context, id int32) (Tag, error) {
	return storage.Row(t.queries.GetTag[Tag](ctx, id))
}
func (t Tags) FindByTitle(ctx context.Context, title string) (Tag, error) {
	return storage.Row(t.queries.GetTagByTitle[Tag](ctx, title))
}
func (t Tags) FindByIDs(ctx context.Context, ids []int32) ([]Tag, error) {
	return tagList(t.queries.ListTagsByIDs[Tag](ctx, ids))
}
func (t Tags) Create(ctx context.Context, title string) (Tag, error) {
	item := Tag{Title: strings.TrimSpace(title)}
	if err := item.Validate(); err != nil {
		return Tag{}, err
	}
	item, err := storage.Row(t.queries.CreateTag[Tag](ctx, queries.CreateTagParams{CreatedAt: time.Now(), Title: item.Title}))
	return item, tagError(err)
}
func (t Tags) Update(ctx context.Context, id int32, title string) (Tag, error) {
	item := Tag{Title: strings.TrimSpace(title)}
	if err := item.Validate(); err != nil {
		return Tag{}, err
	}
	item, err := storage.Row(t.queries.UpdateTag[Tag](ctx, queries.UpdateTagParams{ID: id, UpdatedAt: time.Now(), Title: item.Title}))
	return item, tagError(err)
}
func (t Tags) Destroy(ctx context.Context, id int32) error {
	return t.queries.DeleteTag(ctx, id)
}

// ReplaceForArticle must run in the same transaction as the article write.
func (t Tags) ReplaceForArticle(ctx context.Context, id int32, ids []int32) error {
	if ids == nil {
		ids = []int32{}
	}
	if err := t.queries.DeleteOtherArticleTags(ctx, queries.DeleteOtherArticleTagsParams{ArticleID: id, Column2: ids}); err != nil {
		return err
	}
	for _, tagID := range ids {
		if err := t.queries.InsertArticleTag(ctx, queries.InsertArticleTagParams{ArticleID: id, TagID: tagID}); err != nil {
			return err
		}
	}
	return nil
}

type TagWithUsage struct {
	Tag
	ArticleCount int64 `andurel:"article_count"`
}
type PaginatedTagsWithUsage struct {
	Tags                                   []TagWithUsage
	TotalCount, Page, PageSize, TotalPages int64
}

func (t Tags) PaginateWithUsage(ctx context.Context, page, size int64) (PaginatedTagsWithUsage, error) {
	count, err := t.queries.CountTags(ctx)
	if err != nil {
		return PaginatedTagsWithUsage{}, err
	}
	page, size, pages := articlePage(page, size, count)
	rows, err := t.queries.ListTagsWithUsagePage[struct {
		ID           int32     `andurel:"id"`
		CreatedAt    time.Time `andurel:"created_at"`
		UpdatedAt    time.Time `andurel:"updated_at"`
		Title        string    `andurel:"title"`
		ArticleCount int64     `andurel:"article_count"`
	}](ctx, queries.ListTagsWithUsagePageParams{Column1: size, Column2: (page - 1) * size})
	if err != nil {
		return PaginatedTagsWithUsage{}, err
	}
	items := make([]TagWithUsage, 0, len(rows))
	for _, row := range rows {
		items = append(items, TagWithUsage{ID: row.ID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Title: row.Title, ArticleCount: row.ArticleCount})
	}
	return PaginatedTagsWithUsage{items, count, page, size, pages}, nil
}

func (t Tags) ForArticle(ctx context.Context, articleID int32) ([]Tag, error) {
	return tagList(t.queries.ListTagsForArticle[Tag](ctx, articleID))
}

func (t Tags) All(ctx context.Context) ([]Tag, error) {
	return tagList(t.queries.ListTags[Tag](ctx))
}

func tagList(tags []Tag, err error) ([]Tag, error) {
	if err == nil && tags == nil {
		tags = []Tag{}
	}
	return tags, err
}
