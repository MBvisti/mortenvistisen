package services

import (
	"context"
	"errors"
	"mime/multipart"
	"time"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
	"mortenvistisen/domains"
)

type NewsletterService struct {
	newsletters domains.Newsletters
	transactor  storage.Transactor
	media       *Media
}

func NewNewsletterService(newsletters domains.Newsletters, transactor storage.Transactor, media *Media) NewsletterService {
	return NewsletterService{newsletters, transactor, media}
}

func (s NewsletterService) Create(ctx context.Context, item domains.Newsletter, cover, meta *multipart.FileHeader) (domains.Newsletter, error) {
	return s.save(ctx, item, cover, meta, false, false, false)
}
func (s NewsletterService) Update(ctx context.Context, item domains.Newsletter, cover, meta *multipart.FileHeader, removeCover, removeMeta bool) (domains.Newsletter, error) {
	return s.save(ctx, item, cover, meta, removeCover, removeMeta, true)
}
func (s NewsletterService) save(ctx context.Context, item domains.Newsletter, cover, meta *multipart.FileHeader, removeCover, removeMeta, update bool) (domains.Newsletter, error) {
	if cover != nil && removeCover {
		return domains.Newsletter{}, validation.Field("cover", "conflict", "Choose a new cover or remove the existing cover, but not both.")
	}
	if meta != nil && removeMeta {
		return domains.Newsletter{}, validation.Field("metaImage", "conflict", "Choose a new social image or remove the existing social image, but not both.")
	}
	if update {
		current, err := s.newsletters.Find(ctx, item.ID)
		if err != nil {
			return domains.Newsletter{}, err
		}
		item.ReleasedAt = current.ReleasedAt
		if !removeCover {
			item.ImageLink = current.ImageLink
		}
		if !removeMeta {
			item.MetaImageLink = current.MetaImageLink
		}
	}
	if item.IsPublished.Bool && !item.ReleasedAt.Valid {
		item.ReleasedAt = domains.NullTime{Time: time.Now(), Valid: true}
	}
	if cover != nil {
		item.ImageLink = domains.NullString{String: "https://example.com/upload", Valid: true}
	}
	if meta != nil {
		item.MetaImageLink = domains.NullString{String: "https://example.com/upload", Valid: true}
	}
	if err := item.Validate(); err != nil {
		return domains.Newsletter{}, projectImageErrors(err)
	}
	var uploaded []string
	cleanup := true
	defer func() {
		if cleanup {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			for _, link := range uploaded {
				_ = s.media.Delete(c, link)
			}
		}
	}()
	if cover != nil {
		link, err := s.media.Upload(ctx, "newsletters", cover)
		if err != nil {
			return domains.Newsletter{}, err
		}
		uploaded = append(uploaded, link)
		item.ImageLink = domains.NullString{String: link, Valid: true}
	}
	if meta != nil {
		link, err := s.media.Upload(ctx, "newsletters", meta)
		if err != nil {
			if fields, ok := validation.As(err); ok {
				mapped := append(validation.ValidationErrors(nil), fields...)
				for i := range mapped {
					if mapped[i].Field == "cover" {
						mapped[i].Field = "metaImage"
					}
				}
				return domains.Newsletter{}, mapped
			}
			return domains.Newsletter{}, err
		}
		uploaded = append(uploaded, link)
		item.MetaImageLink = domains.NullString{String: link, Valid: true}
	}
	var result domains.Newsletter
	err := storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		newsletters := s.newsletters.InTx(tx)
		if !update {
			var err error
			result, err = newsletters.Save(ctx, item)
			return err
		}
		current, err := newsletters.FindForUpdate(ctx, item.ID)
		if err != nil {
			return err
		}
		item.ReleasedAt = current.ReleasedAt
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
		result, err = newsletters.Save(ctx, item)
		if err != nil {
			return err
		}
		for _, pair := range [][2]domains.NullString{{current.ImageLink, result.ImageLink}, {current.MetaImageLink, result.MetaImageLink}} {
			if pair[0].Valid && (!pair[1].Valid || pair[0].String != pair[1].String) {
				if err := s.media.EnqueueDelete(ctx, tx, "newsletters", pair[0].String); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		if result.ID != 0 && len(uploaded) > 0 {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			current, lookupErr := s.newsletters.Find(c, result.ID)
			if lookupErr != nil && !errors.Is(lookupErr, domains.ErrNotFound) {
				cleanup = false
			}
			for _, link := range uploaded {
				if (current.ImageLink.Valid && current.ImageLink.String == link) || (current.MetaImageLink.Valid && current.MetaImageLink.String == link) {
					cleanup = false
				}
			}
		}
		return domains.Newsletter{}, projectImageErrors(err)
	}
	cleanup = false
	return result, nil
}
