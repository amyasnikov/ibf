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

// SyncConfigUpdate changes the supplied keys of the provider sync configuration. A supplied rules list replaces
// all rules: provider types missing from it lose their rule.
type SyncConfigUpdate struct {
	DataSource service.OptionalInt64 `json:"data_source" swaggertype:"integer" extensions:"x-nullable"`
	Rules      *[]SyncRuleRequest    `json:"rules"`
}

type SyncRuleRequest struct {
	ProviderTypeID int64 `json:"provider_type"`
	provider.SyncRule
}

// ruleMap returns the supplied rules by provider type ID, or nil when the request keeps the current rules.
func (r SyncConfigUpdate) ruleMap() (map[int64]provider.SyncRule, error) {
	if !r.DataSource.IsSet() && r.Rules == nil {
		return nil, meta.NewEntityValErrorGeneral("Provider sync", "no changes to update")
	}
	if r.Rules == nil {
		return nil, nil
	}
	rules := make(map[int64]provider.SyncRule, len(*r.Rules))
	for _, rule := range *r.Rules {
		if _, duplicate := rules[rule.ProviderTypeID]; duplicate || rule.ProviderTypeID <= 0 {
			return nil, meta.NewEntityValErrorField(
				"Provider sync",
				"rules",
				"provider type IDs must be positive and unique",
			)
		}
		if rule.Fields == nil {
			rule.Fields = []provider.FieldBinding{}
		}
		rules[rule.ProviderTypeID] = rule.SyncRule
	}
	return rules, nil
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
