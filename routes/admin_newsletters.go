package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
)

const AdminNewsletterPrefix = "/newsletters"

var AdminNewsletterIndex = routing.NewSimpleRoute("", "admin.newsletters.index", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterNew = routing.NewSimpleRoute("/new", "admin.newsletters.new", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterCreate = routing.NewSimpleRoute("", "admin.newsletters.create", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterShow = routing.NewRouteWithSerialID("/:id", "admin.newsletters.show", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterEdit = routing.NewRouteWithSerialID("/:id/edit", "admin.newsletters.edit", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterUpdate = routing.NewRouteWithSerialID("/:id", "admin.newsletters.update", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminNewsletterDestroy = routing.NewRouteWithSerialID("/:id", "admin.newsletters.destroy", AdminNewsletterPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())

const AdminSubscriberPrefix = "/subscribers"

var AdminSubscriberIndex = routing.NewSimpleRoute("", "admin.subscribers.index", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberNew = routing.NewSimpleRoute("/new", "admin.subscribers.new", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberCreate = routing.NewSimpleRoute("", "admin.subscribers.create", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberBulkDestroy = routing.NewSimpleRoute("/bulk-delete", "admin.subscribers.bulk-destroy", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberConfirmationCreate = routing.NewRouteWithSerialID("/:id/confirmation", "admin.subscribers.confirmation", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberShow = routing.NewRouteWithSerialID("/:id", "admin.subscribers.show", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberEdit = routing.NewRouteWithSerialID("/:id/edit", "admin.subscribers.edit", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberUpdate = routing.NewRouteWithSerialID("/:id", "admin.subscribers.update", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
var AdminSubscriberDestroy = routing.NewRouteWithSerialID("/:id", "admin.subscribers.destroy", AdminSubscriberPrefix, routing.Host(config.HostAdmin), routing.TypeScriptRoute())
