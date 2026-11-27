package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/routing"
	"mortenvistisen/config"
	"mortenvistisen/domains"
)

func TestProjectMultipartCSRF(t *testing.T) {
	for _, strategy := range []string{"header_only", "header_or_legacy_token"} {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			t.Run(strategy+"/"+method, func(t *testing.T) {
				var body bytes.Buffer
				writer := multipart.NewWriter(&body)
				if err := writer.WriteField("payload", `{"title":"Example","slug":"example"}`); err != nil {
					t.Fatal(err)
				}
				if err := writer.WriteField("_csrf", "token"); err != nil {
					t.Fatal(err)
				}
				file, err := writer.CreateFormFile("cover", "cover.png")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.Write([]byte("image")); err != nil {
					t.Fatal(err)
				}
				if err := writer.Close(); err != nil {
					t.Fatal(err)
				}
				req := httptest.NewRequest(method, "/admin/projects", &body)
				req.Header.Set("Content-Type", writer.FormDataContentType())
				if strategy == "header_only" {
					req.Header.Set("X-CSRF-Token", "token")
				}
				req.AddCookie(&http.Cookie{Name: "_csrf", Value: "token"})
				ctx := anduin.ReplaceRequest(context.Background(), req)
				ctx = anduin.ReplaceResponseWriter(ctx, httptest.NewRecorder())
				called := false
				handler := anduin.CSRF(anduin.DefaultCSRF(strategy, false))(func(ctx context.Context) error {
					called = true
					form, cover, _, err := (ProjectsHandler{maxRequestBytes: 1 << 20}).bind(ctx)
					if req.MultipartForm != nil {
						defer req.MultipartForm.RemoveAll()
					}
					if err != nil {
						t.Fatal(err)
					}
					if form.Title != "Example" || cover == nil || cover.Filename != "cover.png" {
						t.Fatalf("form = %+v, cover = %+v", form, cover)
					}
					return nil
				})
				if err := handler(ctx); err != nil {
					t.Fatal(err)
				}
				if !called {
					t.Fatal("handler was not called")
				}
			})
		}
	}
}

func TestProjectDataSourceProps(t *testing.T) {
	data, err := json.Marshal(projectData(domains.Project{ID: 7, Title: "Example"}))
	if err != nil {
		t.Fatal(err)
	}
	var props map[string]any
	if err := json.Unmarshal(data, &props); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ID", "CreatedAt", "UpdatedAt", "Published", "Title", "Slug", "StartedAt", "Status", "Description", "MetaTitle", "MetaDescription", "ImageLink", "MetaImageLink", "Content", "ProjectUrl"} {
		if _, ok := props[key]; !ok {
			t.Errorf("missing source property %q", key)
		}
	}
	if len(props) != 15 || props["ImageLink"] != "" || props["MetaImageLink"] != "" || props["ProjectUrl"] != "" {
		t.Fatalf("unexpected source properties: %s", data)
	}
}

func TestProjectMultipartLimit(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("payload", `{"title":"Example","slug":"example"}`)
	_ = writer.Close()
	req := httptest.NewRequest(http.MethodPost, "/admin/projects", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ctx := anduin.ReplaceRequest(context.Background(), req)
	ctx = anduin.ReplaceResponseWriter(ctx, httptest.NewRecorder())
	_, _, _, err := (ProjectsHandler{maxRequestBytes: 16}).bind(ctx)
	if req.MultipartForm != nil {
		defer req.MultipartForm.RemoveAll()
	}
	if err == nil {
		t.Fatal("expected oversized body to be rejected")
	}
}

func TestProjectRoutesApplyAdminMiddleware(t *testing.T) {
	hosts, err := routing.NewHosts(map[routing.HostName]routing.HostSpec{
		routing.HostPrimary: {Hostname: "example.test", Protocol: "http"},
		config.HostAdmin:    {Hostname: "admin.example.test", Protocol: "http"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rt := anduin.NewRouter(anduin.WithHosts(hosts))
	rt.Host(config.HostAdmin).Isolate()
	calls := 0
	protect := func(next anduin.Handler) anduin.Handler {
		return func(ctx context.Context) error {
			calls++
			return anduin.Forbidden(nil)
		}
	}
	(ProjectsHandler{}).Register(rt, protect)
	for _, route := range []struct{ method, path string }{
		{"GET", "/projects"}, {"GET", "/projects/new"},
		{"GET", "/projects/1"}, {"POST", "/projects"},
		{"GET", "/projects/1/edit"}, {"PUT", "/projects/1"},
		{"DELETE", "/projects/1"},
	} {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(route.method, route.path, nil)
		req.Host = "admin.example.test"
		rt.Handler().ServeHTTP(response, req)
		if response.Code != http.StatusForbidden {
			t.Errorf("%s %s status = %d", route.method, route.path, response.Code)
		}
	}
	if calls != 7 {
		t.Fatalf("admin middleware called %d times, want 7", calls)
	}
}
