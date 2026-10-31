package provider

import (
	"encoding/json"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
)

type ProviderTypeSchemaSyncArgs struct {
	JobID          int64 `json:"job_id,omitempty"`
	ProviderTypeID int64 `json:"provider_type_id"`
}

func (a ProviderTypeSchemaSyncArgs) Kind() string {
	return string(job.WorkflowProviderTypeSchemaSync)
}

func (a *ProviderTypeSchemaSyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type ProviderTypeCreateRequest struct {
	Name            string   `json:"name"             binding:"required"`
	Link            string   `json:"link"             binding:"required"`
	Version         string   `json:"version"          binding:"required"`
	SecretOverrides []string `json:"secret_overrides"`
}

type ProviderTypeCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type ProviderTypeUpdateRequest struct {
	Version         *string   `json:"version"`
	SecretOverrides *[]string `json:"secret_overrides"`
}

type ProviderCreateRequest struct {
	Name           string          `json:"name"          binding:"required"`
	ProviderTypeID int64           `json:"provider_type" binding:"required"`
	Values         json.RawMessage `json:"values"        binding:"required" swaggertype:"object"`
}

type ProviderCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type ProviderUpdateRequest struct {
	// Name is immutable: a value different from the current name is rejected.
	Name   *string          `json:"name"`
	Values *json.RawMessage `json:"values" swaggertype:"object"`
}

type ProviderBrief struct {
	ID           int64     `json:"id"`
	Infra        meta.Link `json:"infra"`
	ProviderType meta.Link `json:"provider_type"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Provider struct {
	ProviderBrief
	Values         json.RawMessage `json:"values" swaggertype:"object"`
	DefinedSecrets []string        `json:"defined_secrets"`
}

type ProviderTypeBrief struct {
	ID          int64     `json:"id"`
	Infra       meta.Link `json:"infra"`
	Name        string    `json:"name"`
	Link        string    `json:"link"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	LockedByJob meta.Link `json:"locked_by_job"`
}

type ProviderType struct {
	ProviderTypeBrief
	Schema          domainprovider.ProviderSchema `json:"schema" swaggertype:"object"`
	SecretOverrides []string                      `json:"secret_overrides"`
}
