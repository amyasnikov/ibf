package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

type baseURLKey struct{}

// auditedResult carries the result of an operation that records audit entries, with its caller and start time.
type auditedResult struct {
	result any
	actor  user.User
	since  time.Time
}

// audited marks an executor whose successful calls record audit entries, so its result links to the changelog.
func audited(execute operationExecutor) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		since := time.Now()
		result, err := execute(ctx, caller, input)
		if err != nil {
			return nil, err
		}
		return auditedResult{result: result, actor: caller, since: since}, nil
	}
}

// parsePublicURL validates the configured public base URL of the web UI; an empty value means "derive per request".
func parsePublicURL(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid public URL %q: %w", raw, err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("invalid public URL %q: expected http(s)://host[:port][/path]", raw)
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}

// withBaseURL stores the web UI base URL in each request context: the configured one, or one derived from headers.
func withBaseURL(next http.Handler, publicURL string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := publicURL
		if base == "" {
			base = requestBaseURL(r)
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), baseURLKey{}, base)))
	})
}

// requestBaseURL derives the origin the client used, honouring X-Forwarded-Proto and X-Forwarded-Host from proxies.
func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := strings.ToLower(firstHeaderValue(r.Header, "X-Forwarded-Proto")); proto == "http" || proto == "https" {
		scheme = proto
	}
	host := r.Host
	if forwarded := firstHeaderValue(r.Header, "X-Forwarded-Host"); forwarded != "" {
		host = forwarded
	}
	return (&url.URL{Scheme: scheme, Host: host}).String()
}

// firstHeaderValue returns the value added by the proxy closest to the client.
func firstHeaderValue(header http.Header, name string) string {
	first, _, _ := strings.Cut(header.Get(name), ",")
	return strings.TrimSpace(first)
}

// changelogURL links to the actor's user changelog filtered to entries recorded since the given time. The page
// names the actor explicitly, so it shows the token owner's changes whoever is signed in to the web UI.
func changelogURL(ctx context.Context, actorID int64, since time.Time) string {
	base, _ := ctx.Value(baseURLKey{}).(string)
	query := url.Values{"created_after": {since.UTC().Format(time.RFC3339)}}
	return fmt.Sprintf("%s/admin/users/%d/changelog?%s", base, actorID, query.Encode())
}

// changelogToolResult returns the operation result unchanged, followed by a text block with the changelog link.
func changelogToolResult(ctx context.Context, audited auditedResult) (*sdk.CallToolResult, any, error) {
	data, err := json.Marshal(audited.result)
	if err != nil {
		return nil, nil, err
	}
	link := changelogURL(ctx, audited.actor.ID, audited.since)
	note := fmt.Sprintf("This change is recorded in the changelog of Infrabuf user %[1]q, who owns this API token: "+
		"%[2]s\nWhen reporting the task result, give the user the changelog link from the task's first change; "+
		"it lists every change %[1]q made since then. Tell the user that opening it requires signing in to "+
		"Infrabuf as %[1]q or as a superuser.", audited.actor.Username, link)
	return &sdk.CallToolResult{Content: []sdk.Content{
		&sdk.TextContent{Text: string(data)},
		&sdk.TextContent{Text: note},
	}}, audited.result, nil
}
