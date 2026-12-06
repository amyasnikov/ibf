package terraform

import (
	"encoding/json"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/hashicorp/terraform-exec/tfexec"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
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

func TestRenderTerraformConfigExportsBlockOutputs(t *testing.T) {
	t.Parallel()

	blk := domblock.Block{ID: 42, Name: "vpc_main"}
	scope := infra.NewFullInfraScope(infra.InfraScope{}, []domblock.Block{blk}, nil)
	cfg, err := renderTerraformConfig(&scope, map[terraformModuleKey]string{
		newTerraformModuleKey(blk.Template.Module): "/modules/vpc",
	})
	require.NoError(t, err)

	assert.Equal(t, map[string]map[string]any{
		"b_42": {"value": "${module.vpc_main}", "sensitive": true},
	}, cfg.Output)
}

func testStateProviders() []provider.Provider {
	aws := provider.ProviderType{Name: "aws", Link: "hashicorp/aws", Version: "6.0.0"}
	return []provider.Provider{
		{ID: 1, Name: "prod", Values: map[string]any{"region": "eu-west-1"}, Type: aws},
		{ID: 2, Name: "dev", Values: map[string]any{}, Type: aws},
	}
}

func TestRenderTerraformConfigRendersStateProvidersWithoutBlocks(t *testing.T) {
	t.Parallel()

	scope := infra.NewFullInfraScope(
		infra.InfraScope{StateProviderIDs: mapset.NewSet[int64](1, 2)},
		nil,
		testStateProviders(),
	)
	cfg, err := renderTerraformConfig(&scope, nil)
	require.NoError(t, err)

	assert.Equal(t, map[string]any{"required_providers": map[string]map[string]string{
		"aws": {"source": "hashicorp/aws", "version": "6.0.0"},
	}}, cfg.Terraform)
	assert.Equal(t, map[string][]map[string]any{"aws": {
		{"alias": "dev"},
		{"alias": "prod", "region": "eu-west-1"},
	}}, cfg.Provider)
	assert.Nil(t, cfg.Module)
}

func TestRenderTerraformConfigDeduplicatesBlockAndStateProviders(t *testing.T) {
	t.Parallel()

	prod := testStateProviders()[0]
	blk := domblock.Block{ID: 42, Name: "vpc_main"}
	scope := infra.NewFullInfraScope(
		infra.InfraScope{DefaultProvider: &prod, StateProviderIDs: mapset.NewSet[int64](1)},
		[]domblock.Block{blk},
		testStateProviders(),
	)
	cfg, err := renderTerraformConfig(&scope, map[terraformModuleKey]string{
		newTerraformModuleKey(blk.Template.Module): "/modules/vpc",
	})
	require.NoError(t, err)

	assert.Equal(t, map[string][]map[string]any{"aws": {{"alias": "prod", "region": "eu-west-1"}}}, cfg.Provider)
}

func TestStateProviderIDs(t *testing.T) {
	t.Parallel()

	scope := infra.NewFullInfraScope(infra.InfraScope{}, nil, testStateProviders())
	state := `{"version":4,"resources":[
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].prod"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].prod"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"]"},
		{"provider":"module.app.provider[\"registry.terraform.io/hashicorp/aws\"].dev"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].unknown"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].dev"}
	]}`
	scope.State = []byte(state)
	ids, err := stateProviderIDs(&scope)
	require.NoError(t, err)
	assert.True(t, mapset.NewSet[int64](1, 2).Equal(ids))

	for _, empty := range []string{"", "{}", "null"} {
		scope.State = []byte(empty)
		ids, err := stateProviderIDs(&scope)
		require.NoError(t, err)
		assert.True(t, ids.IsEmpty())
	}
	scope.State = []byte("{")
	_, err = stateProviderIDs(&scope)
	assert.Error(t, err)
}

func TestHideOutputChanges(t *testing.T) {
	t.Parallel()

	note := "Changes to Outputs:\n  Block outputs will be updated.\n"
	outputChanges := func(changes ...*tfjson.Change) *tfjson.Plan {
		plan := &tfjson.Plan{OutputChanges: map[string]*tfjson.Change{}}
		for i, change := range changes {
			plan.OutputChanges[blockOutputName(int64(i+1))] = change
		}
		return plan
	}
	create := tfjson.Actions{tfjson.ActionCreate}
	update := tfjson.Actions{tfjson.ActionUpdate}
	remove := tfjson.Actions{tfjson.ActionDelete}
	changed := outputChanges(
		&tfjson.Change{Actions: update, Before: map[string]any{"id": "a"}, After: map[string]any{}},
	)
	empty := outputChanges(
		&tfjson.Change{Actions: create, After: map[string]any{}, AfterUnknown: false},
		&tfjson.Change{Actions: remove, Before: map[string]any{}},
	)
	tests := map[string]struct {
		text string
		plan *tfjson.Plan
		want string
	}{
		"middle": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n  ~ b_2 = (sensitive value)\n\n" +
				"You can apply this plan.\n",
			plan: changed,
			want: "Plan: 1 to add.\n\n" + note + "\nYou can apply this plan.\n",
		},
		"end": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n",
			plan: changed,
			want: "Plan: 1 to add.\n\n" + note,
		},
		"multi-line value": {
			text: "Changes to Outputs:\n  ~ b_1 = {\n      - id = \"a\"\n    }\n\nDone.\n",
			plan: changed,
			want: note + "\nDone.\n",
		},
		"unknown value": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n",
			plan: outputChanges(&tfjson.Change{
				Actions: create, After: map[string]any{}, AfterUnknown: map[string]any{"id": true},
			}),
			want: "Plan: 1 to add.\n\n" + note,
		},
		"empty values in middle": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n  - b_2 = (sensitive value)\n\n" +
				"You can apply this plan.\n",
			plan: empty,
			want: "Plan: 1 to add.\n\nYou can apply this plan.\n",
		},
		"empty values at end": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n",
			plan: empty,
			want: "Plan: 1 to add.\n",
		},
		"missing": {
			text: "No changes. Your infrastructure matches the configuration.\n",
			plan: changed,
			want: "No changes. Your infrastructure matches the configuration.\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, hideOutputChanges(tt.text, tt.plan))
		})
	}
}

