package handlers

import (
	"context"
	"slices"
	"strconv"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/internal/markdown"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
)

type PagesHandler struct {
	renderer    *inertia.Renderer
	articles    domains.Articles
	projects    domains.Projects
	newsletters domains.Newsletters
	tags        domains.Tags
}

const publicPageSize = 12

func NewPagesHandler(renderer *inertia.Renderer, articles domains.Articles, projects domains.Projects, newsletters domains.Newsletters, tags domains.Tags) PagesHandler {
	return PagesHandler{renderer, articles, projects, newsletters, tags}
}

func (p PagesHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.HomePage).Get(p.Home, middleware...)
	rt.Route(routes.AboutPage).Get(p.About, middleware...)
	rt.Route(routes.PostIndex).Get(p.PostIndex, middleware...)
	rt.Route(routes.PostShow).Get(p.PostShow, middleware...)
	rt.Route(routes.ProjectIndex).Get(p.ProjectIndex, middleware...)
	rt.Route(routes.ProjectShow).Get(p.ProjectShow, middleware...)
	rt.Route(routes.NewsletterIndex).Get(p.NewsletterIndex, middleware...)
	rt.Route(routes.NewsletterShow).Get(p.NewsletterShow, middleware...)
}

func nullableString(s domains.NullString) *string {
	if s.Valid {
		return &s.String
	}
	return nil
}
func nullableTime(t domains.NullTime) *time.Time {
	if t.Valid {
		return &t.Time
	}
	return nil
}
func nullableInt(n domains.NullInt32) *int32 {
	if n.Valid {
		return &n.Int32
	}
	return nil
}
func postProp(a domains.Article) payloads.PublicPost {
	return payloads.PublicPost{Slug: a.Slug, Title: a.Title, Excerpt: nullableString(a.Excerpt), FirstPublishedAt: nullableTime(a.FirstPublishedAt), UpdatedAt: a.UpdatedAt, ReadTime: nullableInt(a.ReadTime), ImageLink: nullableString(a.ImageLink), MetaTitle: nullableString(a.MetaTitle), MetaDescription: nullableString(a.MetaDescription), MetaImageLink: nullableString(a.MetaImageLink)}
}
func projectProp(a domains.Project) payloads.PublicProject {
	return payloads.PublicProject{Slug: a.Slug, Title: a.Title, Description: a.Description, StartedAt: a.StartedAt, UpdatedAt: a.UpdatedAt, Status: a.Status, ImageLink: a.ImageLink, ProjectURL: a.ProjectUrl, MetaTitle: a.MetaTitle, MetaDescription: a.MetaDescription, MetaImageLink: a.MetaImageLink}
}
func newsletterProp(a domains.Newsletter) payloads.PublicNewsletter {
	return payloads.PublicNewsletter{Slug: a.Slug.String, Title: a.Title, ReleasedAt: nullableTime(a.ReleasedAt), UpdatedAt: a.UpdatedAt, MetaDescription: a.MetaDescription, ImageLink: nullableString(a.ImageLink), MetaTitle: a.MetaTitle, MetaImageLink: nullableString(a.MetaImageLink)}
}
func propsOf[T, P any](items []T, f func(T) P) []P {
	result := make([]P, 0, len(items))
	for _, item := range items {
		result = append(result, f(item))
	}
	return result
}

