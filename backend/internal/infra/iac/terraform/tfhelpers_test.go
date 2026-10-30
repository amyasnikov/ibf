package terraform

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-exec/tfexec"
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

func TestHideOutputChanges(t *testing.T) {
	t.Parallel()

	note := "Changes to Outputs:\n  Block outputs will be updated.\n"
	tests := map[string]struct {
		text string
		want string
	}{
		"middle": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n  ~ b_2 = (sensitive value)\n\n" +
				"You can apply this plan.\n",
			want: "Plan: 1 to add.\n\n" + note + "\nYou can apply this plan.\n",
		},
		"end": {
			text: "Plan: 1 to add.\n\nChanges to Outputs:\n  + b_1 = (sensitive value)\n",
			want: "Plan: 1 to add.\n\n" + note,
		},
		"multi-line value": {
			text: "Changes to Outputs:\n  ~ b_1 = {\n      - id = \"a\"\n    }\n\nDone.\n",
			want: note + "\nDone.\n",
		},
		"missing": {
			text: "No changes. Your infrastructure matches the configuration.\n",
			want: "No changes. Your infrastructure matches the configuration.\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, hideOutputChanges(tt.text))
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

func TestRenderTerraformConfigRetainsStateProviders(t *testing.T) {
	t.Parallel()
	pt := provider.ProviderType{Name: "aws", Link: "hashicorp/aws", Version: "1.2.3"}
	current := provider.Provider{ID: 1, Name: "current", Type: pt, Values: json.RawMessage(`{"region":"eu-west-1"}`)}
	previous := provider.Provider{ID: 2, Name: "previous", Type: pt, Values: json.RawMessage(`{"region":"us-east-1"}`)}
	unused := provider.Provider{ID: 3, Name: "unused", Type: pt, Values: json.RawMessage(`invalid`)}
	state := json.RawMessage(`{"version":4,"resources":[
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].current"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].previous"},
		{"provider":"provider[\"registry.terraform.io/hashicorp/aws\"].previous"}
	]}`)
	for _, withBlock := range []bool{true, false} {
		t.Run(fmt.Sprint("with block: ", withBlock), func(t *testing.T) {
			var blocks []domblock.Block
			if withBlock {
				blocks = []domblock.Block{{ID: 1, Name: "current"}}
			}
			scope := infra.NewFullInfraScope(infra.InfraScope{State: state, DefaultProvider: &current},
				blocks, []provider.Provider{current, previous, unused})
			cfg, err := renderTerraformConfig(&scope, map[terraformModuleKey]string{{}: "/modules/test"})
			require.NoError(t, err)
			assert.Equal(t, []map[string]any{
				{"alias": "current", "region": "eu-west-1"},
				{"alias": "previous", "region": "us-east-1"},
			}, cfg.Provider["aws"])
			assert.Equal(t, map[string]any{"required_providers": map[string]map[string]string{
				"aws": {"source": "hashicorp/aws", "version": "1.2.3"},
			}}, cfg.Terraform)
			assert.Len(t, cfg.Module, len(blocks))
			scope.State = json.RawMessage(`{"version":4,"resources":[]}`)
			cfg, err = renderTerraformConfig(&scope, map[terraformModuleKey]string{{}: "/modules/test"})
			require.NoError(t, err)
			assert.Len(t, cfg.Provider["aws"], len(blocks))
		})
	}
}

func TestRenderTerraformConfigRejectsUnavailableStateProviders(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ state, error string }{
		{`invalid`, "read state providers"},
		{`{"resources":[{"provider":"provider[\"example.com/custom/test\"].deleted"}]}`,
			`state provider configurations not found in infrastructure: provider["example.com/custom/test"].deleted`},
	} {
		scope := infra.NewFullInfraScope(infra.InfraScope{State: json.RawMessage(test.state)}, nil, nil)
		_, err := renderTerraformConfig(&scope, nil)
		assert.ErrorContains(t, err, test.error)
	}
}

func TestTerraformProviderAddress(t *testing.T) {
	t.Parallel()
	for source, address := range map[string]string{
		"aws":                                 "registry.terraform.io/hashicorp/aws",
		"hashicorp/aws":                       "registry.terraform.io/hashicorp/aws",
		"registry.terraform.io/hashicorp/aws": "registry.terraform.io/hashicorp/aws",
		"terraform.io/builtin/terraform":      "terraform.io/builtin/terraform",
	} {
		p := provider.Provider{Name: "main", Type: provider.ProviderType{Link: source}}
		assert.Equal(t, fmt.Sprintf("provider[%q].main", address), terraformProviderAddress(p))
	}
}
