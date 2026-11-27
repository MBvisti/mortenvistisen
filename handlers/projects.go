package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/mbvlabs/andurel/pkg/validation"
	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"
	"mortenvistisen/services"
)

type ProjectsHandler struct {
	projects        domains.Projects
	service         services.ProjectService
	renderer        *inertia.Renderer
	maxRequestBytes int64
}

func NewProjectsHandler(projects domains.Projects, service services.ProjectService, renderer *inertia.Renderer, maxUploadBytes int64) ProjectsHandler {
	return ProjectsHandler{projects, service, renderer, 2*maxUploadBytes + 5<<20}
}

// Register must be given the admin authentication and authorization middleware.
func (h ProjectsHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminProjectIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminProjectShow).Get(h.Show, middleware...)
	rt.Route(routes.AdminProjectNew).Get(h.New, middleware...)
	rt.Route(routes.AdminProjectCreate).Post(h.Create, middleware...)
	rt.Route(routes.AdminProjectEdit).Get(h.Edit, middleware...)
	rt.Route(routes.AdminProjectUpdate).Put(h.Update, middleware...)
	rt.Route(routes.AdminProjectDestroy).Delete(h.Destroy, middleware...)
}

func projectData(p domains.Project) payloads.ProjectItem {
	d := payloads.ProjectItem{ID: p.ID, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, Published: p.Published, Title: p.Title, Slug: p.Slug, Status: p.Status, Description: p.Description, MetaTitle: p.MetaTitle, MetaDescription: p.MetaDescription, Content: p.Content}
	if p.StartedAt != nil {
		d.StartedAt = *p.StartedAt
	}
	if p.ImageLink != nil {
		d.ImageLink = *p.ImageLink
	}
	if p.MetaImageLink != nil {
		d.MetaImageLink = *p.MetaImageLink
	}
	if p.ProjectUrl != nil {
		d.ProjectUrl = *p.ProjectUrl
	}
	return d
}
func (h ProjectsHandler) Index(ctx context.Context) error {
	q := anduin.Request(ctx).URL.Query()
	page, err := strconv.ParseInt(q.Get("page"), 10, 64)
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.ParseInt(q.Get("per_page"), 10, 64)
	if err != nil || size < 1 || size > 100 {
		size = 25
	}
	result, err := h.projects.Paginate(ctx, page, size)
	if err != nil {
		return err
	}
	items := make([]payloads.ProjectItem, 0, len(result.Projects))
	for _, item := range result.Projects {
		items = append(items, projectData(item))
	}
	return h.renderer.Page(ctx, "Admin/Project/Index", inertia.FromStruct(payloads.ProjectIndexPageProps{Items: items})).Render()
}
func projectID(ctx context.Context) (int32, error) {
	id, err := strconv.ParseInt(anduin.PathValue(ctx, "id"), 10, 32)
	return int32(id), err
}
func (h ProjectsHandler) find(ctx context.Context) (domains.Project, error) {
	id, err := projectID(ctx)
	if err != nil {
		return domains.Project{}, anduin.BadRequest(err)
	}
	item, err := h.projects.Find(ctx, id)
	if err != nil {
		return item, anduin.NotFound(err)
	}
	return item, nil
}
func (h ProjectsHandler) Show(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Project/Show", inertia.FromStruct(payloads.ProjectShowPageProps{Item: projectData(item)})).Render()
}
func (h ProjectsHandler) New(ctx context.Context) error {
	return h.renderer.Page(ctx, "Admin/Project/Create", inertia.FromStruct(payloads.ProjectCreatePageProps{ValidationRules: editorialRules(domains.ProjectValidationRules(true))})).Render()
}
func (h ProjectsHandler) Edit(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Project/Edit", inertia.FromStruct(payloads.ProjectEditPageProps{Item: projectData(item), ValidationRules: editorialRules(domains.ProjectValidationRules(true))})).Render()
}

