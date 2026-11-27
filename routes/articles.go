package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const AdminArticlePrefix = "/articles"
const ApiArticlePrefix = "/api/articles"

var AdminArticleIndex = routing.NewSimpleRoute("", "admin.articles.index", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleShow = routing.NewRouteWithSerialID("/:id", "admin.articles.show", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleNew = routing.NewSimpleRoute("/new", "admin.articles.new", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleCreate = routing.NewSimpleRoute("", "admin.articles.create", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleEdit = routing.NewRouteWithSerialID("/:id/edit", "admin.articles.edit", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleUpdate = routing.NewRouteWithSerialID("/:id", "admin.articles.update", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminArticleDestroy = routing.NewRouteWithSerialID("/:id", "admin.articles.destroy", AdminArticlePrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var ApiArticleUpdate = routing.NewRouteWithSlug("/:slug", "api.articles.update", ApiArticlePrefix, routing.TypeScriptRoute())
