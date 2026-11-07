package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

const serverInstructions = `Infrabuf manages low-code infrastructure changes. Use infrabuf_docs to read the
overview when needed, infrabuf_search to find an operation, infrabuf_describe to inspect its exact inputs and
workflow notes, then infrabuf_execute to call it. Prefer small list pages and detail reads only when needed.`

type server struct {
	catalog *catalog
	spec    openAPIDocument
	guides  map[string]guide
}

func NewHandler(services Services) (http.Handler, error) {
	spec, err := parseOpenAPI(rest.OpenAPISpec)
	if err != nil {
		return nil, err
	}
	guides, err := loadGuides()
	if err != nil {
		return nil, err
	}
	s := &server{catalog: newCatalog(services), spec: spec, guides: guides}
	mcpServer := sdk.NewServer(
		&sdk.Implementation{Name: "infrabuf", Version: "1.0.0"},
		&sdk.ServerOptions{Instructions: serverInstructions},
	)
	s.registerTools(mcpServer)
	s.registerResources(mcpServer)
	return sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return mcpServer },
		&sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	), nil
}

func (s *server) registerTools(server *sdk.Server) {
	server.AddTool(&sdk.Tool{
		Name:        "infrabuf_search",
		Description: "Search Infrabuf operations by terms, entity, action, route, or keywords.",
		InputSchema: json.RawMessage(
			`{"type":"object","properties":{"query":{"type":"string"},"entity":{"type":"string"},"action":{"type":"string"},"limit":{"type":"integer","minimum":1,"maximum":20}}}`,
		),
	}, toolHandler(func(_ context.Context, input SearchInput) (any, error) {
		return s.catalog.search(input), nil
	}))
	server.AddTool(&sdk.Tool{
		Name:        "infrabuf_describe",
		Description: "Describe one operation with resolved OpenAPI input schemas and workflow notes.",
		InputSchema: json.RawMessage(
			`{"type":"object","properties":{"operation":{"type":"string"}},"required":["operation"]}`,
		),
	}, toolHandler(func(_ context.Context, input struct {
		Operation string `json:"operation"`
	}) (any, error) {
		return s.catalog.describe(s.spec, input.Operation)
	}))
	server.AddTool(&sdk.Tool{
		Name:        "infrabuf_execute",
		Description: "Execute a discovered operation using its single path ID, query values, and REST JSON body.",
		InputSchema: json.RawMessage(
			`{"type":"object","properties":{"operation":{"type":"string"},"id":{"type":"integer","minimum":1},"query":{"type":"object","additionalProperties":true},"body":{"type":"object","additionalProperties":true}},"required":["operation"]}`,
		),
	}, toolHandler(s.execute))
	server.AddTool(&sdk.Tool{
		Name:        "infrabuf_docs",
		Description: "List or read Infrabuf guides: overview, provide, consume, and api.",
		InputSchema: json.RawMessage(
			`{"type":"object","properties":{"topic":{"type":"string","enum":["overview","provide","consume","api"]}}}`,
		),
	}, toolHandler(func(_ context.Context, input DocsInput) (any, error) {
		return readDocs(s.guides, input)
	}))
}

func (s *server) registerResources(server *sdk.Server) {
	for _, topic := range []string{"overview", "provide", "consume", "api"} {
		guide := s.guides[topic]
		server.AddResource(&sdk.Resource{
			URI: guide.URI, Name: "Infrabuf " + topic, Description: "Agent-facing Infrabuf " + topic + " guide",
			MIMEType: "text/markdown",
		}, func(context.Context, *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
			return &sdk.ReadResourceResult{Contents: []*sdk.ResourceContents{{
				URI: guide.URI, MIMEType: "text/markdown", Text: guide.Text,
			}}}, nil
		})
	}
}

func toolHandler[T any](fn func(context.Context, T) (any, error)) sdk.ToolHandler {
	return func(ctx context.Context, request *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		var input T
		if err := json.Unmarshal(request.Params.Arguments, &input); err != nil {
			return errorToolResult(err), nil
		}
		result, err := fn(ctx, input)
		if err != nil {
			return errorToolResult(err), nil
		}
		return structuredToolResult(result)
	}
}

func (s *server) execute(ctx context.Context, input ExecuteInput) (any, error) {
	caller, ok := user.UserFromContext(ctx)
	if !ok {
		return nil, requestError("authentication required")
	}
	op, ok := s.catalog.byID[input.Operation]
	if !ok {
		return nil, requestError("unknown operation")
	}
	if op.Method != http.MethodGet {
		grant := user.GrantWrite
		switch op.ID {
		case "scopes.applyplanned":
			grant = user.GrantApply
		case "scopes.calcdiff", "scopes.calcimport", "scopes.doimport", "datasources.sync",
			"providertypes.schemasync", "jobs.cancel":
			grant = user.GrantWorkflows
		}
		if err := authz.RequireTokenGrant(caller, grant); err != nil {
			return nil, err
		}
	}
	return op.execute(ctx, caller, input)
}

func structuredToolResult(value any) (*sdk.CallToolResult, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return &sdk.CallToolResult{
		Content: []sdk.Content{&sdk.TextContent{Text: string(data)}}, StructuredContent: value,
	}, nil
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
