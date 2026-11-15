package rest

import (
	"encoding/json"
	"testing"
)

func TestEmbeddedOpenAPISpec(t *testing.T) {
	var spec struct {
		OpenAPI string `json:"openapi"`
		Paths   map[string]map[string]struct {
			Security []map[string][]string `json:"security"`
		} `json:"paths"`
		Components struct {
			SecuritySchemes map[string]struct {
				Type   string `json:"type"`
				Scheme string `json:"scheme"`
			} `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(OpenAPISpec, &spec); err != nil {
		t.Fatalf("unmarshal embedded OpenAPI spec: %v", err)
	}
	if spec.OpenAPI != "3.0.3" {
		t.Fatalf("openapi = %q, want 3.0.3", spec.OpenAPI)
	}
	for _, path := range []string{
		"/login", "/infras", "/blocks/{id}", "/jobs/{id}/cancel", "/apitokens", "/users/{id}/auditentries",
	} {
		if _, ok := spec.Paths[path]; !ok {
			t.Fatalf("embedded OpenAPI spec is missing path %s", path)
		}
	}
	if _, ok := spec.Paths["/health"]; ok {
		t.Fatal("embedded OpenAPI spec includes /health")
	}
	bearer := spec.Components.SecuritySchemes["BearerAuth"]
	if bearer.Type != "http" || bearer.Scheme != "bearer" {
		t.Fatal("embedded OpenAPI spec is missing bearer authentication")
	}
	for _, path := range []string{"/users/me", "/apitokens", "/apitokens/{id}"} {
		security := spec.Paths[path]["get"].Security
		if len(security) != 2 || len(security[0]) != 1 || len(security[1]) != 1 {
			t.Fatalf("%s must accept session or bearer authentication: %v", path, security)
		}
	}
	security := spec.Paths["/apitokens"]["post"].Security
	if len(security) != 2 || len(security[0]) != 1 || len(security[1]) != 1 {
		t.Fatalf("token creation must accept session or bearer authentication: %v", security)
	}
}
