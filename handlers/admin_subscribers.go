package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"
	"mortenvistisen/services"
)

type AdminSubscribersHandler struct {
	subscribers  domains.Subscribers
	confirmation services.SubscriberConfirmation
	renderer     *inertia.Renderer
}

func NewAdminSubscribersHandler(s domains.Subscribers, c services.SubscriberConfirmation, r *inertia.Renderer) AdminSubscribersHandler {
	return AdminSubscribersHandler{s, c, r}
}

// Register must be mounted behind admin authentication.
func (h AdminSubscribersHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminSubscriberIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminSubscriberNew).Get(h.New, middleware...)
	rt.Route(routes.AdminSubscriberCreate).Post(h.Create, middleware...)
	rt.Route(routes.AdminSubscriberShow).Get(h.Show, middleware...)
	rt.Route(routes.AdminSubscriberEdit).Get(h.Edit, middleware...)
	rt.Route(routes.AdminSubscriberUpdate).Put(h.Update, middleware...)
	rt.Route(routes.AdminSubscriberDestroy).Delete(h.Destroy, middleware...)
	rt.Route(routes.AdminSubscriberBulkDestroy).Delete(h.BulkDestroy, middleware...)
	rt.Route(routes.AdminSubscriberConfirmationCreate).Post(h.SendConfirmation, middleware...)
}

func toSubscriberData(s domains.Subscriber) payloads.AdminSubscriber {
	return payloads.AdminSubscriber{ID: s.ID, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt, Email: s.Email.String, SubscribedAt: s.SubscribedAt.Time, Referer: s.Referer.String, IsVerified: s.IsVerified.Bool}
}

func subscriberRules() payloads.OperationsSubscriberValidationRules {
	rules := domains.SubscriberValidationRules()
	convert := func(field string) []payloads.OperationsValidationRule {
		var result []payloads.OperationsValidationRule
		for _, entry := range rules[field] {
			result = append(result, payloads.OperationsValidationRule{Code: entry.Code, Message: entry.Message, Params: entry.Params})
		}
		return result
	}
	return payloads.OperationsSubscriberValidationRules{Email: convert("email"), SubscribedAt: convert("subscribedAt"), Referer: convert("referer")}
}

func (h AdminSubscribersHandler) find(ctx context.Context) (domains.Subscriber, error) {
	id, err := strconv.ParseInt(anduin.PathValue(ctx, "id"), 10, 32)
	if err != nil {
		return domains.Subscriber{}, anduin.BadRequest(err)
	}
	item, err := h.subscribers.Find(ctx, int32(id))
	if errors.Is(err, domains.ErrNotFound) {
		return item, anduin.NotFound(err)
	}
	return item, err
}

