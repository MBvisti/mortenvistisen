package services

import (
	"context"
	"mime/multipart"
	"testing"

	"github.com/mbvlabs/andurel/pkg/validation"
	"mortenvistisen/domains"
)

func TestProjectImageValidation(t *testing.T) {
	s := ProjectService{}
	_, err := s.Create(context.Background(), domains.Project{Published: true, Title: "title", Slug: "slug"}, nil, nil)
	fields, ok := validation.As(err)
	if !ok || fields.ToMap()["cover"] == "" {
		t.Fatalf("expected cover validation error, got %v", err)
	}
	_, err = s.Update(context.Background(), domains.Project{}, &multipart.FileHeader{}, nil, true, false)
	fields, ok = validation.As(err)
	if !ok || fields.ToMap()["cover"] == "" {
		t.Fatalf("expected conflicting cover error, got %v", err)
	}
}
