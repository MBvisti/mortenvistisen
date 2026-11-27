package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/mbvlabs/andurel/pkg/validation"
	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"
)

func editorialRules(rules validation.Rules) map[string]any {
	result := make(map[string]any, len(rules))
	for field, rules := range rules {
		items := make([]payloads.EditorialValidationRule, 0, len(rules))
		for _, rule := range rules {
			items = append(items, payloads.EditorialValidationRule{Code: rule.Code, Message: rule.Message, Params: rule.Params})
		}
		result[field] = items
	}
	return result
}

type TagsHandler struct {
	tags     domains.Tags
	renderer *inertia.Renderer
}

func NewTagsHandler(tags domains.Tags, renderer *inertia.Renderer) TagsHandler {
	return TagsHandler{tags, renderer}
}
func (h TagsHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminTagIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminTagCreate).Post(h.Create, middleware...)
	rt.Route(routes.AdminTagUpdate).Put(h.Update, middleware...)
	rt.Route(routes.AdminTagDestroy).Delete(h.Destroy, middleware...)
}

func tagDataList(tags []domains.Tag) []payloads.TagItem {
	items := make([]payloads.TagItem, 0, len(tags))
	for _, tag := range tags {
		items = append(items, payloads.TagItem{ID: tag.ID, CreatedAt: tag.CreatedAt, UpdatedAt: tag.UpdatedAt, Title: tag.Title})
	}
	return items
}
func (h TagsHandler) renderIndex(ctx context.Context, validationErr error) error {
	result, err := h.tags.PaginateWithUsage(ctx, articlePageNumber(ctx), 10)
	if err != nil {
		return err
	}
	items := make([]payloads.TagItem, 0, len(result.Tags))
	for _, tag := range result.Tags {
		items = append(items, payloads.TagItem{ID: tag.ID, CreatedAt: tag.CreatedAt, UpdatedAt: tag.UpdatedAt, Title: tag.Title, ArticleCount: tag.ArticleCount})
	}
	page := h.renderer.Page(ctx, "Admin/Tag/Index", inertia.FromStruct(payloads.TagIndexPageProps{
		Items: items,
		Pagination: payloads.EditorialPagination{
			Page: result.Page, PageSize: result.PageSize, TotalCount: result.TotalCount, TotalPages: result.TotalPages,
		},
		ValidationRules: editorialRules(domains.TagValidationRules()),
	}))
	if validationErr != nil {
		if rendered, ok := page.Errors(validationErr); ok {
			return rendered.Render()
		}
		return validationErr
	}
	return page.Render()
}
func (h TagsHandler) Index(ctx context.Context) error { return h.renderIndex(ctx, nil) }
func tagIndexURL(ctx context.Context) string {
	page := articlePageNumber(ctx)
	if page > 1 {
		return fmt.Sprintf("%s?page=%d", routes.AdminTagIndex.URL(), page)
	}
	return routes.AdminTagIndex.URL()
}
func (h TagsHandler) Create(ctx context.Context) error { return h.save(ctx, false) }
func (h TagsHandler) Update(ctx context.Context) error { return h.save(ctx, true) }
func (h TagsHandler) save(ctx context.Context, update bool) error {
	var id int32
	if update {
		var err error
		id, err = articleID(ctx)
		if err != nil {
			return anduin.BadRequest(err)
		}
	}
	var payload payloads.TagPayload
	if err := anduin.DecodeJSON(ctx, &payload); err != nil {
		return anduin.BadRequest(err)
	}
	var err error
	if update {
		_, err = h.tags.Update(ctx, id, payload.Title)
	} else {
		_, err = h.tags.Create(ctx, payload.Title)
	}
	if err != nil {
		if _, ok := h.renderer.Page(ctx, "Admin/Tag/Index", inertia.Props{}).Errors(err); ok {
			return h.renderIndex(ctx, err)
		}
		action := "create"
		if update {
			action = "update"
		}
		if e := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to %s tag: %v", action, err)); e != nil {
			return e
		}
	} else {
		message := "Tag created successfully"
		if update {
			message = "Tag updated successfully"
		}
		if e := kiks.AddFlash(ctx, kiks.FlashSuccess, message); e != nil {
			return e
		}
	}
	return h.renderer.Redirect(ctx, tagIndexURL(ctx), http.StatusSeeOther)
}
func (h TagsHandler) Destroy(ctx context.Context) error {
	id, err := articleID(ctx)
	if err != nil {
		return anduin.BadRequest(err)
	}
	err = h.tags.Destroy(ctx, id)
	if err != nil {
		if e := kiks.AddFlash(ctx, kiks.FlashError, fmt.Sprintf("Failed to delete tag: %v", err)); e != nil {
			return e
		}
	} else if e := kiks.AddFlash(ctx, kiks.FlashSuccess, "Tag deleted successfully"); e != nil {
		return e
	}
	return h.renderer.Redirect(ctx, tagIndexURL(ctx), http.StatusSeeOther)
}
