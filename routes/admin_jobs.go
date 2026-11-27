package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const AdminJobPrefix = "/jobs"

var AdminJobIndex = routing.NewSimpleRoute("", "admin.jobs.index", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminJobShow = routing.NewRouteWithBigSerialID("/:id", "admin.jobs.show", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminJobRun = routing.NewRouteWithBigSerialID("/:id/run", "admin.jobs.run", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminJobRetry = routing.NewRouteWithBigSerialID("/:id/retry", "admin.jobs.retry", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminJobCancel = routing.NewRouteWithBigSerialID("/:id/cancel", "admin.jobs.cancel", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminJobDestroy = routing.NewRouteWithBigSerialID("/:id", "admin.jobs.destroy", AdminJobPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
