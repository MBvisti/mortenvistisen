package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/cache"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type SubscriptionsHandler struct {
	confirmation services.SubscriberConfirmation
	renderer     *inertia.Renderer
	cache        cache.Store
}

func NewSubscriptionsHandler(confirmation services.SubscriberConfirmation, renderer *inertia.Renderer, store cache.Store) SubscriptionsHandler {
	return SubscriptionsHandler{confirmation, renderer, store}
}

func (h SubscriptionsHandler) Register(rt *anduin.Router) {
	rt.Route(routes.SubscriberCreate).Post(h.Subscribe, anduin.RateLimit(h.cache, 5, 10*time.Minute, h.limitedSubscribe))
	rt.Route(routes.SubscriberConfirmationNew).Get(h.New)
	rt.Route(routes.SubscriberConfirmationCreate).Post(h.Confirm, anduin.RateLimit(h.cache, 10, 10*time.Minute, h.limitedConfirm))
}

func (h SubscriptionsHandler) limitedSubscribe(ctx context.Context) error {
	if err := kiks.AddFlash(ctx, kiks.FlashError, "Too many attempts, try again later."); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.NewsletterIndex.URL(), http.StatusSeeOther)
}

func (h SubscriptionsHandler) limitedConfirm(ctx context.Context) error {
	return h.renderer.Page(ctx, "Subscription/ConfirmEmail", inertia.Props{}).ValidationErrors(map[string]string{"code": "Too many attempts, try again later."}).Status(http.StatusTooManyRequests).Render()
}

func (h SubscriptionsHandler) Subscribe(ctx context.Context) error {
	var payload payloads.SubscribePayload
	request := anduin.Request(ctx)
	var err error
	if strings.Contains(request.Header.Get("Content-Type"), "application/json") {
		err = anduin.DecodeJSON(ctx, &payload)
	} else {
		err = request.ParseForm()
		payload.Email = request.FormValue("email")
	}
	if err == nil {
		err = h.confirmation.Subscribe(ctx, payload.Email, routes.NewsletterIndex.URL())
	}
	if err != nil {
		message := "Could not subscribe right now. Please try again."
		if _, ok := validation.As(err); ok {
			message = "Enter a valid email address"
		}
		if e := kiks.AddFlash(ctx, kiks.FlashError, message); e != nil {
			return e
		}
	} else if err := kiks.AddFlash(ctx, kiks.FlashSuccess, "Thanks. If confirmation is needed, check your inbox."); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, routes.NewsletterIndex.URL(), http.StatusSeeOther)
}

func (h SubscriptionsHandler) New(ctx context.Context) error {
	anduin.SetHeader(ctx, "Referrer-Policy", "no-referrer")
	return h.renderer.Page(ctx, "Subscription/ConfirmEmail", inertia.Props{}).Render()
}

func (h SubscriptionsHandler) Confirm(ctx context.Context) error {
	var payload payloads.SubscriberConfirmationPayload
	if err := anduin.DecodeJSON(ctx, &payload); err != nil {
		return anduin.BadRequest(err)
	}
	_, err := h.confirmation.Confirm(ctx, payload.Code)
	if err != nil {
		if page, ok := h.renderer.Page(ctx, "Subscription/ConfirmEmail", inertia.Props{}).Errors(err); ok {
			return page.Render()
		}
		if !errors.Is(err, domains.ErrInvalidSubscriberConfirmation) && !errors.Is(err, domains.ErrExpiredSubscriberConfirmation) && !errors.Is(err, domains.ErrSubscriberConfirmationEmailDiff) {
			return err
		}
		message := "That confirmation code is invalid"
		if errors.Is(err, domains.ErrExpiredSubscriberConfirmation) {
			message = "That confirmation code has expired"
		}
		if err := kiks.AddFlash(ctx, kiks.FlashError, message); err != nil {
			return err
		}
		return h.renderer.Redirect(ctx, routes.SubscriberConfirmationNew.URL(), http.StatusSeeOther)
	}
	if err := kiks.AddFlash(ctx, kiks.FlashSuccess, "Your email address has been confirmed"); err != nil {
		return err
	}
	return h.renderer.Location(ctx, routes.HomePage.URL())
}