func (h ProjectsHandler) bind(ctx context.Context) (payloads.ProjectPayload, *multipart.FileHeader, *multipart.FileHeader, error) {
	r := anduin.Request(ctx)
	// Legacy CSRF lookup may already have parsed the body before the handler.
	// Enforce known lengths here too; the streaming limit must be installed
	// before CSRF middleware to cover pre-parsed or chunked bodies.
	if r.ContentLength > h.maxRequestBytes {
		return payloads.ProjectPayload{}, nil, nil, errors.New("project request is too large")
	}
	r.Body = http.MaxBytesReader(anduin.ResponseWriter(ctx), r.Body, h.maxRequestBytes)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return payloads.ProjectPayload{}, nil, nil, err
	}
	var form payloads.ProjectPayload
	payload := r.FormValue("payload")
	if payload == "" {
		return form, nil, nil, errors.New("project form payload is required")
	}
	if err := json.Unmarshal([]byte(payload), &form); err != nil {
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
func projectFromForm(f payloads.ProjectPayload, id int32) domains.Project {
	item := domains.Project{ID: id, Published: f.Published, Title: f.Title, Slug: f.Slug, Status: f.Status, Description: f.Description, MetaTitle: f.MetaTitle, MetaDescription: f.MetaDescription, Content: f.Content, ProjectUrl: &f.ProjectUrl}
	if t, err := time.Parse("2006-01-02", f.StartedAt); err == nil {
		item.StartedAt = &t
	}
	return item
}
func (h ProjectsHandler) Create(ctx context.Context) error { return h.save(ctx, false) }
func (h ProjectsHandler) Update(ctx context.Context) error { return h.save(ctx, true) }
func (h ProjectsHandler) save(ctx context.Context, update bool) error {
	var id int32
	if update {
		var err error
		id, err = projectID(ctx)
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
	var item domains.Project
	if update {
		item, err = h.service.Update(ctx, projectFromForm(form, id), cover, meta, form.RemoveCover, form.RemoveMetaImage)
	} else {
		item, err = h.service.Create(ctx, projectFromForm(form, id), cover, meta)
	}
	if err != nil {
		if fields, ok := validation.As(err); ok {
			component := "Admin/Project/Create"
			rules := editorialRules(domains.ProjectValidationRules(true))
			props := inertia.FromStruct(payloads.ProjectCreatePageProps{ValidationRules: rules})
			if update {
				component = "Admin/Project/Edit"
				current, findErr := h.projects.Find(ctx, id)
				if findErr != nil {
					return h.renderer.Page(ctx, "Errors/InternalError", inertia.Props{}).Status(http.StatusInternalServerError).Render()
				}
				props = inertia.FromStruct(payloads.ProjectEditPageProps{Item: projectData(current), ValidationRules: rules})
			}
			return h.renderer.Page(ctx, component, props).ValidationErrors(fields.ToMap()).Render()
		}
		action, target := "create", routes.AdminProjectNew.URL()
		if update {
			action, target = "update", routes.AdminProjectEdit.URL(id)
		}
		if flashErr := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to %s project: %v", action, err)); flashErr != nil {
			return flashErr
		}
		return h.renderer.Redirect(ctx, target, http.StatusSeeOther)
	}
	message := "Project created successfully"
	if update {
		message = "Project updated successfully"
	}
	if err := kiks.AddFlash(ctx, kiks.FlashSuccess, message); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminProjectShow.URL(item.ID), http.StatusSeeOther)
}
func (h ProjectsHandler) Destroy(ctx context.Context) error {
	id, err := projectID(ctx)
	if err != nil {
		return anduin.BadRequest(err)
	}
	err = h.projects.Destroy(ctx, id)
	if err != nil {
		if e := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to delete project: %v", err)); e != nil {
			return e
		}
	} else if e := kiks.AddFlash(ctx, kiks.FlashSuccess, "Project destroyed successfully"); e != nil {
		return e
	}
	return h.renderer.Redirect(ctx, routes.AdminProjectIndex.URL(), http.StatusSeeOther)
}
