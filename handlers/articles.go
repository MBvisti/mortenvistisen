package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"
	"mortenvistisen/services"
)

type ArticlesHandler struct {
	articles        domains.Articles
	tags            domains.Tags
	service         services.ArticleService
	renderer        *inertia.Renderer
	maxRequestBytes int64
}

func NewArticlesHandler(articles domains.Articles, tags domains.Tags, service services.ArticleService, renderer *inertia.Renderer, maxUploadBytes int64) ArticlesHandler {
	return ArticlesHandler{articles, tags, service, renderer, 2*maxUploadBytes + 5<<20}
}

// Register requires admin middleware; pass it at registration.
func (h ArticlesHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminArticleIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminArticleShow).Get(h.Show, middleware...)
	rt.Route(routes.AdminArticleNew).Get(h.New, middleware...)
	rt.Route(routes.AdminArticleCreate).Post(h.Create, middleware...)
	rt.Route(routes.AdminArticleEdit).Get(h.Edit, middleware...)
	rt.Route(routes.AdminArticleUpdate).Put(h.Update, middleware...)
	rt.Route(routes.AdminArticleDestroy).Delete(h.Destroy, middleware...)
}

func articleData(a domains.Article) payloads.ArticleItem {
	return payloads.ArticleItem{ID: a.ID, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, FirstPublishedAt: a.FirstPublishedAt.Time, Published: a.Published, Title: a.Title, Excerpt: a.Excerpt.String, MetaTitle: a.MetaTitle.String, MetaDescription: a.MetaDescription.String, Slug: a.Slug, ImageLink: a.ImageLink.String, MetaImageLink: a.MetaImageLink.String, ReadTime: a.ReadTime.Int32, Content: a.Content.String}
}

func articlePageNumber(ctx context.Context) int64 {
	page, err := strconv.ParseInt(anduin.Request(ctx).URL.Query().Get("page"), 10, 64)
	if err != nil || page < 1 {
		return 1
	}
	return page
}
func (h ArticlesHandler) Index(ctx context.Context) error {
	status := anduin.Request(ctx).URL.Query().Get("status")
	var filter domains.ArticleFilter
	if status == "published" || status == "draft" {
		published := status == "published"
		filter.Published = &published
	} else {
		status = ""
	}
	result, err := h.articles.Paginate(ctx, filter, articlePageNumber(ctx), 10)
	if err != nil {
		return err
	}
	items := make([]payloads.ArticleItem, 0, len(result.Articles))
	for _, a := range result.Articles {
		items = append(items, articleData(a))
	}
	return h.renderer.Page(ctx, "Admin/Article/Index", inertia.FromStruct(payloads.ArticleIndexPageProps{
		Items: items,
		Pagination: payloads.EditorialPagination{
			Page: result.Page, PageSize: result.PageSize, TotalCount: result.TotalCount, TotalPages: result.TotalPages,
		},
		Filters: payloads.EditorialFilters{Status: status},
	})).Render()
}
func articleID(ctx context.Context) (int32, error) {
	n, err := strconv.ParseInt(anduin.PathValue(ctx, "id"), 10, 32)
	return int32(n), err
}
func (h ArticlesHandler) find(ctx context.Context) (domains.Article, error) {
	id, err := articleID(ctx)
	if err != nil {
		return domains.Article{}, anduin.BadRequest(err)
	}
	item, err := h.articles.Find(ctx, id)
	if errors.Is(err, domains.ErrNotFound) {
		return item, anduin.NotFound(err)
	}
	return item, err
}
func (h ArticlesHandler) dataWithTags(ctx context.Context, item domains.Article) (payloads.ArticleItem, error) {
	tags, err := h.tags.ForArticle(ctx, item.ID)
	if err != nil {
		return payloads.ArticleItem{}, err
	}
	data := articleData(item)
	tagItems := tagDataList(tags)
	data.Tags = &tagItems
	return data, nil
}
func (h ArticlesHandler) Show(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	data, err := h.dataWithTags(ctx, item)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Article/Show", inertia.FromStruct(payloads.ArticleShowPageProps{Item: data})).Render()
}
func (h ArticlesHandler) formProps(ctx context.Context, item *domains.Article) (inertia.Props, error) {
	tags, err := h.tags.All(ctx)
	if err != nil {
		return nil, err
	}
	rules, options := editorialRules(domains.ArticleValidationRules(true)), tagDataList(tags)
	if item != nil {
		data, err := h.dataWithTags(ctx, *item)
		if err != nil {
			return nil, err
		}
		return inertia.FromStruct(payloads.ArticleEditPageProps{Item: data, ValidationRules: rules, TagOptions: options}), nil
	}
	return inertia.FromStruct(payloads.ArticleCreatePageProps{ValidationRules: rules, TagOptions: options}), nil
}
func (h ArticlesHandler) New(ctx context.Context) error {
	props, err := h.formProps(ctx, nil)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Article/Create", props).Render()
}
func (h ArticlesHandler) Edit(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	props, err := h.formProps(ctx, &item)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Article/Edit", props).Render()
}

