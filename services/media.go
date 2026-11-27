package services

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
	"unicode"

	"mortenvistisen/clients/objectstorage"
	"mortenvistisen/queue/jobs"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/validation"
	"github.com/riverqueue/river"
)

type Media struct {
	store objectstorage.CoverStore
	queue storage.InsertQueue
	limit int64
}

func NewMedia(store objectstorage.CoverStore, queue storage.InsertQueue, limit int64) *Media {
	return &Media{store: store, queue: queue, limit: limit}
}

func (m *Media) Upload(ctx context.Context, _ string, file *multipart.FileHeader) (string, error) {
	field := func(code, message string) error { return validation.Field("cover", code, message) }
	if m.store == nil {
		return "", field("unavailable", "Image uploads are not configured.")
	}
	name := file.Filename
	if name == "" || strings.TrimSpace(name) != name || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.IndexFunc(name, unicode.IsControl) >= 0 || len(name) > 255 {
		return "", field("filename", "Choose an image with a valid filename.")
	}
	if file.Size <= 0 || file.Size > m.limit {
		return "", field("size", fmt.Sprintf("Choose a non-empty image no larger than %d bytes.", m.limit))
	}
	expected := map[string]string{
		".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png",
		".webp": "image/webp", ".avif": "image/avif", ".gif": "image/gif",
	}[strings.ToLower(path.Ext(name))]
	if expected == "" {
		return "", field("type", "Use a JPEG, PNG, WebP, AVIF, or GIF image.")
	}
	body, err := file.Open()
	if err != nil {
		return "", err
	}
	defer body.Close()
	header := make([]byte, 512)
	n, err := io.ReadFull(body, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	if imageType(header[:n]) != expected {
		return "", field("type", "The file contents do not match its image extension.")
	}
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	object, err := m.store.UploadCover(ctx, objectstorage.CoverUpload{
		Filename: name, ContentType: expected, Size: file.Size, Body: body,
	})
	if errors.Is(err, objectstorage.ErrObjectExists) {
		return "", field("conflict", "An image with this filename already exists. Rename the file and try again.")
	}
	return object.URL, err
}

func imageType(header []byte) string {
	if len(header) >= 12 && string(header[4:8]) == "ftyp" {
		size := min(int(binary.BigEndian.Uint32(header[:4])), len(header))
		for offset := 8; offset+4 <= size; offset += 4 {
			if brand := string(header[offset : offset+4]); brand == "avif" || brand == "avis" {
				return "image/avif"
			}
		}
	}
	return http.DetectContentType(header)
}

func (m *Media) Delete(ctx context.Context, link string) error {
	if m.store != nil {
		if key, ok := m.store.CoverKey(link); ok {
			return m.store.Delete(ctx, key)
		}
	}
	return nil
}

func (m *Media) EnqueueDelete(ctx context.Context, tx storage.Tx, resource, link string) error {
	if m.store == nil {
		return nil
	}
	key, ok := m.store.CoverKey(link)
	if !ok {
		return nil
	}
	var args river.JobArgs
	switch resource {
	case "article", "articles":
		args = jobs.DeleteArticleCoverArgs{Key: key}
	case "newsletter", "newsletters":
		args = jobs.DeleteNewsletterCoverArgs{Key: key}
	case "project", "projects":
		args = jobs.DeleteProjectCoverArgs{Key: key}
	default:
		return fmt.Errorf("unrecognized image resource %q", resource)
	}
	_, err := m.queue.InTx(tx).Insert(ctx, args, nil)
	return err
}
