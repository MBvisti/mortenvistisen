package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const ProjectPrefix = "/projects"

var ProjectIndex = routing.NewSimpleRoute("", "projects.index", ProjectPrefix, routing.TypeScriptRoute())
var ProjectShow = routing.NewRouteWithSlug("/:slug", "projects.show", ProjectPrefix, routing.TypeScriptRoute())

const AdminProjectPrefix = "/projects"

var AdminProjectIndex = routing.NewSimpleRoute("", "admin.projects.index", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectShow = routing.NewRouteWithSerialID("/:id", "admin.projects.show", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectNew = routing.NewSimpleRoute("/new", "admin.projects.new", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectCreate = routing.NewSimpleRoute("", "admin.projects.create", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectEdit = routing.NewRouteWithSerialID("/:id/edit", "admin.projects.edit", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectUpdate = routing.NewRouteWithSerialID("/:id", "admin.projects.update", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminProjectDestroy = routing.NewRouteWithSerialID("/:id", "admin.projects.destroy", AdminProjectPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