func articleFromForm(f payloads.ArticlePayload, id int32) domains.Article {
	return domains.Article{ID: id, Published: f.Published, Title: f.Title, Slug: f.Slug, Excerpt: domains.NullString{String: f.Excerpt, Valid: true}, MetaTitle: domains.NullString{String: f.MetaTitle, Valid: true}, MetaDescription: domains.NullString{String: f.MetaDescription, Valid: true}, ReadTime: domains.NullInt32{Int32: f.ReadTime, Valid: true}, Content: domains.NullString{String: f.Content, Valid: true}}
}
func (h ArticlesHandler) bind(ctx context.Context) (payloads.ArticlePayload, *multipart.FileHeader, *multipart.FileHeader, error) {
	r := anduin.Request(ctx)
	r.Body = http.MaxBytesReader(anduin.ResponseWriter(ctx), r.Body, h.maxRequestBytes)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return payloads.ArticlePayload{}, nil, nil, err
	}
	var form payloads.ArticlePayload
	if r.FormValue("payload") == "" {
		return form, nil, nil, errors.New("article form payload is required")
	}
	if err := json.Unmarshal([]byte(r.FormValue("payload")), &form); err != nil {
		return form, nil, nil, err
	}
	files := r.MultipartForm.File
	if len(files["cover"]) > 1 || len(files["metaImage"]) > 1 {
		return form, nil, nil, errors.New("only one image per field is allowed")
	}
	var cover, meta *multipart.FileHeader
	if len(files["cover"]) == 1 {
		cover = files["cover"][0]
	}
	if len(files["metaImage"]) == 1 {
		meta = files["metaImage"][0]
	}
	return form, cover, meta, nil
}
func (h ArticlesHandler) Create(ctx context.Context) error { return h.save(ctx, false) }
func (h ArticlesHandler) Update(ctx context.Context) error { return h.save(ctx, true) }
func (h ArticlesHandler) save(ctx context.Context, update bool) error {
	var id int32
	if update {
		var err error
		id, err = articleID(ctx)
		if err != nil {
			return anduin.BadRequest(err)
		}
	}
	form, cover, meta, err := h.bind(ctx)
	if r := anduin.Request(ctx); r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		return anduin.BadRequest(err)
	}
	selection := services.ArticleTagSelection{TagIDs: form.TagIDs, NewTagTitles: form.NewTags}
	var item domains.Article
	if update {
		item, err = h.service.Update(ctx, articleFromForm(form, id), selection, cover, meta, form.RemoveCover, form.RemoveMetaImage)
	} else {
		item, err = h.service.Create(ctx, articleFromForm(form, id), selection, cover, meta)
	}
	if err != nil {
		component := "Admin/Article/Create"
		var current *domains.Article
		if update {
			component = "Admin/Article/Edit"
			found, findErr := h.articles.Find(ctx, id)
			if findErr != nil {
				return findErr
			}
			current = &found
		}
		props, propsErr := h.formProps(ctx, current)
		if propsErr != nil {
			return propsErr
		}
		if page, ok := h.renderer.Page(ctx, component, props).Errors(err); ok {
			return page.Render()
		}
		action, target := "create", routes.AdminArticleNew.URL()
		if update {
			action, target = "update", routes.AdminArticleEdit.URL(id)
		}
		if flashErr := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to %s article: %v", action, err)); flashErr != nil {
			return flashErr
		}
		return h.renderer.Redirect(ctx, target, http.StatusSeeOther)
	}
	message := "Article created successfully"
	if update {
		message = "Article updated successfully"
	}
	if err := kiks.AddFlash(ctx, kiks.FlashSuccess, message); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminArticleShow.URL(item.ID), http.StatusSeeOther)
}
func (h ArticlesHandler) Destroy(ctx context.Context) error {
	id, err := articleID(ctx)
	if err != nil {
		return anduin.BadRequest(err)
	}
	err = h.articles.Destroy(ctx, id)
	if err != nil {
		if e := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to delete article: %v", err)); e != nil {
			return e
		}
	} else if e := kiks.AddFlash(ctx, kiks.FlashSuccess, "Article destroyed successfully"); e != nil {
		return e
	}
	return h.renderer.Redirect(ctx, routes.AdminArticleIndex.URL(), http.StatusSeeOther)
}