func TestBlockOutputs(t *testing.T) {
	t.Parallel()

	scope := infra.NewFullInfraScope(infra.InfraScope{}, []domblock.Block{
		{ID: 1, Name: "first"},
		{ID: 2, Name: "second"},
		{ID: 3, Name: "third"},
	}, nil)
	plan := &tfjson.Plan{Config: &tfjson.Config{RootModule: &tfjson.ConfigModule{
		ModuleCalls: map[string]*tfjson.ModuleCall{
			"first": {Module: &tfjson.ConfigModule{Outputs: map[string]*tfjson.ConfigOutput{
				"id":       {},
				"password": {Sensitive: true},
			}}},
		},
	}}}
	raw := map[string]tfexec.OutputMeta{
		"b_1": {Sensitive: true, Value: json.RawMessage(`{"id":"abc","password":"secret","port":12345678901234567}`)},
		"b_2": {Sensitive: true, Value: json.RawMessage(`{"name":"second"}`)},
	}

	t.Run("selected blocks", func(t *testing.T) {
		t.Parallel()
		got, err := blockOutputs(&scope, []int64{1}, plan, raw)
		require.NoError(t, err)
		assert.Equal(t, portsiac.BlockOutputs{
			1: {"id": "abc", "port": json.Number("12345678901234567")},
		}, got)
	})
	t.Run("all blocks skip missing outputs", func(t *testing.T) {
		t.Parallel()
		got, err := blockOutputs(&scope, nil, plan, raw)
		require.NoError(t, err)
		assert.Equal(t, portsiac.BlockOutputs{
			1: {"id": "abc", "port": json.Number("12345678901234567")},
			2: {"name": "second"},
		}, got)
	})
	t.Run("unknown block", func(t *testing.T) {
		t.Parallel()
		_, err := blockOutputs(&scope, []int64{99}, plan, raw)
		require.Error(t, err)
	})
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

func TestProviderConfigMergesDefaultsAndOverrides(t *testing.T) {
	t.Parallel()

	defaults := map[string]any{"region": "eu-central-1", "endpoint": "shared"}
	local := map[string]any{"region": "us-east-1"}
	config, err := providerConfig(provider.Provider{
		Name: "prod", Values: local, Type: provider.ProviderType{DefaultValues: defaults},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"alias": "prod", "region": "us-east-1", "endpoint": "shared",
	}, config)
	assert.Equal(t, map[string]any{"region": "eu-central-1", "endpoint": "shared"}, defaults)
	assert.Equal(t, map[string]any{"region": "us-east-1"}, local)
}
