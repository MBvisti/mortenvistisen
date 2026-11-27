package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const AdminTagPrefix = "/tags"

var AdminTagIndex = routing.NewSimpleRoute("", "admin.tags.index", AdminTagPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminTagCreate = routing.NewSimpleRoute("", "admin.tags.create", AdminTagPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminTagUpdate = routing.NewRouteWithSerialID("/:id", "admin.tags.update", AdminTagPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminTagDestroy = routing.NewRouteWithSerialID("/:id", "admin.tags.destroy", AdminTagPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