func (p PagesHandler) Home(ctx context.Context) error {
	articles, err := p.articles.LatestPublished(ctx, 3)
	if err != nil {
		return err
	}
	projects, err := p.projects.LatestPublished(ctx, 2)
	if err != nil {
		return err
	}
	newsletters, err := p.newsletters.LatestPublished(ctx, 1)
	if err != nil {
		return err
	}
	return p.renderer.Page(ctx, "Public/Home", inertia.FromStruct(payloads.PublicHomeProps{Articles: propsOf(articles, postProp), Projects: propsOf(projects, projectProp), Newsletters: propsOf(newsletters, newsletterProp)})).SSR().Render()
}
func (p PagesHandler) About(ctx context.Context) error {
	return p.renderer.Page(ctx, "Public/About", inertia.Props{}).SSR().Render()
}
func publicPage(ctx context.Context) (int64, bool) {
	value := anduin.Query(ctx, "page")
	if value == "" {
		return 1, true
	}
	page, err := strconv.ParseInt(value, 10, 64)
	return page, err == nil && page > 0 && value == strconv.FormatInt(page, 10)
}
func pageExists(page, total int64) bool { return page == 1 || page <= total }
func (p PagesHandler) PostIndex(ctx context.Context) error {
	page, ok := publicPage(ctx)
	if !ok {
		return domains.ErrNotFound
	}
	result, err := p.articles.PaginatePublished(ctx, page, publicPageSize)
	if err != nil {
		return err
	}
	if !pageExists(page, result.TotalPages) {
		return domains.ErrNotFound
	}
	return p.renderer.Page(ctx, "Public/Posts", inertia.FromStruct(payloads.PublicPostsProps{Items: propsOf(result.Articles, postProp), CurrentPage: result.Page, TotalPages: result.TotalPages})).SSR().Render()
}
func (p PagesHandler) ProjectIndex(ctx context.Context) error {
	page, ok := publicPage(ctx)
	if !ok {
		return domains.ErrNotFound
	}
	result, err := p.projects.PaginatePublished(ctx, page, publicPageSize)
	if err != nil {
		return err
	}
	if !pageExists(page, result.TotalPages) {
		return domains.ErrNotFound
	}
	return p.renderer.Page(ctx, "Public/Projects", inertia.FromStruct(payloads.PublicProjectsProps{Items: propsOf(result.Projects, projectProp), CurrentPage: result.Page, TotalPages: result.TotalPages})).SSR().Render()
}
func (p PagesHandler) NewsletterIndex(ctx context.Context) error {
	page, ok := publicPage(ctx)
	if !ok {
		return domains.ErrNotFound
	}
	result, err := p.newsletters.PaginatePublished(ctx, page, publicPageSize)
	if err != nil {
		return err
	}
	if !pageExists(page, result.TotalPages) {
		return domains.ErrNotFound
	}
	return p.renderer.Page(ctx, "Public/Newsletters", inertia.FromStruct(payloads.PublicNewslettersProps{Items: propsOf(result.Newsletters, newsletterProp), CurrentPage: result.Page, TotalPages: result.TotalPages})).SSR().Render()
}
func (p PagesHandler) PostShow(ctx context.Context) error {
	item, err := p.articles.FindPublishedBySlug(ctx, anduin.PathValue(ctx, "slug"))
	if err != nil {
		return err
	}
	tags, err := p.tags.ForArticle(ctx, item.ID)
	if err != nil {
		return err
	}
	content, headings, err := markdown.RenderMarkdown(item.Content.String)
	if err != nil {
		return err
	}
	related, err := p.articles.PublishedNeighbors(ctx, item.ID)
	if err != nil {
		return err
	}
	archivePage, err := p.articles.PublishedArchivePage(ctx, item, publicPageSize)
	if err != nil {
		return err
	}
	tagProps := make([]payloads.PublicTag, 0, len(tags))
	for _, tag := range tags {
		tagProps = append(tagProps, payloads.PublicTag{Title: tag.Title})
	}
	return p.renderer.Page(ctx, "Public/Post", inertia.FromStruct(payloads.PublicPostProps{Item: postProp(item), Content: content, Headings: propsOf(headings, headingProp), Related: propsOf(related, postProp), Tags: tagProps, ArchivePage: archivePage})).SSR().Render()
}
func (p PagesHandler) ProjectShow(ctx context.Context) error {
	item, err := p.projects.FindPublishedBySlug(ctx, anduin.PathValue(ctx, "slug"))
	if err != nil {
		return err
	}
	content, headings, err := markdown.RenderMarkdown(item.Content)
	if err != nil {
		return err
	}
	related, err := p.projects.LatestPublished(ctx, 4)
	if err != nil {
		return err
	}
	related = slices.DeleteFunc(related, func(a domains.Project) bool { return a.ID == item.ID })
	related = related[:min(3, len(related))]
	return p.renderer.Page(ctx, "Public/Project", inertia.FromStruct(payloads.PublicProjectProps{Item: projectProp(item), Content: content, Headings: propsOf(headings, headingProp), Related: propsOf(related, projectProp)})).SSR().Render()
}
func (p PagesHandler) NewsletterShow(ctx context.Context) error {
	item, err := p.newsletters.FindPublishedBySlug(ctx, anduin.PathValue(ctx, "slug"))
	if err != nil {
		return err
	}
	content, headings, err := markdown.RenderMarkdown(item.Content.String)
	if err != nil {
		return err
	}
	related, err := p.newsletters.LatestPublished(ctx, 4)
	if err != nil {
		return err
	}
	related = slices.DeleteFunc(related, func(a domains.Newsletter) bool { return a.ID == item.ID })
	related = related[:min(3, len(related))]
	return p.renderer.Page(ctx, "Public/Newsletter", inertia.FromStruct(payloads.PublicNewsletterProps{Item: newsletterProp(item), Content: content, Headings: propsOf(headings, headingProp), Related: propsOf(related, newsletterProp)})).SSR().Render()
}

func headingProp(h markdown.HeadingInfo) payloads.PublicHeading {
	return payloads.PublicHeading{Text: h.Text, ID: h.ID}
}
