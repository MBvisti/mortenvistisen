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

type ProjectService struct {
	projects   domains.Projects
	transactor storage.Transactor
	media      *Media
}

func NewProjectService(projects domains.Projects, transactor storage.Transactor, media *Media) ProjectService {
	return ProjectService{projects: projects, transactor: transactor, media: media}
}

func (s ProjectService) Create(ctx context.Context, item domains.Project, cover, meta *multipart.FileHeader) (domains.Project, error) {
	return s.save(ctx, item, cover, meta, false, false, false)
}
func (s ProjectService) Update(ctx context.Context, item domains.Project, cover, meta *multipart.FileHeader, removeCover, removeMeta bool) (domains.Project, error) {
	return s.save(ctx, item, cover, meta, removeCover, removeMeta, true)
}
func (s ProjectService) save(ctx context.Context, item domains.Project, cover, meta *multipart.FileHeader, removeCover, removeMeta, update bool) (domains.Project, error) {
	if cover != nil && removeCover {
		return domains.Project{}, validation.Field("cover", "conflict", "Choose a new cover or remove the existing cover, but not both.")
	}
	if meta != nil && removeMeta {
		return domains.Project{}, validation.Field("metaImage", "conflict", "Choose a new social image or remove the existing social image, but not both.")
	}
	if update {
		current, err := s.projects.Find(ctx, item.ID)
		if err != nil {
			return domains.Project{}, err
		}
		if !removeCover {
			item.ImageLink = current.ImageLink
		}
		if !removeMeta {
			item.MetaImageLink = current.MetaImageLink
		}
	}
	placeholder := "https://example.com/upload"
	if cover != nil {
		item.ImageLink = &placeholder
	}
	if meta != nil {
		item.MetaImageLink = &placeholder
	}
	if err := item.Validate(); err != nil {
		return domains.Project{}, projectImageErrors(err)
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
		link, err := s.media.Upload(ctx, "projects", cover)
		if err != nil {
			return domains.Project{}, projectImageErrors(err)
		}
		uploaded = append(uploaded, link)
		item.ImageLink = &link
	}
	if meta != nil {
		link, err := s.media.Upload(ctx, "projects", meta)
		if err != nil {
			if fields, ok := validation.As(err); ok {
				mapped := append(validation.ValidationErrors(nil), fields...)
				for i := range mapped {
					if mapped[i].Field == "cover" {
						mapped[i].Field = "metaImage"
					}
				}
				return domains.Project{}, mapped
			}
			return domains.Project{}, err
		}
		uploaded = append(uploaded, link)
		item.MetaImageLink = &link
	}
	var result domains.Project
	err := storage.AtomicOps(ctx, s.transactor, func(ctx context.Context, tx storage.Tx) error {
		projects := s.projects.InTx(tx)
		if !update {
			var err error
			result, err = projects.Create(ctx, item)
			return err
		}
		current, err := projects.FindForUpdate(ctx, item.ID)
		if err != nil {
			return err
		}
		if removeCover {
			item.ImageLink = nil
		} else if cover == nil {
			item.ImageLink = current.ImageLink
		}
		if removeMeta {
			item.MetaImageLink = nil
		} else if meta == nil {
			item.MetaImageLink = current.MetaImageLink
		}
		result, err = projects.Save(ctx, item)
		if err != nil {
			return err
		}
		for _, pair := range [][2]*string{{current.ImageLink, result.ImageLink}, {current.MetaImageLink, result.MetaImageLink}} {
			if pair[0] != nil && (pair[1] == nil || *pair[0] != *pair[1]) {
				if err := s.media.EnqueueDelete(ctx, tx, "projects", *pair[0]); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		// A failed commit can have succeeded on the server. Never delete an
		// uploaded image if the row references it or its state is unknown.
		if result.ID != 0 && len(uploaded) > 0 {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			current, lookupErr := s.projects.Find(c, result.ID)
			if lookupErr != nil && !errors.Is(lookupErr, domains.ErrNotFound) {
				cleanup = false
			}
			for _, link := range uploaded {
				if (current.ImageLink != nil && *current.ImageLink == link) || (current.MetaImageLink != nil && *current.MetaImageLink == link) {
					cleanup = false
				}
			}
		}
		return domains.Project{}, projectImageErrors(err)
	}
	cleanup = false
	return result, nil
}

func projectImageErrors(err error) error {
	fields, ok := validation.As(err)
	if !ok {
		return err
	}
	mapped := append(validation.ValidationErrors(nil), fields...)
	for i := range mapped {
		switch mapped[i].Field {
		case "imageLink":
			mapped[i].Field = "cover"
		case "metaImageLink":
			mapped[i].Field = "metaImage"
		}
	}
	return mapped
}
