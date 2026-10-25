package terraform

import (
	"encoding/json"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
	portsiac "github.com/amyasnikov/infrabuf/internal/ports/iac"
)

func TestCreatedResourceRefs(t *testing.T) {
	t.Parallel()

	plan := &tfjson.Plan{ResourceChanges: []*tfjson.ResourceChange{
		{Address: "module.second.test_item.created", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionCreate}}},
		{Address: "module.first.test_item.replaced", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionDelete, tfjson.ActionCreate}}},
		{Address: "module.first.test_item.created", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionCreate}}},
		{Address: "module.first.test_item.replaced", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionDelete, tfjson.ActionCreate}}},
		{Address: "module.second.test_item.created", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionCreate}}},
		{Address: "module.first.data.test_item.read", Mode: tfjson.DataResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionCreate}}},
		{Address: "module.first.test_item.current", Mode: tfjson.ManagedResourceMode,
			Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionNoop}}},
	}}

	assert.Equal(t, []portsiac.ResourceRef{
		{Block: "first", Resource: "module.first.test_item.created"},
		{Block: "first", Resource: "module.first.test_item.replaced"},
		{Block: "second", Resource: "module.second.test_item.created"},
	}, createdResourceRefs(plan))
	assert.Empty(t, createdResourceRefs(nil))
}

func TestRenderTerraformModuleResolvesDefaultsFromNullValues(t *testing.T) {
	t.Parallel()

	blk := domblock.Block{
		Name: "database",
		Template: domblock.BlockTemplate{FormFields: []domblock.Field{
			domblock.StringField{
				Name: "region", Mode: domblock.FieldModeOptional,
				Default: new("eu-central-1"),
			},
			domblock.NumberField{
				Name: "replicas", Mode: domblock.FieldModeOptional,
				Default: new(float64(2)),
			},
			domblock.BooleanField{
				Name: "enabled", Mode: domblock.FieldModeOptional,
				Default: new(true),
			},
			domblock.StringField{
				Name: "description", Mode: domblock.FieldModeOptional,
			},
		}},
		Values: map[string]any{
			"region":      nil,
			"replicas":    nil,
			"enabled":     nil,
			"description": nil,
		},
	}
	scope := infra.NewFullInfraScope(infra.InfraScope{}, nil, nil)
	module, err := renderTerraformModule(
		&scope,
		blk,
		"./database",
		func(provider.Provider) (string, string, error) { return "", "", nil },
	)
	require.NoError(t, err)

	data, err := json.Marshal(module)
	require.NoError(t, err)
	assert.JSONEq(t, `{"source":"./database","region":"eu-central-1","replicas":2,"enabled":true}`, string(data))
}

func TestRenderTerraformModulePassesContextField(t *testing.T) {
	t.Parallel()

	blk := domblock.Block{
		Name:  "database",
		Scope: domblock.ScopeLink{Deduplicator: "abc"},
		Template: domblock.BlockTemplate{FormFields: []domblock.Field{
			domblock.ContextField{BaseField: domblock.BaseField{Name: "ctx"}},
		}},
	}
	scope := infra.NewFullInfraScope(infra.InfraScope{}, nil, nil)
	module, err := renderTerraformModule(
		&scope,
		blk,
		"./database",
		func(provider.Provider) (string, string, error) { return "", "", nil },
	)
	require.NoError(t, err)

	data, err := json.Marshal(module)
	require.NoError(t, err)
	assert.JSONEq(t, `{"source":"./database","ctx":{"block_name":"database","deduplicator":"abc"}}`, string(data))
}
