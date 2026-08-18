package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

const frontendDist = "assets/dist"

//go:embed all:assets
var embeddedFrontend embed.FS

func Register(r *gin.Engine) {
	assets, err := fs.Sub(embeddedFrontend, frontendDist)
	if err != nil {
		return
	}
	if _, err := fs.Stat(assets, "index.html"); err != nil {
		return
	}
	r.NoRoute(handler(assets))
}

func handler(assets fs.FS) gin.HandlerFunc {
	files := http.FileServer(http.FS(assets))
	return func(c *gin.Context) {
		requestPath := path.Clean(c.Request.URL.Path)
		if (c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead) ||
			isBackendPath(requestPath) {
			c.Status(http.StatusNotFound)
			return
		}

		name := strings.TrimPrefix(requestPath, "/")
		if name == "." || name == "" {
			serveFile(c, files, "index.html")
			return
		}

		info, err := fs.Stat(assets, name)
		if err == nil && !info.IsDir() {
			serveFile(c, files, name)
			return
		}
		if err == nil || path.Ext(name) != "" {
			c.Status(http.StatusNotFound)
			return
		}

		serveFile(c, files, "index.html")
	}
}

func serveFile(c *gin.Context, files http.Handler, name string) {
	if strings.HasPrefix(name, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	originalPath := c.Request.URL.Path
	defer func() { c.Request.URL.Path = originalPath }()
	if name == "index.html" {
		c.Request.URL.Path = "/"
	} else {
		c.Request.URL.Path = "/" + name
	}
	files.ServeHTTP(c.Writer, c.Request)
}

func isBackendPath(requestPath string) bool {
	for _, prefix := range []string{"/api", "/swagger", "/health"} {
		if requestPath == prefix || strings.HasPrefix(requestPath, prefix+"/") {
			return true
		}
	}
	return false
}
