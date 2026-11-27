package services

import (
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"time"

	"mortenvistisen/domains"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
)

type ArticleMedia interface {
	Upload(context.Context, string, *multipart.FileHeader) (string, error)
	Delete(context.Context, string) error
	EnqueueDelete(context.Context, storage.Tx, string, string) error
}

// ArticlePublication enqueues first-publication notifications in the article transaction.
type ArticlePublication interface {
	EnqueueArticlePublication(context.Context, storage.Tx, domains.Article) error
}

type ArticleService struct {
	articles    domains.Articles
	tags        domains.Tags
	transactor  storage.Transactor
	media       ArticleMedia
	publication ArticlePublication
}

func NewArticleService(articles domains.Articles, tags domains.Tags, transactor storage.Transactor, media ArticleMedia, publication ArticlePublication) ArticleService {
	return ArticleService{articles, tags, transactor, media, publication}
}

type ArticleTagSelection struct {
	TagIDs       []int32
	NewTagTitles []string
}

func (s ArticleService) Create(ctx context.Context, item domains.Article, tags ArticleTagSelection, cover, meta *multipart.FileHeader) (domains.Article, error) {
	return s.save(ctx, item, tags, cover, meta, false, false, false)
}
func (s ArticleService) Update(ctx context.Context, item domains.Article, tags ArticleTagSelection, cover, meta *multipart.FileHeader, removeCover, removeMeta bool) (domains.Article, error) {
	return s.save(ctx, item, tags, cover, meta, removeCover, removeMeta, true)
}
func (s ArticleService) save(ctx context.Context, item domains.Article, selection ArticleTagSelection, cover, meta *multipart.FileHeader, removeCover, removeMeta, update bool) (domains.Article, error) {
	if cover != nil && removeCover {
		return domains.Article{}, validation.Field("cover", "conflict", "Choose a new cover or remove the existing cover, but not both.")
	}
	if meta != nil && removeMeta {
		return domains.Article{}, validation.Field("metaImage", "conflict", "Choose a new social image or remove the existing social image, but not both.")
	}
	var uploaded []string
	cleanup := true
	defer func() {
		if cleanup && s.media != nil {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			for _, link := range uploaded {
				_ = s.media.Delete(c, link)
			}
		}
	}()
	if (cover != nil || meta != nil) && s.media == nil {
		return domains.Article{}, errors.New("article media is not configured")
	}
	if cover != nil {
		link, err := s.media.Upload(ctx, "articles", cover)
		if err != nil {
			return domains.Article{}, err
		}
		uploaded = append(uploaded, link)
		item.ImageLink = domains.NullString{String: link, Valid: true}
	}
	if meta != nil {
		link, err := s.media.Upload(ctx, "articles", meta)
		if err != nil {
			if fields, ok := validation.As(err); ok {
				mapped := append(validation.ValidationErrors(nil), fields...)
				for i := range mapped {
					if mapped[i].Field == "cover" {
						mapped[i].Field = "metaImage"
					}
				}
				return domains.Article{}, mapped
			}
			return domains.Article{}, err
		}
		uploaded = append(uploaded, link)
		item.MetaImageLink = domains.NullString{String: link, Valid: true}
	}
	var result domains.Article
	err := storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		articles, tags := s.articles.InTx(tx), s.tags.InTx(tx)
		var current domains.Article
		if update {
			var err error
			current, err = articles.FindForUpdate(ctx, item.ID)
			if err != nil {
				return err
			}
			item.FirstPublishedAt = current.FirstPublishedAt
			if removeCover {
				item.ImageLink = domains.NullString{}
			} else if cover == nil {
				item.ImageLink = current.ImageLink
			}
			if removeMeta {
				item.MetaImageLink = domains.NullString{}
			} else if meta == nil {
				item.MetaImageLink = current.MetaImageLink
			}
		}
		first := item.Published && !item.FirstPublishedAt.Valid
		if first {
			item.FirstPublishedAt = domains.NullTime{Time: time.Now(), Valid: true}
		}
		var err error
		if update {
			result, err = articles.Save(ctx, item)
		} else {
			result, err = articles.Create(ctx, item)
		}
		if err != nil {
			return err
		}
		ids, err := resolveArticleTags(ctx, tags, selection)
		if err != nil {
			return err
		}
		if err := tags.ReplaceForArticle(ctx, result.ID, ids); err != nil {
			return err
		}
		if update {
			for _, pair := range [][2]domains.NullString{{current.ImageLink, result.ImageLink}, {current.MetaImageLink, result.MetaImageLink}} {
				if pair[0].Valid && pair[0] != pair[1] && s.media != nil {
					if err := s.media.EnqueueDelete(ctx, tx, "articles", pair[0].String); err != nil {
						return err
					}
				}
			}
		}
		if first {
			if s.publication == nil {
				return errors.New("article publication is not configured")
			}
			return s.publication.EnqueueArticlePublication(ctx, tx, result)
		}
		return nil
	})
	if err != nil {
		if result.ID != 0 && len(uploaded) > 0 {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			current, lookupErr := s.articles.Find(c, result.ID)
			if lookupErr != nil && !errors.Is(lookupErr, domains.ErrNotFound) {
				cleanup = false
			}
			for _, link := range uploaded {
				if (current.ImageLink.Valid && current.ImageLink.String == link) || (current.MetaImageLink.Valid && current.MetaImageLink.String == link) {
					cleanup = false
				}
			}
		}
		if fields, ok := validation.As(err); ok {
			mapped := append(validation.ValidationErrors(nil), fields...)
			for i := range mapped {
				switch mapped[i].Field {
				case "imageLink":
					mapped[i].Field = "cover"
				case "metaImageLink":
					mapped[i].Field = "metaImage"
				}
			}
			return domains.Article{}, mapped
		}
		return domains.Article{}, err
	}
	cleanup = false
	return result, nil
}

