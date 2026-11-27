package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"mortenvistisen/domains"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/inertia"
)

func TestDashboardPropsWireShape(t *testing.T) {
	props := dashboardProps(services.DashboardData{
		Stats:       services.DashboardStats{Subscribers: 1, Articles: 2, Newsletters: 3},
		Subscribers: []domains.Subscriber{{ID: 4, Email: domains.NullString{String: "reader@example.com", Valid: true}, IsVerified: domains.NullBool{Bool: true, Valid: true}}},
		Articles:    []domains.Article{{ID: 5, Title: "Article", Published: true}},
		Newsletters: []domains.Newsletter{{ID: 6, Title: "Newsletter", IsPublished: domains.NullBool{Bool: true, Valid: true}}},
	})
	raw, err := json.Marshal(inertia.FromStruct(props))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"stats":{"Subscribers":1,"Articles":2,"Newsletters":3}`, `"Email":"reader@example.com"`, `"IsVerified":true`, `"Published":true`, `"IsPublished":true`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("missing %s in %s", want, raw)
		}
	}
	empty, err := json.Marshal(inertia.FromStruct(dashboardProps(services.DashboardData{})))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"subscribers":[]`, `"articles":[]`, `"newsletters":[]`} {
		if !strings.Contains(string(empty), want) {
			t.Errorf("missing %s in %s", want, empty)
		}
	}
}
