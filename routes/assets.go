package routes

import (
	"github.com/mbvlabs/andurel/pkg/routing"
)

const AssetsPrefix = "/assets"

// IndexNowKey is public: crawlers verify it against the root text endpoint.
const IndexNowKey = "4zd8j69sf3ju2hnfxmebr3czub8uu63m"

var IndexNow = routing.NewSimpleRoute(
	"/"+IndexNowKey+".txt",
	"assets.indexnow",
	"",
)

var Robots = routing.NewSimpleRoute(
	"/robots.txt",
	"assets.robots",
	"",
)

var Sitemap = routing.NewSimpleRoute(
	"/sitemap.xml",
	"assets.sitemap",
	"",
)

var RSS = routing.NewSimpleRoute(
	"/rss.xml",
	"assets.rss",
	"",
	routing.TypeScriptRoute(),
)

// ViteBuild serves the Vite build output. Vite fingerprints file names, so
// the path needs no cache-busting segment.
var ViteBuild = routing.NewSimpleRoute(
	"/dist/*",
	"vite.build",
	AssetsPrefix,
)
