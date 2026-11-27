package handlers

import (
	"context"

	"mortenvistisen/payloads"
	"mortenvistisen/routes"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
)

type AdminDashboardHandler struct {
	dashboard services.Dashboard
	renderer  *inertia.Renderer
}

func NewAdminDashboardHandler(dashboard services.Dashboard, renderer *inertia.Renderer) AdminDashboardHandler {
	return AdminDashboardHandler{dashboard, renderer}
}

func (h AdminDashboardHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminDashboardIndex).Get(h.Index, middleware...)
}

func (h AdminDashboardHandler) Index(ctx context.Context) error {
	data, err := h.dashboard.Read(ctx)
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Dashboard/Index", inertia.FromStruct(dashboardProps(data))).Render()
}

func dashboardProps(data services.DashboardData) payloads.AdminDashboardPageProps {
	props := payloads.AdminDashboardPageProps{
		Stats:       payloads.AdminDashboardStats{Subscribers: data.Stats.Subscribers, Articles: data.Stats.Articles, Newsletters: data.Stats.Newsletters},
		Subscribers: make([]payloads.AdminDashboardSubscriber, 0, len(data.Subscribers)),
		Articles:    make([]payloads.AdminDashboardArticle, 0, len(data.Articles)),
		Newsletters: make([]payloads.AdminDashboardNewsletter, 0, len(data.Newsletters)),
	}
	for _, item := range data.Subscribers {
		props.Subscribers = append(props.Subscribers, payloads.AdminDashboardSubscriber{ID: item.ID, UpdatedAt: item.UpdatedAt, Email: item.Email.String, IsVerified: item.IsVerified.Bool})
	}
	for _, item := range data.Articles {
		props.Articles = append(props.Articles, payloads.AdminDashboardArticle{ID: item.ID, UpdatedAt: item.UpdatedAt, Published: item.Published, Title: item.Title})
	}
	for _, item := range data.Newsletters {
		props.Newsletters = append(props.Newsletters, payloads.AdminDashboardNewsletter{ID: item.ID, UpdatedAt: item.UpdatedAt, Title: item.Title, IsPublished: item.IsPublished.Bool})
	}
	return props
}
