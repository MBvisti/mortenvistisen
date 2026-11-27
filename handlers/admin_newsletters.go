package handlers

import (
	"context"
	"encoding/json"
	"errors"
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

type AdminNewslettersHandler struct {
	newsletters     domains.Newsletters
	service         services.NewsletterService
	renderer        *inertia.Renderer
	maxRequestBytes int64
}

func NewAdminNewslettersHandler(newsletters domains.Newsletters, service services.NewsletterService, renderer *inertia.Renderer, maxUploadBytes int64) AdminNewslettersHandler {
	return AdminNewslettersHandler{newsletters, service, renderer, 2*maxUploadBytes + 5<<20}
}
func (h AdminNewslettersHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminNewsletterIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminNewsletterNew).Get(h.New, middleware...)
	rt.Route(routes.AdminNewsletterCreate).Post(h.Create, middleware...)
	rt.Route(routes.AdminNewsletterShow).Get(h.Show, middleware...)
	rt.Route(routes.AdminNewsletterEdit).Get(h.Edit, middleware...)
	rt.Route(routes.AdminNewsletterUpdate).Put(h.Update, middleware...)
	rt.Route(routes.AdminNewsletterDestroy).Delete(h.Destroy, middleware...)
}

func toNewsletterData(n domains.Newsletter) payloads.NewsletterItem {
	return payloads.NewsletterItem{
		ID: n.ID, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
		Title: n.Title, Slug: n.Slug.String, MetaTitle: n.MetaTitle, MetaDescription: n.MetaDescription,
		IsPublished: n.IsPublished.Bool, ReleasedAt: n.ReleasedAt.Time,
		ImageLink: n.ImageLink.String, MetaImageLink: n.MetaImageLink.String, Content: n.Content.String,
	}
}
func (h AdminNewslettersHandler) find(ctx context.Context) (domains.Newsletter, error) {
	id, err := strconv.ParseInt(anduin.PathValue(ctx, "id"), 10, 32)
	if err != nil {
		return domains.Newsletter{}, anduin.BadRequest(err)
	}
	item, err := h.newsletters.Find(ctx, int32(id))
	if errors.Is(err, domains.ErrNotFound) {
		return item, anduin.NotFound(err)
	}
	return item, err
}
func (h AdminNewslettersHandler) Index(ctx context.Context) error {
	page, _ := strconv.ParseInt(anduin.Request(ctx).URL.Query().Get("page"), 10, 64)
	result, err := h.newsletters.Paginate(ctx, page, 10)
	if err != nil {
		return err
	}
	items := make([]payloads.NewsletterItem, 0, len(result.Newsletters))
	for _, n := range result.Newsletters {
		items = append(items, toNewsletterData(n))
	}
	return h.renderer.Page(ctx, "Admin/Newsletter/Index", inertia.FromStruct(payloads.NewsletterIndexPageProps{
		Items: items,
		Pagination: payloads.EditorialPagination{
			Page: result.Page, PageSize: result.PageSize, TotalCount: result.TotalCount, TotalPages: result.TotalPages,
		},
	})).Render()
}
func (h AdminNewslettersHandler) Show(ctx context.Context) error {
	n, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Newsletter/Show", inertia.FromStruct(payloads.NewsletterShowPageProps{Item: toNewsletterData(n)})).Render()
}
func (h AdminNewslettersHandler) New(ctx context.Context) error {
	return h.renderer.Page(ctx, "Admin/Newsletter/Create", inertia.FromStruct(payloads.NewsletterCreatePageProps{ValidationRules: editorialRules(domains.NewsletterValidationRules(true))})).Render()
}
func (h AdminNewslettersHandler) Edit(ctx context.Context) error {
	n, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Newsletter/Edit", inertia.FromStruct(payloads.NewsletterEditPageProps{Item: toNewsletterData(n), ValidationRules: editorialRules(domains.NewsletterValidationRules(true))})).Render()
}

func (h AdminNewslettersHandler) bind(ctx context.Context) (payloads.NewsletterPayload, *multipart.FileHeader, *multipart.FileHeader, error) {
	var form payloads.NewsletterPayload
	r := anduin.Request(ctx)
	r.Body = http.MaxBytesReader(anduin.ResponseWriter(ctx), r.Body, h.maxRequestBytes)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return form, nil, nil, err
	}
	if err := json.Unmarshal([]byte(r.FormValue("payload")), &form); err != nil {
		return form, nil, nil, err
	}
	var cover, meta *multipart.FileHeader
	if files := r.MultipartForm.File["cover"]; len(files) > 1 {
		return form, nil, nil, errors.New("multiple cover files")
	} else if len(files) == 1 {
		cover = files[0]
	}
	if files := r.MultipartForm.File["metaImage"]; len(files) > 1 {
		return form, nil, nil, errors.New("multiple social image files")
	} else if len(files) == 1 {
		meta = files[0]
	}
	return form, cover, meta, nil
}
func (h AdminNewslettersHandler) Create(ctx context.Context) error { return h.save(ctx, false) }
func (h AdminNewslettersHandler) Update(ctx context.Context) error { return h.save(ctx, true) }
func (h AdminNewslettersHandler) save(ctx context.Context, update bool) error {
	var current domains.Newsletter
	if update {
		var err error
		current, err = h.find(ctx)
		if err != nil {
			return err
		}
	}
	form, cover, meta, err := h.bind(ctx)
	if err != nil {
		return anduin.BadRequest(err)
	}
	if r := anduin.Request(ctx); r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	item := domains.Newsletter{ID: current.ID, Title: form.Title, Slug: domains.NullString{String: form.Slug, Valid: form.Slug != ""}, MetaTitle: form.MetaTitle, MetaDescription: form.MetaDescription, IsPublished: domains.NullBool{Bool: form.IsPublished, Valid: true}, Content: domains.NullString{String: form.Content, Valid: form.Content != ""}}
	if update {
		item, err = h.service.Update(ctx, item, cover, meta, form.RemoveCover, form.RemoveMetaImage)
	} else {
		item, err = h.service.Create(ctx, item, cover, meta)
	}
	if err != nil {
		component := "Admin/Newsletter/Create"
		rules := editorialRules(domains.NewsletterValidationRules(true))
		props := inertia.FromStruct(payloads.NewsletterCreatePageProps{ValidationRules: rules})
		if update {
			component = "Admin/Newsletter/Edit"
			props = inertia.FromStruct(payloads.NewsletterEditPageProps{Item: toNewsletterData(current), ValidationRules: rules})
		}
		if page, ok := h.renderer.Page(ctx, component, props).Errors(err); ok {
			return page.Render()
		}
		return err
	}
	if err := kiks.AddFlash(ctx, kiks.FlashSuccess, "Newsletter saved successfully"); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminNewsletterShow.URL(item.ID), http.StatusSeeOther)
}
func (h AdminNewslettersHandler) Destroy(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	if err = h.newsletters.Destroy(ctx, item.ID); err != nil {
		return err
	}
	if err = kiks.AddFlash(ctx, kiks.FlashSuccess, "Newsletter destroyed successfully"); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminNewsletterIndex.URL(), http.StatusSeeOther)
}
