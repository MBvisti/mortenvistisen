package handlers

import (
	"context"
	"crypto/md5"
	"encoding/xml"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"mortenvistisen/assets"
	"mortenvistisen/config"
	"mortenvistisen/domains"
	"mortenvistisen/routes"

	"github.com/mbvlabs/andurel/pkg/anduin"
)

// AssetsHandler serves embedded files, robots.txt and the published sitemap.
type AssetsHandler struct {
	robots  anduin.Handler
	sitemap anduin.Handler
	rss     anduin.Handler
	dist    anduin.Handler
}

func NewAssetsHandler(appCfg config.App, articles domains.Articles, projects domains.Projects, newsletters domains.Newsletters) (AssetsHandler, error) {
	dist, err := fs.Sub(assets.Files, "dist")
	if err != nil {
		return AssetsHandler{}, fmt.Errorf("assets: dist: %w", err)
	}

	distHandler, err := anduin.StaticFS(dist, anduin.Immutable(appCfg.IsProduction()))
	if err != nil {
		return AssetsHandler{}, fmt.Errorf("assets: static files: %w", err)
	}

	return AssetsHandler{
		robots:  anduin.RobotsTxt(appCfg.BaseURL() + routes.Sitemap.URL()),
		sitemap: publicSitemap(appCfg.BaseURL(), articles, projects, newsletters),
		rss:     publicRSS(appCfg.BaseURL(), articles.LatestPublished),
		dist:    distHandler,
	}, nil
}

type sitemapURL struct {
	Loc        string `xml:"loc"`
	ChangeFreq string `xml:"changefreq"`
	LastMod    string `xml:"lastmod,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate,omitempty"`
	Description string  `xml:"description"`
}

type rssGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