func resolveArticleTags(ctx context.Context, tags domains.Tags, selection ArticleTagSelection) ([]int32, error) {
	ids := make([]int32, 0, len(selection.TagIDs))
	seen := map[int32]bool{}
	for _, id := range selection.TagIDs {
		if id > 0 && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	found, err := tags.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, validation.Field("tagIds", "invalid", "One or more selected tags no longer exist.")
	}
	titles := map[string]bool{}
	for _, raw := range selection.NewTagTitles {
		title := strings.TrimSpace(raw)
		key := strings.ToLower(title)
		if titles[key] {
			continue
		}
		titles[key] = true
		tag, err := tags.FindByTitle(ctx, title)
		if errors.Is(err, domains.ErrNotFound) {
			tag, err = tags.Create(ctx, title)
		}
		if err != nil {
			if fields, ok := validation.As(err); ok {
				for i := range fields {
					fields[i].Field = "newTags"
				}
				return nil, fields
			}
			return nil, err
		}
		if !seen[tag.ID] {
			ids = append(ids, tag.ID)
			seen[tag.ID] = true
		}
	}
	return ids, nil
}

type ArticlePatch struct{ Title, Excerpt, MetaTitle, MetaDescription, ImageLink *string }

func (p ArticlePatch) Empty() bool {
	return p.Title == nil && p.Excerpt == nil && p.MetaTitle == nil && p.MetaDescription == nil && p.ImageLink == nil
}
func (s ArticleService) Patch(ctx context.Context, slug string, patch ArticlePatch) (domains.Article, error) {
	var result domains.Article
	err := storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		articles := s.articles.InTx(tx)
		item, err := articles.FindForUpdateBySlug(ctx, slug)
		if err != nil {
			return err
		}
		if patch.Title != nil {
			item.Title = *patch.Title
		}
		if patch.Excerpt != nil {
			item.Excerpt = domains.NullString{String: *patch.Excerpt, Valid: true}
		}
		if patch.MetaTitle != nil {
			item.MetaTitle = domains.NullString{String: *patch.MetaTitle, Valid: true}
		}
		if patch.MetaDescription != nil {
			item.MetaDescription = domains.NullString{String: *patch.MetaDescription, Valid: true}
		}
		if patch.ImageLink != nil {
			item.ImageLink = domains.NullString{String: *patch.ImageLink, Valid: true}
		}
		result, err = articles.Save(ctx, item)
		return err
	})
	return result, err
}
