package terraform

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"sort"

	tfjson "github.com/hashicorp/terraform-json"
)

const localModuleSource = "<local-module>"

type approvalPlan struct {
	FormatVersion     string                          `json:"format_version,omitempty"`
	TerraformVersion  string                          `json:"terraform_version,omitempty"`
	Variables         map[string]*tfjson.PlanVariable `json:"variables,omitempty"`
	Complete          *bool                           `json:"complete,omitempty"`
	Config            *tfjson.Config                  `json:"configuration,omitempty"`
	ResourceChanges   []*approvalResourceChange       `json:"resource_changes,omitempty"`
	DeferredChanges   []*approvalDeferredChange       `json:"deferred_changes,omitempty"`
	OutputChanges     map[string]*approvalChange      `json:"output_changes,omitempty"`
	ActionInvocations []*tfjson.ActionInvocation      `json:"action_invocations,omitempty"`
}

type approvalResourceChange struct {
	Address         string              `json:"address,omitempty"`
	PreviousAddress string              `json:"previous_address,omitempty"`
	ModuleAddress   string              `json:"module_address,omitempty"`
	Mode            tfjson.ResourceMode `json:"mode,omitempty"`
	Type            string              `json:"type,omitempty"`
	Name            string              `json:"name,omitempty"`
	Index           any                 `json:"index,omitempty"`
	ProviderName    string              `json:"provider_name,omitempty"`
	DeposedKey      string              `json:"deposed,omitempty"`
	Change          *approvalChange     `json:"change,omitempty"`
}

type approvalDeferredChange struct {
	Reason         string                  `json:"reason,omitempty"`
	ResourceChange *approvalResourceChange `json:"resource_change,omitempty"`
}

type approvalChange struct {
	Actions         tfjson.Actions      `json:"actions,omitempty"`
	Values          *approvalValueDelta `json:"values,omitempty"`
	AfterUnknown    any                 `json:"after_unknown,omitempty"`
	BeforeSensitive any                 `json:"before_sensitive,omitempty"`
	AfterSensitive  any                 `json:"after_sensitive,omitempty"`
	Importing       *tfjson.Importing   `json:"importing,omitempty"`
	GeneratedConfig string              `json:"generated_config,omitempty"`
	ReplacePaths    []any               `json:"replace_paths,omitempty"`
	BeforeIdentity  any                 `json:"before_identity,omitempty"`
	AfterIdentity   any                 `json:"after_identity,omitempty"`
}

type approvalValueDelta struct {
	BeforePresent bool                           `json:"before_present"`
	AfterPresent  bool                           `json:"after_present"`
	Before        any                            `json:"before,omitempty"`
	After         any                            `json:"after,omitempty"`
	Fields        map[string]*approvalValueDelta `json:"fields,omitempty"`
}

// Builds the stable subset of a Terraform plan that represents what the user approved.
func newApprovalPlan(plan *tfjson.Plan) (*approvalPlan, error) {
	if plan == nil {
		return nil, fmt.Errorf("terraform plan is nil")
	}
	result := &approvalPlan{
		FormatVersion:     plan.FormatVersion,
		TerraformVersion:  plan.TerraformVersion,
		Variables:         plan.Variables,
		Complete:          plan.Complete,
		Config:            normalizedConfig(plan.Config),
		OutputChanges:     approvalChanges(plan.OutputChanges),
		ActionInvocations: plan.ActionInvocations,
	}
	for _, change := range plan.ResourceChanges {
		if normalized := newApprovalResourceChange(change); normalized != nil {
			result.ResourceChanges = append(result.ResourceChanges, normalized)
		}
	}
	for _, deferred := range plan.DeferredChanges {
		if deferred == nil {
			continue
		}
		if normalized := newApprovalResourceChange(deferred.ResourceChange); normalized != nil {
			result.DeferredChanges = append(result.DeferredChanges, &approvalDeferredChange{
				Reason: deferred.Reason, ResourceChange: normalized,
			})
		}
	}
	sort.Slice(result.ResourceChanges, func(i, j int) bool {
		return resourceChangeKey(result.ResourceChanges[i]) < resourceChangeKey(result.ResourceChanges[j])
	})
	sort.Slice(result.DeferredChanges, func(i, j int) bool {
		return resourceChangeKey(result.DeferredChanges[i].ResourceChange) <
			resourceChangeKey(result.DeferredChanges[j].ResourceChange)
	})
	return result, nil
}

