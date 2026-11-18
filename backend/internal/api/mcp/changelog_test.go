package mcp

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRequestBaseURL(t *testing.T) {
	plain := httptest.NewRequest(http.MethodPost, "http://infrabuf.local:8009/mcp", http.NoBody)
	assert.Equal(t, "http://infrabuf.local:8009", requestBaseURL(plain))

	direct := httptest.NewRequest(http.MethodPost, "https://infrabuf.local/mcp", http.NoBody)
	direct.TLS = &tls.ConnectionState{}
	assert.Equal(t, "https://infrabuf.local", requestBaseURL(direct))

	proxied := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8009/mcp", http.NoBody)
	proxied.Header.Set("X-Forwarded-Proto", "HTTPS, http")
	proxied.Header.Set("X-Forwarded-Host", "infrabuf.example.com, proxy.internal")
	assert.Equal(t, "https://infrabuf.example.com", requestBaseURL(proxied))

	bogus := httptest.NewRequest(http.MethodPost, "http://infrabuf.local/mcp", http.NoBody)
	bogus.Header.Set("X-Forwarded-Proto", "javascript")
	assert.Equal(t, "http://infrabuf.local", requestBaseURL(bogus))
}

func TestWithBaseURL(t *testing.T) {
	since := time.Date(2026, 11, 17, 10, 30, 15, 900, time.FixedZone("CET", 3600))
	var link string
	capture := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		link = changelogURL(r.Context(), 8, since)
	})
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8009/mcp", http.NoBody)
	request.Header.Set("X-Forwarded-Host", "forwarded.example.com")

	withBaseURL(capture, "https://infrabuf.example.com/ui").ServeHTTP(httptest.NewRecorder(), request)
	assert.Equal(
		t,
		"https://infrabuf.example.com/ui/admin/users/8/changelog?created_after=2026-11-17T09%3A30%3A15Z",
		link,
	)

	withBaseURL(capture, "").ServeHTTP(httptest.NewRecorder(), request)
	assert.Equal(t, "http://forwarded.example.com/admin/users/8/changelog?created_after=2026-11-17T09%3A30%3A15Z", link)
	assert.Equal(t, "/admin/users/8/changelog?created_after=2026-11-17T09%3A30%3A15Z",
		changelogURL(context.Background(), 8, since))
}
