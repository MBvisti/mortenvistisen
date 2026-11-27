package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const AdminDashboardPrefix = ""

var AdminDashboardIndex = routing.NewSimpleRoute("/", "admin.dashboards.index", AdminDashboardPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
