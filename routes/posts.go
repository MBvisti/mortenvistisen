package routes

import "github.com/mbvlabs/andurel/pkg/routing"

const PostPrefix = "/posts"

var PostIndex = routing.NewSimpleRoute("", "posts.index", PostPrefix, routing.TypeScriptRoute())
var PostShow = routing.NewRouteWithSlug("/:slug", "posts.show", PostPrefix, routing.TypeScriptRoute())