func (h AdminSubscribersHandler) Index(ctx context.Context) error {
	page, _ := strconv.ParseInt(anduin.Request(ctx).URL.Query().Get("page"), 10, 64)
	result, err := h.subscribers.Paginate(ctx, page, 10)
	if err != nil {
		return err
	}
	items := make([]payloads.AdminSubscriber, 0, len(result.Items))
	for _, s := range result.Items {
		items = append(items, toSubscriberData(s))
	}
	return h.renderer.Page(ctx, "Admin/Subscriber/Index", inertia.FromStruct(payloads.AdminSubscriberIndexPageProps{Items: items, Pagination: payloads.OperationsPagination{Page: result.Page, PageSize: result.PageSize, TotalCount: result.TotalCount, TotalPages: result.TotalPages}})).Render()
}
func (h AdminSubscribersHandler) Show(ctx context.Context) error {
	s, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Subscriber/Show", inertia.FromStruct(payloads.AdminSubscriberShowPageProps{Item: toSubscriberData(s)})).Render()
}
func (h AdminSubscribersHandler) New(ctx context.Context) error {
	return h.renderer.Page(ctx, "Admin/Subscriber/Create", inertia.FromStruct(payloads.AdminSubscriberCreatePageProps{ValidationRules: subscriberRules()})).Render()
}
func (h AdminSubscribersHandler) Edit(ctx context.Context) error {
	s, err := h.find(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Subscriber/Edit", inertia.FromStruct(payloads.AdminSubscriberEditPageProps{Item: toSubscriberData(s), ValidationRules: subscriberRules()})).Render()
}

func (h AdminSubscribersHandler) Create(ctx context.Context) error { return h.save(ctx, false) }
func (h AdminSubscribersHandler) Update(ctx context.Context) error { return h.save(ctx, true) }
func (h AdminSubscribersHandler) save(ctx context.Context, update bool) error {
	var current domains.Subscriber
	if update {
		var err error
		current, err = h.find(ctx)
		if err != nil {
			return err
		}
	}
	var form payloads.AdminSubscriberPayload
	if err := anduin.DecodeJSON(ctx, &form); err != nil {
		return anduin.BadRequest(err)
	}
	date, err := time.Parse("2006-01-02", form.SubscribedAt)
	item := domains.Subscriber{ID: current.ID, Email: domains.NullString{String: form.Email, Valid: true}, SubscribedAt: domains.NullTime{Time: date, Valid: err == nil}, Referer: domains.NullString{String: form.Referer, Valid: form.Referer != ""}, IsVerified: domains.NullBool{Bool: form.IsVerified, Valid: true}}
	item, err = h.subscribers.Save(ctx, item)
	if err != nil {
		component := "Admin/Subscriber/Create"
		props := inertia.FromStruct(payloads.AdminSubscriberCreatePageProps{ValidationRules: subscriberRules()})
		if update {
			component = "Admin/Subscriber/Edit"
			props = inertia.FromStruct(payloads.AdminSubscriberEditPageProps{Item: toSubscriberData(current), ValidationRules: subscriberRules()})
		}
		if page, ok := h.renderer.Page(ctx, component, props).Errors(err); ok {
			return page.Render()
		}
		return err
	}
	if err := kiks.AddFlash(ctx, kiks.FlashSuccess, "Subscriber saved successfully"); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminSubscriberShow.URL(item.ID), http.StatusSeeOther)
}
func (h AdminSubscribersHandler) Destroy(ctx context.Context) error {
	s, err := h.find(ctx)
	if err != nil {
		return err
	}
	if _, err = h.subscribers.Destroy(ctx, []int32{s.ID}); err != nil {
		return err
	}
	if err = kiks.AddFlash(ctx, kiks.FlashSuccess, "Subscriber deleted successfully"); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminSubscriberIndex.URL(), http.StatusSeeOther)
}
func (h AdminSubscribersHandler) BulkDestroy(ctx context.Context) error {
	var form payloads.AdminSubscriberBulkDestroyPayload
	if err := anduin.DecodeJSON(ctx, &form); err != nil {
		return anduin.BadRequest(err)
	}
	if len(form.IDs) == 0 || len(form.IDs) > 10 {
		if err := kiks.AddFlash(ctx, kiks.FlashError, "Select between 1 and 10 subscribers to delete"); err != nil {
			return err
		}
	} else {
		count, err := h.subscribers.Destroy(ctx, form.IDs)
		if err != nil {
			return err
		}
		if err := kiks.AddFlash(ctx, kiks.FlashSuccess, fmt.Sprintf("%d subscribers deleted successfully", count)); err != nil {
			return err
		}
	}
	return h.renderer.Redirect(ctx, routes.AdminSubscriberIndex.URL(), http.StatusSeeOther)
}
func (h AdminSubscribersHandler) SendConfirmation(ctx context.Context) error {
	item, err := h.find(ctx)
	if err != nil {
		return err
	}
	err = h.confirmation.Send(ctx, item.ID)
	if err != nil && !errors.Is(err, services.ErrSubscriberAlreadyVerified) {
		return err
	}
	if errors.Is(err, services.ErrSubscriberAlreadyVerified) {
		err = kiks.AddFlash(ctx, kiks.FlashError, "This subscriber is already verified")
	} else {
		err = kiks.AddFlash(ctx, kiks.FlashSuccess, "Confirmation email sent successfully")
	}
	if err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.AdminSubscriberShow.URL(item.ID), http.StatusSeeOther)
}