// Keeps an actionable managed-resource change and drops data, no-op, and read changes.
func newApprovalResourceChange(change *tfjson.ResourceChange) *approvalResourceChange {
	if change == nil || change.Change == nil || change.Mode == tfjson.DataResourceMode ||
		change.Change.Actions.NoOp() || change.Change.Actions.Read() {
		return nil
	}
	return &approvalResourceChange{
		Address:         change.Address,
		PreviousAddress: change.PreviousAddress,
		ModuleAddress:   change.ModuleAddress,
		Mode:            change.Mode,
		Type:            change.Type,
		Name:            change.Name,
		Index:           change.Index,
		ProviderName:    change.ProviderName,
		DeposedKey:      change.DeposedKey,
		Change:          newApprovalChange(change.Change),
	}
}

// Preserves action metadata while reducing before and after values to their meaningful delta.
func newApprovalChange(change *tfjson.Change) *approvalChange {
	if change == nil {
		return nil
	}
	beforePresent, afterPresent := true, true
	if change.Actions.Create() {
		beforePresent = false
	}
	if change.Actions.Delete() || change.Actions.Forget() {
		afterPresent = false
	}
	return &approvalChange{
		Actions:         change.Actions,
		Values:          changedValues(change.Before, beforePresent, change.After, afterPresent),
		AfterUnknown:    change.AfterUnknown,
		BeforeSensitive: change.BeforeSensitive,
		AfterSensitive:  change.AfterSensitive,
		Importing:       change.Importing,
		GeneratedConfig: change.GeneratedConfig,
		ReplacePaths:    change.ReplacePaths,
		BeforeIdentity:  change.BeforeIdentity,
		AfterIdentity:   change.AfterIdentity,
	}
}

// Converts named output changes to the same delta representation used for resources.
func approvalChanges(changes map[string]*tfjson.Change) map[string]*approvalChange {
	if len(changes) == 0 {
		return nil
	}
	result := make(map[string]*approvalChange, len(changes))
	for name, change := range changes {
		result[name] = newApprovalChange(change)
	}
	return result
}

// Recursively removes equal map fields but preserves ordered collections as indivisible values.
func changedValues(before any, beforePresent bool, after any, afterPresent bool) *approvalValueDelta {
	if beforePresent == afterPresent && reflect.DeepEqual(before, after) {
		return nil
	}
	beforeMap, beforeIsMap := before.(map[string]any)
	afterMap, afterIsMap := after.(map[string]any)
	if beforePresent && afterPresent && beforeIsMap && afterIsMap {
		fields := make(map[string]*approvalValueDelta)
		for name, beforeValue := range beforeMap {
			afterValue, found := afterMap[name]
			if delta := changedValues(beforeValue, true, afterValue, found); delta != nil {
				fields[name] = delta
			}
		}
		for name, afterValue := range afterMap {
			if _, found := beforeMap[name]; found {
				continue
			}
			fields[name] = changedValues(nil, false, afterValue, true)
		}
		if len(fields) == 0 {
			return nil
		}
		return &approvalValueDelta{BeforePresent: true, AfterPresent: true, Fields: fields}
	}
	return &approvalValueDelta{
		BeforePresent: beforePresent,
		AfterPresent:  afterPresent,
		Before:        before,
		After:         after,
	}
}

// Copies the configuration before normalizing module sources, leaving the original plan untouched.
func normalizedConfig(config *tfjson.Config) *tfjson.Config {
	if config == nil {
		return nil
	}
	result := *config
	result.RootModule = normalizedConfigModule(config.RootModule)
	return &result
}

// Replaces absolute local module sources while preserving relative and remote source identities.
func normalizedConfigModule(module *tfjson.ConfigModule) *tfjson.ConfigModule {
	if module == nil {
		return nil
	}
	result := *module
	if len(module.ModuleCalls) == 0 {
		return &result
	}
	result.ModuleCalls = make(map[string]*tfjson.ModuleCall, len(module.ModuleCalls))
	for name, call := range module.ModuleCalls {
		if call == nil {
			result.ModuleCalls[name] = nil
			continue
		}
		normalized := *call
		if filepath.IsAbs(normalized.Source) {
			normalized.Source = localModuleSource
		}
		normalized.Module = normalizedConfigModule(call.Module)
		result.ModuleCalls[name] = &normalized
	}
	return &result
}

// Identifies a resource instance and its deposed predecessor for deterministic ordering.
func resourceChangeKey(change *approvalResourceChange) string {
	return change.Address + "\x00" + change.DeposedKey + "\x00" + change.PreviousAddress
}

// Hashes the canonical JSON form of the plan's approval-relevant projection.
func terraformPlanDigest(plan *tfjson.Plan) ([]byte, error) {
	approval, err := newApprovalPlan(plan)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(approval)
	if err != nil {
		return nil, fmt.Errorf("marshal terraform approval plan: %w", err)
	}
	digest := sha256.Sum256(data)
	return digest[:], nil
}