func createRSS(base string, articles []domains.Article) ([]byte, error) {
	absolute := func(path string) string { return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/") }
	items := make([]rssItem, 0, len(articles))
	var latestUpdate time.Time
	for _, article := range articles {
		link := absolute(routes.PostShow.URL(article.Slug))
		date := ""
		if article.FirstPublishedAt.Valid && !article.FirstPublishedAt.Time.IsZero() {
			date = article.FirstPublishedAt.Time.UTC().Format(time.RFC1123Z)
		}
		items = append(items, rssItem{
			Title: article.Title, Link: link, GUID: rssGUID{IsPermaLink: true, Value: link},
			PubDate: date, Description: article.Excerpt.String,
		})
		updated := article.UpdatedAt
		if updated.IsZero() && article.FirstPublishedAt.Valid {
			updated = article.FirstPublishedAt.Time
		}
		if updated.After(latestUpdate) {
			latestUpdate = updated
		}
	}
	lastBuildDate, pubDate := "", ""
	if !latestUpdate.IsZero() {
		lastBuildDate = latestUpdate.UTC().Format(time.RFC1123Z)
	}
	if len(items) > 0 {
		pubDate = items[0].PubDate
	}
	feed := struct {
		XMLName xml.Name `xml:"rss"`
		Version string   `xml:"version,attr"`
		Channel struct {
			Title         string    `xml:"title"`
			Link          string    `xml:"link"`
			Description   string    `xml:"description"`
			Language      string    `xml:"language"`
			LastBuildDate string    `xml:"lastBuildDate,omitempty"`
			PubDate       string    `xml:"pubDate,omitempty"`
			Generator     string    `xml:"generator"`
			Items         []rssItem `xml:"item"`
		} `xml:"channel"`
	}{Version: "2.0"}
	feed.Channel.Title = "Morten Vistisen"
	feed.Channel.Link = absolute(routes.HomePage.URL())
	feed.Channel.Description = "Notes on building with Go, distributed systems, and product-minded engineering."
	feed.Channel.Language = "en-US"
	feed.Channel.LastBuildDate = lastBuildDate
	feed.Channel.PubDate = pubDate
	feed.Channel.Generator = "Andurel"
	feed.Channel.Items = items
	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func publicRSS(base string, load func(context.Context, int) ([]domains.Article, error)) anduin.Handler {
	return func(ctx context.Context) error {
		articles, err := load(ctx, 0)
		if err != nil {
			return fmt.Errorf("load RSS articles: %w", err)
		}
		body, err := createRSS(base, articles)
		if err != nil {
			return err
		}
		// MD5 is a cache validator, not a security primitive.
		hash := md5.Sum(body)
		etag := fmt.Sprintf(`"%x-%x"`, hash, len(body))
		anduin.SetHeader(ctx, "Cache-Control", "public, max-age=900")
		anduin.SetHeader(ctx, "ETag", etag)
		anduin.SetHeader(ctx, "Vary", "Accept-Encoding")
		if anduin.Header(ctx, "If-None-Match") == etag {
			return anduin.NoContent(ctx, http.StatusNotModified)
		}
		return anduin.Blob(ctx, http.StatusOK, "application/rss+xml; charset=utf-8", body)
	}
}

func publicSitemap(base string, articles domains.Articles, projects domains.Projects, newsletters domains.Newsletters) anduin.Handler {
	return func(ctx context.Context) error {
		articleItems, err := articles.LatestPublished(ctx, 0)
		if err != nil {
			return err
		}
		projectItems, err := projects.LatestPublished(ctx, 0)
		if err != nil {
			return err
		}
		newsletterItems, err := newsletters.LatestPublished(ctx, 0)
		if err != nil {
			return err
		}
		url := func(path string) string { return strings.TrimRight(base, "/") + path }
		entries := []sitemapURL{
			{Loc: url(routes.HomePage.URL()), ChangeFreq: "monthly", Priority: "1"},
			{Loc: url(routes.AboutPage.URL()), ChangeFreq: "monthly", Priority: "0.8"},
			{Loc: url(routes.PostIndex.URL()), ChangeFreq: "weekly", Priority: "0.9"},
			{Loc: url(routes.NewsletterIndex.URL()), ChangeFreq: "weekly", Priority: "0.9"},
			{Loc: url(routes.ProjectIndex.URL()), ChangeFreq: "weekly", Priority: "0.9"},
		}
		for _, index := range []struct {
			path  string
			count int
		}{
			{routes.PostIndex.URL(), len(articleItems)},
			{routes.NewsletterIndex.URL(), len(newsletterItems)},
			{routes.ProjectIndex.URL(), len(projectItems)},
		} {
			for page := 2; (page-1)*publicPageSize < index.count; page++ {
				entries = append(entries, sitemapURL{Loc: url(fmt.Sprintf("%s?page=%d", index.path, page)), ChangeFreq: "weekly", Priority: "0.9"})
			}
		}
		add := func(path string, updated time.Time) {
			lastmod := ""
			if !updated.IsZero() {
				lastmod = updated.Format(time.RFC3339)
			}
			entries = append(entries, sitemapURL{Loc: url(path), ChangeFreq: "monthly", LastMod: lastmod, Priority: "0.7"})
		}
		for _, a := range articleItems {
			add(routes.PostShow.URL(a.Slug), a.UpdatedAt)
		}
		for _, n := range newsletterItems {
			add(routes.NewsletterShow.URL(n.Slug.String), n.UpdatedAt)
		}
		for _, p := range projectItems {
			add(routes.ProjectShow.URL(p.Slug), p.UpdatedAt)
		}
		body, err := xml.MarshalIndent(struct {
			XMLName xml.Name     `xml:"urlset"`
			XMLNS   string       `xml:"xmlns,attr"`
			URLs    []sitemapURL `xml:"url"`
		}{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: entries}, "", "  ")
		if err != nil {
			return err
		}
		return anduin.Blob(ctx, http.StatusOK, "application/xml", append([]byte(xml.Header), body...))
	}
}

func (a AssetsHandler) Register(rt *anduin.Router) {
	rt.Route(routes.Robots).Get(a.robots)
	rt.Route(routes.Sitemap).Get(a.sitemap)
	rt.Route(routes.RSS).Get(a.rss)
	rt.Route(routes.IndexNow).Get(func(ctx context.Context) error {
		return anduin.Text(ctx, http.StatusOK, routes.IndexNowKey)
	})
	// Vite build files are public: a secondary-host page loads them without the
	// visitor's session, so this CORS response is wildcard and uncredentialed.
	rt.Route(routes.ViteBuild).Get(a.dist, anduin.CORS(anduin.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodHead},
		AllowCredentials: false,
	}))
}
