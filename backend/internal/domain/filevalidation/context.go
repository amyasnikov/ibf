package filevalidation

import (
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/api"
)

type ValidationContext struct {
	UserContext map[string]any
	client      api.APIClient
}

type BlockRepr struct {
	ID       int64          `json:"id"`
	Name     string         `json:"name"`
	Template meta.Link      `json:"template"`
	Tenant   meta.Link      `json:"tenant"`
	Values   map[string]any `json:"values"`
}
