package domains

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type Projects struct{ queries *queries.Queries }

func NewProjects(db storage.Connection) Projects { return Projects{queries: queries.New(db)} }
func (p Projects) InTx(tx storage.Tx) Projects {
	return Projects{queries: queries.New(storage.Unwrap(tx))}
}

type Project struct {
	ID              int32      `andurel:"id"`
	CreatedAt       time.Time  `andurel:"created_at"`
	UpdatedAt       time.Time  `andurel:"updated_at"`
	Published       bool       `andurel:"published"`
	Title           string     `andurel:"title"`
	Slug            string     `andurel:"slug"`
	StartedAt       *time.Time `andurel:"started_at"`
	Status          string     `andurel:"status"`
	Description     string     `andurel:"description"`
	MetaTitle       string     `andurel:"meta_title"`
	MetaDescription string     `andurel:"meta_description"`
	ImageLink       *string    `andurel:"image_link"`
	MetaImageLink   *string    `andurel:"meta_image_link"`
	Content         string     `andurel:"content"`
	ProjectUrl      *string    `andurel:"project_url"`
}

func (p Project) validationBuilder() *validation.ValidationBuilder {
	b := validation.NewBuilder()
	b.Required("title", p.Title)
	b.MaxLen("title", p.Title, 120)
	b.Required("slug", p.Slug)
	b.RequiredWhen(p.Published, "startedAt", p.StartedAt)
	b.RequiredWhen(p.Published, "status", p.Status)
	b.RequiredWhen(p.Published, "description", p.Description)
	b.RequiredWhen(p.Published, "metaTitle", p.MetaTitle)
	b.RequiredWhen(p.Published, "metaDescription", p.MetaDescription)
	b.RequiredWhen(p.Published, "imageLink", p.ImageLink)
	b.RequiredWhen(p.Published, "content", p.Content)
	b.URL("imageLink", p.ImageLink)
	b.URL("metaImageLink", p.MetaImageLink)
	b.MaxLen("status", p.Status, 80)
	b.MaxLen("metaTitle", p.MetaTitle, 60)
	b.RecommendedLenBetween("metaTitle", 50, 60)
	b.MaxLen("metaDescription", p.MetaDescription, 160)
	b.RecommendedLenBetween("metaDescription", 120, 160)
	b.MaxLen("projectUrl", p.ProjectUrl, 255)
	b.URL("projectUrl", p.ProjectUrl)
	return b
}
func (p Project) Validate() error { return p.validationBuilder().Err() }
func ProjectValidationRules(published bool) validation.Rules {
	return (Project{Published: published}).validationBuilder().Rules()
}

func (p Projects) Find(ctx context.Context, id int32) (Project, error) {
	return storage.Row(p.queries.GetProject[Project](ctx, id))
}
func (p Projects) FindForUpdate(ctx context.Context, id int32) (Project, error) {
	return storage.Row(p.queries.GetProjectForUpdate[Project](ctx, id))
}
func (p Projects) FindPublishedBySlug(ctx context.Context, slug string) (Project, error) {
	return storage.Row(p.queries.GetPublishedProjectBySlug[Project](ctx, slug))
}
func projectText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
func optionalProjectString(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return s
}
func (p Projects) Create(ctx context.Context, e Project) (Project, error) {
	e.ImageLink, e.MetaImageLink, e.ProjectUrl = optionalProjectString(e.ImageLink), optionalProjectString(e.MetaImageLink), optionalProjectString(e.ProjectUrl)
	if err := e.Validate(); err != nil {
		return Project{}, err
	}
	now := time.Now()
	return storage.Row(p.queries.CreateProject[Project](ctx, queries.CreateProjectParams{
		CreatedAt: now, Published: e.Published, Title: e.Title, Slug: e.Slug,
		StartedAt: userNullableTime(e.StartedAt), Status: e.Status, Description: e.Description,
		MetaTitle: e.MetaTitle, MetaDescription: e.MetaDescription, ImageLink: projectText(e.ImageLink),
		MetaImageLink: projectText(e.MetaImageLink), Content: e.Content, ProjectUrl: projectText(e.ProjectUrl),
	}))
}
func (p Projects) Save(ctx context.Context, e Project) (Project, error) {
	e.ImageLink, e.MetaImageLink, e.ProjectUrl = optionalProjectString(e.ImageLink), optionalProjectString(e.MetaImageLink), optionalProjectString(e.ProjectUrl)
	if err := e.Validate(); err != nil {
		return Project{}, err
	}
	return storage.Row(p.queries.UpdateProject[Project](ctx, queries.UpdateProjectParams{
		ID: e.ID, UpdatedAt: time.Now(), Published: e.Published, Title: e.Title, Slug: e.Slug,
		StartedAt: userNullableTime(e.StartedAt), Status: e.Status, Description: e.Description,
		MetaTitle: e.MetaTitle, MetaDescription: e.MetaDescription, ImageLink: projectText(e.ImageLink),
		MetaImageLink: projectText(e.MetaImageLink), Content: e.Content, ProjectUrl: projectText(e.ProjectUrl),
	}))
}
func (p Projects) Destroy(ctx context.Context, id int32) error {
	return p.queries.DeleteProject(ctx, id)
}
func (p Projects) LatestPublished(ctx context.Context, limit int) ([]Project, error) {
	if int64(limit) > math.MaxInt32 || int64(limit) < math.MinInt32 {
		return nil, fmt.Errorf("limit out of range for integer: %d", limit)
	}
	items, err := p.queries.LatestPublishedProjects[Project](ctx, int32(limit))
	if err == nil && items == nil {
		items = []Project{}
	}
	return items, err
}

type PaginatedProjects struct {
	Projects                               []Project
	TotalCount, Page, PageSize, TotalPages int64
}

func (p Projects) Paginate(ctx context.Context, page, size int64) (PaginatedProjects, error) {
	return p.paginate(ctx, page, size, false)
}
func (p Projects) PaginatePublished(ctx context.Context, page, size int64) (PaginatedProjects, error) {
	return p.paginate(ctx, page, size, true)
}
func (p Projects) paginate(ctx context.Context, page, size int64, published bool) (PaginatedProjects, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	var count int64
	var err error
	if published {
		count, err = p.queries.CountPublishedProjects(ctx)
	} else {
		count, err = p.queries.CountProjects(ctx)
	}
	if err != nil {
		return PaginatedProjects{}, err
	}
	pages := (count + size - 1) / size
	if published && pages > 0 && page > pages {
		page = pages
	}
	var items []Project
	if published {
		items, err = p.queries.ListPublishedProjects[Project](ctx, queries.ListPublishedProjectsParams{Column1: size, Column2: (page - 1) * size})
	} else {
		items, err = p.queries.ListProjects[Project](ctx, queries.ListProjectsParams{Column1: size, Column2: (page - 1) * size})
	}
	if err == nil && items == nil {
		items = []Project{}
	}
	return PaginatedProjects{Projects: items, TotalCount: count, Page: page, PageSize: size, TotalPages: pages}, err
}
