package handlers

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"mortenvistisen/domains"
	"mortenvistisen/routes"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type APIArticlesHandler struct {
	articles           services.ArticleService
	username, password string
}

func NewAPIArticlesHandler(articles services.ArticleService, username, password string) APIArticlesHandler {
	return APIArticlesHandler{articles, username, password}
}

func (h APIArticlesHandler) Register(rt *anduin.Router) {
	rt.Route(routes.ApiArticleUpdate).Patch(h.Update)
}

func (h APIArticlesHandler) Update(ctx context.Context) error {
	user, pass, ok := anduin.Request(ctx).BasicAuth()
	actualUser, expectedUser := sha256.Sum256([]byte(user)), sha256.Sum256([]byte(h.username))
	actualPass, expectedPass := sha256.Sum256([]byte(pass)), sha256.Sum256([]byte(h.password))
	if !ok || h.username == "" || h.password == "" || subtle.ConstantTimeCompare(actualUser[:], expectedUser[:])&subtle.ConstantTimeCompare(actualPass[:], expectedPass[:]) != 1 {
		anduin.SetHeader(ctx, "WWW-Authenticate", `Basic realm="mortenvistisen API"`)
		return anduin.JSON(ctx, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}
	slug := strings.TrimSpace(anduin.PathValue(ctx, "slug"))
	if slug == "" {
		return anduin.JSON(ctx, http.StatusBadRequest, map[string]string{"error": "article slug is required"})
	}
	var payload struct {
		Title           *string `json:"title"`
		Excerpt         *string `json:"excerpt"`
		MetaTitle       *string `json:"metaTitle"`
		MetaDescription *string `json:"metaDescription"`
		ImageLink       *string `json:"imageLink"`
	}
	if err := anduin.DecodeJSON(ctx, &payload); err != nil {
		return anduin.JSON(ctx, http.StatusBadRequest, map[string]string{"error": "invalid JSON request body"})
	}
	patch := services.ArticlePatch{Title: payload.Title, Excerpt: payload.Excerpt, MetaTitle: payload.MetaTitle, MetaDescription: payload.MetaDescription, ImageLink: payload.ImageLink}
	if patch.Empty() {
		return anduin.JSON(ctx, http.StatusBadRequest, map[string]string{"error": "at least one field is required"})
	}
	article, err := h.articles.Patch(ctx, slug, patch)
	if err != nil {
		if fields, ok := validation.As(err); ok {
			return anduin.JSON(ctx, http.StatusBadRequest, map[string]any{"error": "validation failed", "fields": fields.ToMap()})
		}
		if errors.Is(err, domains.ErrNotFound) {
			return anduin.JSON(ctx, http.StatusNotFound, map[string]string{"error": "article not found"})
		}
		return anduin.JSON(ctx, http.StatusInternalServerError, map[string]string{"error": "failed to update article"})
	}
	return anduin.JSON(ctx, http.StatusOK, map[string]string{"slug": article.Slug, "title": article.Title, "excerpt": article.Excerpt.String, "metaTitle": article.MetaTitle.String, "metaDescription": article.MetaDescription.String, "imageLink": article.ImageLink.String})
}
