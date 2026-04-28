package infra

import (
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type InfraCreateRequest struct {
	TeamID        int64  `json:"team_id"`
	Name          string `json:"name"            binding:"required"`
	Description   string `json:"description"`
	Executable    string `json:"executable"      binding:"required"`
	Type          string `json:"type"            binding:"required"`
	DedupIsSuffix bool   `json:"dedup_is_suffix"`
	DedupLength   int    `json:"dedup_length"`
}

type InfraCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type InfraUpdateRequest struct {
	TeamID        int64   `json:"team_id"`
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	Executable    *string `json:"executable"`
	Type          *string `json:"type"`
	DedupIsSuffix *bool   `json:"dedup_is_suffix"`
	DedupLength   *int    `json:"dedup_length"`
}

type Infra struct {
	ID            int64     `json:"id"`
	Team          meta.Link `json:"team"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	Executable    *string   `json:"executable,omitempty"`
	Type          string    `json:"type"`
	DedupIsSuffix bool      `json:"dedup_is_suffix"`
	DedupLength   int       `json:"dedup_length"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
