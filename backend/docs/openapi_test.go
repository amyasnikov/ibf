package docs_test

import (
	"encoding/json"
	"testing"

	swagger "github.com/swaggo/swag/v2"

	_ "github.com/amyasnikov/iacinator/docs"
)

func TestGeneratedOpenAPISpec(t *testing.T) {
	doc, err := swagger.ReadDoc()
	if err != nil {
		t.Fatalf("read generated OpenAPI spec: %v", err)
	}

	var spec struct {
		OpenAPI string                     `json:"openapi"`
		Paths   map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		t.Fatalf("unmarshal generated OpenAPI spec: %v", err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("openapi = %q, want 3.1.0", spec.OpenAPI)
	}
	for _, path := range []string{"/login", "/infras", "/blocks/{id}"} {
		if _, ok := spec.Paths[path]; !ok {
			t.Fatalf("generated OpenAPI spec is missing path %s", path)
		}
	}
	if _, ok := spec.Paths["/health"]; ok {
		t.Fatal("generated OpenAPI spec includes /health")
	}
}
