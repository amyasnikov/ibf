package webui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	assets := fstest.MapFS{
		"index.html":           &fstest.MapFile{Data: []byte("<main>IaCinator</main>")},
		"assets/app-abc123.js": &fstest.MapFile{Data: []byte("console.log('app')")},
		"site.webmanifest":     &fstest.MapFile{Data: []byte(`{"name":"IaCinator"}`)},
	}

	tests := []struct {
		name         string
		method       string
		path         string
		status       int
		body         string
		cacheControl string
		contentType  string
	}{
		{
			name:         "root",
			method:       http.MethodGet,
			path:         "/",
			status:       http.StatusOK,
			body:         "<main>IaCinator</main>",
			cacheControl: "no-cache",
			contentType:  "text/html",
		},
		{
			name:         "deep link",
			method:       http.MethodGet,
			path:         "/tenants/12/blocks",
			status:       http.StatusOK,
			body:         "<main>IaCinator</main>",
			cacheControl: "no-cache",
			contentType:  "text/html",
		},
		{
			name:         "hashed asset",
			method:       http.MethodGet,
			path:         "/assets/app-abc123.js",
			status:       http.StatusOK,
			body:         "console.log('app')",
			cacheControl: "public, max-age=31536000, immutable",
			contentType:  "text/javascript",
		},
		{
			name:         "non-hashed file",
			method:       http.MethodGet,
			path:         "/site.webmanifest",
			status:       http.StatusOK,
			body:         `{"name":"IaCinator"}`,
			cacheControl: "no-cache",
		},
		{
			name:         "head",
			method:       http.MethodHead,
			path:         "/assets/app-abc123.js",
			status:       http.StatusOK,
			cacheControl: "public, max-age=31536000, immutable",
			contentType:  "text/javascript",
		},
		{name: "missing asset", method: http.MethodGet, path: "/assets/missing.js", status: http.StatusNotFound},
		{name: "asset directory", method: http.MethodGet, path: "/assets/", status: http.StatusNotFound},
		{name: "unknown api", method: http.MethodGet, path: "/api/v1/missing", status: http.StatusNotFound},
		{name: "normalized api", method: http.MethodGet, path: "/app/../api/v1/missing", status: http.StatusNotFound},
		{name: "unknown swagger", method: http.MethodGet, path: "/swagger/missing", status: http.StatusNotFound},
		{name: "unknown health", method: http.MethodGet, path: "/health/missing", status: http.StatusNotFound},
		{name: "post deep link", method: http.MethodPost, path: "/tenants/12/blocks", status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.NoRoute(handler(fs.FS(assets)))
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, http.NoBody)
			r.ServeHTTP(recorder, req)

			if recorder.Code != tt.status {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
			}
			if tt.body != "" && recorder.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", recorder.Body.String(), tt.body)
			}
			if got := recorder.Header().Get("Cache-Control"); got != tt.cacheControl {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cacheControl)
			}
			if tt.contentType != "" && !strings.HasPrefix(recorder.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("Content-Type = %q, want prefix %q", recorder.Header().Get("Content-Type"), tt.contentType)
			}
		})
	}
}
