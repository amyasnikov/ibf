package provider

import (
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
