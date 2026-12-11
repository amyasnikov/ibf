package provider

import (
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/service"
)

type SyncConfig struct {
	DataSource  meta.Link       `json:"data_source"`
	Rules       []SyncRuleEntry `json:"rules"`
	LockedByJob meta.Link       `json:"locked_by_job"`
}

type SyncRuleEntry struct {
	ProviderType meta.Link `json:"provider_type"`
	provider.SyncRule
}

type SyncConfigPatch struct {
	DataSource  service.OptionalInt64 `json:"data_source" swaggertype:"integer" extensions:"x-nullable"`
	UpsertRules []SyncRulePatch       `json:"upsert_rules"`
	RemoveRules []int64               `json:"remove_rules"`
}

type SyncRulePatch struct {
	ProviderTypeID int64                    `json:"provider_type" binding:"required,gt=0"`
	Enabled        *bool                    `json:"enabled"`
	Path           *string                  `json:"path"`
	NamePath       *string                  `json:"name_path"`
	Fields         *[]provider.FieldBinding `json:"fields"`
}

type SyncRequest struct {
	ProviderTypeIDs []int64 `json:"provider_type_ids"`
}

type SyncArgs struct {
	JobID           int64   `json:"job_id,omitempty"`
	InfraID         int64   `json:"infra_id"`
	ProviderTypeIDs []int64 `json:"provider_type_ids,omitempty"`
}

func (a SyncArgs) Kind() string       { return string(job.WorkflowProviderSync) }
func (a *SyncArgs) SetJobID(id int64) { a.JobID = id }

type SyncResult struct {
	ProviderTypes []SyncTypeResult `json:"provider_types"`
}

type SyncTypeResult struct {
	ProviderType meta.Link      `json:"provider_type"`
	Created      int            `json:"created"`
	Updated      int            `json:"updated"`
	Unchanged    int            `json:"unchanged"`
	Deleted      int            `json:"deleted"`
	Conflicts    []string       `json:"conflicts,omitempty"`
	Retained     []SyncRetained `json:"retained,omitempty"`
	Error        string         `json:"error,omitempty"`
}

type SyncRetained struct {
	Provider meta.Link                  `json:"provider"`
	Blockers []meta.DeletePreviewEntity `json:"blockers"`
}
