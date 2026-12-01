package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/amyasnikov/ibf/internal/api/rest"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
)

const serverInstructions = `InfraBuffet lets teams manage infrastructure through IaC and securely share reusable
infrastructure configurations. Use ibf_search to find an operation, ibf_describe to inspect its inputs and workflow
notes, and ibf_execute to call it. Read the relevant guides with ibf_docs before configuring templates, validators,
providers, or scopes. Omit the topic to list the guides.
Prefer small list pages and detail reads only when needed. When a task changed data, end your reply with the
changelog link from the task's first ibf_execute result that includes one.`

type DescribeInput struct {
	Operation string `json:"operation" jsonschema:"operation ID returned by ibf_search"`
}

type server struct {
	catalog *catalog
	guides  guides
}

// NewHandler builds the MCP endpoint. publicURL is the validated web UI base URL used in links; when nil, it is
// derived from each request's Host and X-Forwarded-* headers.
func NewHandler(services Services, publicURL *url.URL) (http.Handler, error) {
	spec, err := parseOpenAPI(rest.OpenAPISpec)
	if err != nil {
		return nil, err
	}
	catalog, err := newCatalog(services, spec)
	if err != nil {
		return nil, err
	}
	guides, err := loadGuides()
	if err != nil {
		return nil, err
	}
	s := &server{catalog: catalog, guides: guides}
	mcpServer := sdk.NewServer(
		&sdk.Implementation{Name: "ibf", Version: "1.0.0"},
		&sdk.ServerOptions{Instructions: serverInstructions},
	)
	s.registerTools(mcpServer)
	s.registerResources(mcpServer)
	handler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return mcpServer },
		&sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
	base := ""
	if publicURL != nil {
		base = publicURL.String()
	}
	return withBaseURL(handler, base), nil
}

func (s *server) registerTools(server *sdk.Server) {
	sdk.AddTool(server, &sdk.Tool{
		Name:        "ibf_search",
		Description: "Search InfraBuffet operations by terms, entity, action, route, or keywords.",
	}, toolHandler(func(_ context.Context, input SearchInput) (any, error) {
		return s.catalog.search(input), nil
	}))
	sdk.AddTool(server, &sdk.Tool{
		Name:        "ibf_describe",
		Description: "Describe one operation with resolved OpenAPI input schemas and workflow notes.",
	}, toolHandler(func(_ context.Context, input DescribeInput) (any, error) {
		return s.catalog.describe(input.Operation)
	}))
	sdk.AddTool(server, &sdk.Tool{
		Name:        "ibf_execute",
		Description: "Execute a discovered operation using its single path ID, query values, and REST JSON body.",
	}, toolAuditHandler(s.execute))
	sdk.AddTool(server, &sdk.Tool{
		Name:        "ibf_docs",
		Description: "List or read InfraBuffet guides: " + strings.Join(s.guides.topics(), ", ") + ".",
	}, toolHandler(func(_ context.Context, input DocsInput) (any, error) {
		return s.guides.read(input)
	}))
}

func (s *server) registerResources(server *sdk.Server) {
	for _, topic := range s.guides.topics() {
		guide := s.guides[topic]
		server.AddResource(&sdk.Resource{
			URI: guide.URI, Name: "InfraBuffet " + topic, Description: "Agent-facing InfraBuffet " + topic + " guide",
			MIMEType: "text/markdown",
		}, func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
			return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{
				URI: guide.URI, MIMEType: "text/markdown", Text: guide.Text,
			}}}, nil
		})
	}
}

// toolHandler returns results as structured content and errors as structured REST-shaped error results.
func toolHandler[In any](fn func(context.Context, In) (any, error)) sdk.ToolHandlerFor[In, any] {
	return func(ctx context.Context, _ *sdk.CallToolRequest, input In) (*sdk.CallToolResult, any, error) {
		result, err := fn(ctx, input)
		if err != nil {
			return errorToolResult(err), nil, nil
		}
		return nil, result, nil
	}
}

// toolAuditHandler adds a changelog link to audited results.
func toolAuditHandler[In any](fn func(context.Context, In) (any, error)) sdk.ToolHandlerFor[In, any] {
	handle := toolHandler(fn)
	return func(ctx context.Context, req *sdk.CallToolRequest, input In) (*sdk.CallToolResult, any, error) {
		response, result, err := handle(ctx, req, input)
		if audited, ok := result.(auditedResult); ok {
			return changelogToolResult(ctx, audited)
		}
		return response, result, err
	}
}

func (s *server) execute(ctx context.Context, input ExecuteInput) (any, error) {
	caller, ok := user.UserFromContext(ctx)
	if !ok {
		return nil, meta.NewAuthenticationError("authentication required")
	}
	op, ok := s.catalog.byID[input.Operation]
	if !ok {
		return nil, unknownOperationError()
	}
	if op.Method != http.MethodGet {
		if err := caller.RequireGrant(op.Grant); err != nil {
			return nil, err
		}
	}
	if input.Body == nil && op.spec.RequestBody != nil && !op.spec.RequestBody.Required {
		input.Body = map[string]any{} // REST accepts an omitted optional body as an empty one
	}
	return op.execute(ctx, caller, input)
}

func errorToolResult(err error) *sdk.CallToolResult {
	apiErr := rest.NewApiError(err)
	data, marshalErr := json.Marshal(apiErr)
	if marshalErr != nil {
		data = []byte(`{"code":500,"category":"unexpected","detail":"failed to encode error"}`)
	}
	return &sdk.CallToolResult{
		Content: []sdk.Content{&sdk.TextContent{Text: string(data)}}, StructuredContent: apiErr, IsError: true,
	}
}
