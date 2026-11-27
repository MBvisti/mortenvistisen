package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
)

var HomePage = routing.NewSimpleRoute(
	"/",
	"pages.home",
	"",
	routing.TypeScriptRoute(),
)

var AboutPage = routing.NewSimpleRoute("/about", "pages.about", "", routing.TypeScriptRoute())
