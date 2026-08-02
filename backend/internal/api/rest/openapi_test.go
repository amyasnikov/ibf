package rest

import (
	"encoding/json"
	"testing"
)

func TestEmbeddedOpenAPISpec(t *testing.T) {
	var spec struct {
		OpenAPI string                     `json:"openapi"`
		Paths   map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(OpenAPISpec, &spec); err != nil {
		t.Fatalf("unmarshal embedded OpenAPI spec: %v", err)
	}
	if spec.OpenAPI != "3.0.3" {
		t.Fatalf("openapi = %q, want 3.0.3", spec.OpenAPI)
	}
	for _, path := range []string{"/login", "/infras", "/blocks/{id}", "/jobs/{id}/cancel"} {
		if _, ok := spec.Paths[path]; !ok {
			t.Fatalf("embedded OpenAPI spec is missing path %s", path)
		}
	}
	if _, ok := spec.Paths["/health"]; ok {
		t.Fatal("embedded OpenAPI spec includes /health")
	}
}
