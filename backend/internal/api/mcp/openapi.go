package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
)

type openAPIDocument struct {
	Paths      map[string]map[string]openAPIOperation `json:"paths"`
	Components struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	} `json:"components"`
}

type openAPIOperation struct {
	Summary     string              `json:"summary"`
	Parameters  []openAPIParameter  `json:"parameters"`
	RequestBody *openAPIRequestBody `json:"requestBody"`
}

type openAPIParameter struct {
	Name        string          `json:"name"`
	In          string          `json:"in"`
	Description string          `json:"description"`
	Required    bool            `json:"required"`
	Schema      json.RawMessage `json:"schema"`
}

type openAPIRequestBody struct {
	Required bool `json:"required"`
	Content  map[string]struct {
		Schema json.RawMessage `json:"schema"`
	} `json:"content"`
}

type Description struct {
	Operation       string   `json:"operation"`
	Purpose         string   `json:"purpose"`
	Method          string   `json:"method"`
	Path            string   `json:"path"`
	PathParameters  []any    `json:"path_parameters,omitempty"`
	QueryParameters []any    `json:"query_parameters,omitempty"`
	Body            any      `json:"body,omitempty"`
	Notes           []string `json:"notes,omitempty"`
	Documentation   []string `json:"documentation"`
}

func parseOpenAPI(data []byte) (openAPIDocument, error) {
	var document openAPIDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return document, fmt.Errorf("parse OpenAPI specification: %w", err)
	}
	return document, nil
}

func (c *catalog) describe(id string) (Description, error) {
	op, ok := c.byID[id]
	if !ok {
		return Description{}, unknownOperationError()
	}
	description := Description{
		Operation: id, Purpose: op.spec.Summary, Method: op.Method, Path: op.Path,
		Notes: op.Notes, Documentation: documentationLinks(op),
	}
	for _, parameter := range op.spec.Parameters {
		resolved := c.spec.resolve(parameter.Schema)
		item := map[string]any{
			"name": parameter.Name, "description": parameter.Description,
			"required": parameter.Required, "schema": resolved,
		}
		switch parameter.In {
		case "path":
			description.PathParameters = append(description.PathParameters, item)
		case "query":
			description.QueryParameters = append(description.QueryParameters, item)
		}
	}
	if op.spec.RequestBody != nil {
		content, ok := op.spec.RequestBody.Content["application/json"]
		if ok {
			description.Body = map[string]any{
				"required": op.spec.RequestBody.Required, "schema": c.spec.resolve(content.Schema),
			}
		}
	}
	return description, nil
}

func (d openAPIDocument) resolve(raw json.RawMessage) any {
	return d.resolveValue(raw, make(map[string]bool))
}

func (d openAPIDocument) resolveValue(raw json.RawMessage, resolving map[string]bool) any {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return d.resolveAny(value, resolving)
}

func (d openAPIDocument) resolveAny(value any, resolving map[string]bool) any {
	switch value := value.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok {
			return d.resolveRef(ref, resolving)
		}
		for key, child := range value {
			value[key] = d.resolveAny(child, resolving)
		}
		return value
	case []any:
		for index, child := range value {
			value[index] = d.resolveAny(child, resolving)
		}
		return value
	default:
		return value
	}
}

func (d openAPIDocument) resolveRef(ref string, resolving map[string]bool) any {
	const prefix = "#/components/schemas/"
	name, ok := strings.CutPrefix(ref, prefix)
	if !ok || resolving[ref] {
		return map[string]any{"$ref": ref}
	}
	raw, ok := d.Components.Schemas[name]
	if !ok {
		return map[string]any{"$ref": ref}
	}
	resolving[ref] = true
	resolved := d.resolveValue(raw, resolving)
	delete(resolving, ref)
	return resolved
}

func documentationLinks(op operation) []string {
	var topics []string
	switch op.Entity {
	case "blocktemplates":
		topics = []string{"form-fields", "block-validation", "validation-api-client", "block-dependencies",
			"multiple-providers", "naming", "provide"}
	case "blocks":
		topics = []string{"block-validation", "block-dependencies", "form-fields", "consume"}
	case "providers", "providertypes":
		topics = []string{"provide", "multiple-providers", "naming"}
	case "scopes":
		topics = []string{"consume", "deduplicators", "permissions", "naming"}
	case "infras":
		topics = []string{"provide", "deduplicators", "permissions"}
	case "datasources", "files":
		topics = []string{"provide", "naming"}
	case "teams":
		topics = []string{"provide", "permissions"}
	case "savedfilters", "jobs":
		topics = []string{"consume"}
	}
	links := make([]string, 0, len(topics)+1)
	for _, topic := range append(topics, "api") {
		links = append(links, "ibf://docs/"+topic)
	}
	return links
}
