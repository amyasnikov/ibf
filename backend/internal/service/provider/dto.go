package provider

import (
	"encoding/json"
	"time"

	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
)

type ProviderTypeCreateRequest struct {
	Name    string `json:"name"    binding:"required"`
	Link    string `json:"link"    binding:"required"`
	Version string `json:"version" binding:"required"`
}

type ProviderTypeCreateResponse struct {
	ID      int64  `json:"id"`
	InfraID int64  `json:"infra_id"`
	Name    string `json:"name"`
}

type ProviderTypeUpdateRequest struct {
	Version *string `json:"version"`
}

type ProviderCreateRequest struct {
	Name           string          `json:"name"             binding:"required"`
	ProviderTypeID int64           `json:"provider_type_id" binding:"required"`
	Values         json.RawMessage `json:"values"           binding:"required"`
}

type ProviderCreateResponse struct {
	ID      int64  `json:"id"`
	InfraID int64  `json:"infra_id"`
	Name    string `json:"name"`
}

type ProviderUpdateRequest struct {
	Name   *string          `json:"name"`
	Values *json.RawMessage `json:"values"`
}

type Provider struct {
	ID               int64           `json:"id"`
	InfraID          int64           `json:"infra_id"`
	ProviderTypeID   int64           `json:"provider_type_id"`
	ProviderTypeName string          `json:"provider_type_name"`
	Name             string          `json:"name"`
	Values           json.RawMessage `json:"values"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type ProviderType struct {
	ID              int64                         `json:"id"`
	InfraID         int64                         `json:"infra_id"`
	Name            string                        `json:"name"`
	Link            string                        `json:"link"`
	Version         string                        `json:"version"`
	Schema          domainprovider.ProviderSchema `json:"schema"`
	SchemaIsSyncing bool                          `json:"schema_is_syncing"`
	CreatedAt       time.Time                     `json:"created_at"`
	UpdatedAt       time.Time                     `json:"updated_at"`
	LastSyncJobID   *int64                        `json:"last_sync_job_id"`
}
