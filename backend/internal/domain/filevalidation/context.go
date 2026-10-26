package filevalidation

import (
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
)

type ValidationContext struct {
	UserContext map[string]any
	client      api.APIClient
}

type BlockRepr struct {
	ID       int64          `json:"id"`
	Name     string         `json:"name"`
	Template meta.Link      `json:"template"`
	Scope    meta.Link      `json:"scope"`
	Infra    meta.Link      `json:"infra"`
	Values   map[string]any `json:"values"`
}
