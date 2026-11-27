package domains

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

// Newsletter uses the legacy nullable representations so public rendering can
// distinguish absent values from empty ones.
type Newsletter struct {
	ID              int32          `andurel:"id"`
	CreatedAt       time.Time      `andurel:"created_at"`
	UpdatedAt       time.Time      `andurel:"updated_at"`
	Title           string         `andurel:"title"`
	Slug            sql.NullString `andurel:"slug"`
	MetaTitle       string         `andurel:"meta_title"`
	MetaDescription string         `andurel:"meta_description"`
	IsPublished     sql.NullBool   `andurel:"is_published"`
	ReleasedAt      sql.NullTime   `andurel:"released_at"`
	Content         sql.NullString `andurel:"content"`
	ImageLink       sql.NullString `andurel:"image_link"`
	MetaImageLink   sql.NullString `andurel:"meta_image_link"`
}

type Newsletters struct{ queries *queries.Queries }

func NewNewsletters(db storage.Connection) Newsletters { return Newsletters{queries: queries.New(db)} }
func (n Newsletters) InTx(tx storage.Tx) Newsletters {
	return Newsletters{queries: queries.New(storage.Unwrap(tx))}
}

func (n Newsletters) FindPublishedBySlug(ctx context.Context, slug string) (Newsletter, error) {
	return storage.Row(n.queries.GetPublishedNewsletterBySlug[Newsletter](ctx, pgtype.Text{String: slug, Valid: true}))
}

func (n Newsletters) Find(ctx context.Context, id int32) (Newsletter, error) {
	return storage.Row(n.queries.GetNewsletter[Newsletter](ctx, id))
}

func (n Newsletters) FindForUpdate(ctx context.Context, id int32) (Newsletter, error) {
	return storage.Row(n.queries.GetNewsletterForUpdate[Newsletter](ctx, id))
}

func (n Newsletter) validationBuilder(published bool) *validation.ValidationBuilder {
	b := validation.NewBuilder()
	b.Required("title", n.Title)
	b.MaxLen("title", n.Title, 60)
	b.RecommendedLenBetween("title", 50, 60)
	b.Required("slug", n.Slug.String)
	b.MaxLen("metaTitle", n.MetaTitle, 60)
	b.RecommendedLenBetween("metaTitle", 50, 60)
	b.MaxLen("metaDescription", n.MetaDescription, 160)
	b.RecommendedLenBetween("metaDescription", 120, 160)
	b.URL("imageLink", n.ImageLink)
	b.URL("metaImageLink", n.MetaImageLink)
	if published {
		b.Required("releasedAt", n.ReleasedAt)
		b.Required("metaTitle", n.MetaTitle)
		b.Required("metaDescription", n.MetaDescription)
		b.Required("imageLink", n.ImageLink.String)
		b.Required("content", n.Content.String)
	}
	return b
}

func (n Newsletter) Validate() error { return n.validationBuilder(n.IsPublished.Bool).Err() }
func NewsletterValidationRules(published bool) validation.Rules {
	return (Newsletter{}).validationBuilder(published).Rules()
}

func (n Newsletters) Save(ctx context.Context, item Newsletter) (Newsletter, error) {
	if item.IsPublished.Bool && !item.ReleasedAt.Valid {
		item.ReleasedAt = sql.NullTime{Time: time.Now(), Valid: true}
	}
	if err := item.Validate(); err != nil {
		return Newsletter{}, err
	}
	now := time.Now()
	slug := pgtype.Text{String: item.Slug.String, Valid: item.Slug.Valid}
	published := pgtype.Bool{Bool: item.IsPublished.Bool, Valid: item.IsPublished.Valid}
	released := pgtype.Timestamptz{Time: item.ReleasedAt.Time, Valid: item.ReleasedAt.Valid}
	content := pgtype.Text{String: item.Content.String, Valid: item.Content.Valid}
	image := pgtype.Text{String: item.ImageLink.String, Valid: item.ImageLink.Valid}
	metaImage := pgtype.Text{String: item.MetaImageLink.String, Valid: item.MetaImageLink.Valid}
	if item.ID == 0 {
		return storage.Row(n.queries.CreateNewsletter[Newsletter](ctx, queries.CreateNewsletterParams{
			CreatedAt: now, Title: item.Title, Slug: slug, MetaTitle: item.MetaTitle, MetaDescription: item.MetaDescription,
			IsPublished: published, ReleasedAt: released, Content: content, ImageLink: image, MetaImageLink: metaImage,
		}))
	}
	return storage.Row(n.queries.UpdateNewsletter[Newsletter](ctx, queries.UpdateNewsletterParams{
		ID: item.ID, UpdatedAt: now, Title: item.Title, Slug: slug, MetaTitle: item.MetaTitle, MetaDescription: item.MetaDescription,
		IsPublished: published, ReleasedAt: released, Content: content, ImageLink: image, MetaImageLink: metaImage,
	}))
}

func (n Newsletters) Destroy(ctx context.Context, id int32) error {
	return n.queries.DeleteNewsletter(ctx, id)
}

func (n Newsletters) Paginate(ctx context.Context, page, pageSize int64) (PaginatedNewsletters, error) {
	req := storage.Page(page, pageSize)
	count, err := n.queries.CountNewsletters(ctx)
	if err != nil {
		return PaginatedNewsletters{}, err
	}
	totalPages := (count + req.PageSize - 1) / req.PageSize
	if totalPages > 0 && req.Page > totalPages {
		req = storage.Page(totalPages, req.PageSize)
	}
	items, err := n.queries.ListNewsletters[Newsletter](ctx, queries.ListNewslettersParams{Column1: int64(req.Limit), Column2: int64(req.Offset)})
	if err != nil {
		return PaginatedNewsletters{}, err
	}
	if items == nil {
		items = []Newsletter{}
	}
	return PaginatedNewsletters{Newsletters: items, TotalCount: count, Page: req.Page, PageSize: req.PageSize, TotalPages: totalPages}, nil
}

func (n Newsletters) LatestPublished(ctx context.Context, limit int) ([]Newsletter, error) {
	if int64(limit) > math.MaxInt32 || int64(limit) < math.MinInt32 {
		return nil, fmt.Errorf("limit out of range for integer: %d", limit)
	}
	items, err := n.queries.LatestPublishedNewsletters[Newsletter](ctx, int32(limit))
	if err == nil && items == nil {
		items = []Newsletter{}
	}
	return items, err
}

type PaginatedNewsletters struct {
	Newsletters                            []Newsletter
	TotalCount, Page, PageSize, TotalPages int64
}

func (n Newsletters) PaginatePublished(ctx context.Context, page, pageSize int64) (PaginatedNewsletters, error) {
	req := storage.Page(page, pageSize)
	count, err := n.queries.CountPublishedNewsletters(ctx)
	if err != nil {
		return PaginatedNewsletters{}, err
	}
	totalPages := (count + req.PageSize - 1) / req.PageSize
	if totalPages > 0 && req.Page > totalPages {
		req = storage.Page(totalPages, req.PageSize)
	}
	items, err := n.queries.ListPublishedNewsletters[Newsletter](ctx, queries.ListPublishedNewslettersParams{Column1: int64(req.Limit), Column2: int64(req.Offset)})
	if err != nil {
		return PaginatedNewsletters{}, err
	}
	if items == nil {
		items = []Newsletter{}
	}
	return PaginatedNewsletters{Newsletters: items, TotalCount: count, Page: req.Page, PageSize: req.PageSize, TotalPages: totalPages}, nil
}
