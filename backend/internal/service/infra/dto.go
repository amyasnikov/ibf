package infra

import (
	"encoding/json"
	"time"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	"github.com/amyasnikov/iacinator/internal/service"
)

type InfraCreateRequest struct {
	TeamID        int64  `json:"team"            binding:"required,gt=0"`
	Name          string `json:"name"            binding:"required"`
	Description   string `json:"description"`
	Executable    string `json:"executable"      binding:"required"`
	Type          string `json:"type"            binding:"required"`
	DedupIsSuffix bool   `json:"dedup_is_suffix"`
	DedupLength   int    `json:"dedup_length"    binding:"required"`
}

type InfraCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type InfraUpdateRequest struct {
	TeamID        *int64  `json:"team"            binding:"omitempty,gt=0"`
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	Executable    *string `json:"executable"`
	Type          *string `json:"type"`
	DedupIsSuffix *bool   `json:"dedup_is_suffix"`
	DedupLength   *int    `json:"dedup_length"`
}

type InfraBrief struct {
	ID            int64     `json:"id"`
	Team          meta.Link `json:"team"`
	Name          string    `json:"name"`
	Executable    string    `json:"executable"`
	Type          string    `json:"type"`
	DedupIsSuffix bool      `json:"dedup_is_suffix"`
	DedupLength   int       `json:"dedup_length"`
	TenantCount   int       `json:"tenant_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Infra struct {
	InfraBrief
	Description string `json:"description"`
}

type InfraTenantCreateRequest struct {
	InfraID           int64  `json:"infra"            binding:"required,gt=0"`
	Name              string `json:"name"             binding:"required"`
	Deduplicator      string `json:"deduplicator"     binding:"required"`
	GrantedToID       *int64 `json:"granted_to"       binding:"omitempty,gt=0"`
	DefaultProviderID *int64 `json:"default_provider" binding:"omitempty,gt=0"`
}

type InfraTenantCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type InfraTenantUpdateRequest struct {
	Name            *string               `json:"name"`
	Deduplicator    *string               `json:"deduplicator"`
	GrantedTo       service.OptionalInt64 `json:"granted_to"`
	DefaultProvider service.OptionalInt64 `json:"default_provider"`
}

type InfraTenantApplyRequest struct {
	BlockIDs []int64 `json:"block_ids" binding:"omitempty,dive,gt=0"`
}

type InfraTenantApplyPlannedRequest struct {
	PlanJobID int64 `json:"plan_job_id" binding:"required,gt=0"`
}

type InfraTenantBrief struct {
	ID              int64     `json:"id"`
	Infra           meta.Link `json:"infra"`
	GrantedTo       meta.Link `json:"granted_to"`
	DefaultProvider meta.Link `json:"default_provider"`
	Name            string    `json:"name"`
	Deduplicator    string    `json:"deduplicator"`
	LockedByJob     meta.Link `json:"locked_by_job"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type InfraTenant struct {
	InfraTenantBrief
	State json.RawMessage `json:"state" swaggertype:"object"`
}

type DiffJobOutput struct {
	Format        portsiac.DiffFormat `json:"format"`
	HasDiff       bool                `json:"has_diff"`
	Text          string              `json:"text"`
	Digest        []byte              `json:"digest"`
	DirtyBlockIDs []int64             `json:"dirty_block_ids"`
}

type CalcDiffArgs struct {
	JobID    int64   `json:"job_id,omitempty"`
	TenantID int64   `json:"tenant_id"`
	BlockIDs []int64 `json:"block_ids"`
}

func (a CalcDiffArgs) Kind() string {
	return string(domainjob.WorkflowCalcDiff)
}

func (a *CalcDiffArgs) SetJobID(id int64) {
	a.JobID = id
}

type ApplyArgs struct {
	JobID     int64   `json:"job_id,omitempty"`
	TenantID  int64   `json:"tenant_id"`
	BlockIDs  []int64 `json:"block_ids"`
	PlanJobID int64   `json:"plan_job_id"`
	Digest    []byte  `json:"digest"`
}

func (a ApplyArgs) Kind() string {
	return string(domainjob.WorkflowApplyPlanned)
}

func (a *ApplyArgs) SetJobID(id int64) {
	a.JobID = id
}
