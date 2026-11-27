package routes

import "github.com/mbvlabs/andurel/pkg/routing"

const NewsletterPrefix = "/newsletters"

var NewsletterIndex = routing.NewSimpleRoute("", "newsletters.index", NewsletterPrefix, routing.TypeScriptRoute())
var NewsletterShow = routing.NewRouteWithSlug("/:slug", "newsletters.show", NewsletterPrefix, routing.TypeScriptRoute())

const SubscriberPrefix = "/subscriptions"

var SubscriberCreate = routing.NewSimpleRoute("", "subscriptions.create", SubscriberPrefix, routing.TypeScriptRoute())
var SubscriberConfirmationNew = routing.NewSimpleRoute("/confirmation", "subscriptions.new_confirmation", SubscriberPrefix, routing.TypeScriptRoute())
var SubscriberConfirmationCreate = routing.NewSimpleRoute("/confirmation", "subscriptions.confirmation", SubscriberPrefix, routing.TypeScriptRoute())
