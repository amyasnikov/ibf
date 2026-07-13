//go:build integration

package iac

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	dominfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/infra/iac"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

func TestFillProviderSchema_TLS(t *testing.T) {
	tfPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform binary not found in PATH")
	}

	cacheDir, err := os.MkdirTemp("", "iacinator-tf-cache-*")
	require.NoError(t, err)
	defer os.RemoveAll(cacheDir)

	adapter, err := iac.NewTerraformAdapter(tfPath, map[string]string{"TF_PLUGIN_CACHE_DIR": cacheDir}, nil)
	require.NoError(t, err)

	pt := &provider.ProviderType{
		Name:    "tls",
		Link:    "hashicorp/tls",
		Version: "4.0.6",
	}

	ctx := context.Background()
	require.NoError(t, adapter.FillProviderSchema(ctx, pt))

	require.False(t, pt.Schema.IsEmpty())

	t.Run("provider config schema has proxy block", func(t *testing.T) {
		require.NotNil(t, pt.Schema.Provider)

		var schema map[string]any
		require.NoError(t, json.Unmarshal(pt.Schema.Provider, &schema))

		assert.Equal(t, "object", schema["type"])
		assert.Equal(t, false, schema["additionalProperties"])

		props, ok := schema["properties"].(map[string]any)
		require.True(t, ok)

		proxy, ok := props["proxy"].(map[string]any)
		require.True(t, ok, "proxy nested block must be converted to a property")
		assert.Equal(t, "array", proxy["type"], "proxy is a list block")

		items, ok := proxy["items"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "object", items["type"])

		proxyProps, ok := items["properties"].(map[string]any)
		require.True(t, ok)
		for _, attr := range []string{"url", "username", "password", "from_env"} {
			assert.Contains(t, proxyProps, attr)
		}
	})

	t.Run("tls_private_key resource schema", func(t *testing.T) {
		raw, ok := pt.Schema.Resources["tls_private_key"]
		require.True(t, ok, "tls_private_key resource must be present")

		var schema map[string]any
		require.NoError(t, json.Unmarshal(raw, &schema))

		assert.Equal(t, "object", schema["type"])
		assert.Equal(t, false, schema["additionalProperties"])

		props, ok := schema["properties"].(map[string]any)
		require.True(t, ok)

		algo, ok := props["algorithm"].(map[string]any)
		require.True(t, ok, "algorithm property must exist")
		assert.Equal(t, "string", algo["type"])

		_, hasRSABits := props["rsa_bits"]
		assert.True(t, hasRSABits, "rsa_bits property must exist")

		_, hasPrivateKeyPEM := props["private_key_pem"]
		assert.True(t, hasPrivateKeyPEM, "computed attribute private_key_pem must be present")

		required, ok := schema["required"].([]any)
		require.True(t, ok)
		assert.Contains(t, required, "algorithm")
		assert.NotContains(t, required, "rsa_bits", "optional attribute must not be required")
		assert.NotContains(t, required, "private_key_pem", "computed-only attribute must not be required")
	})
}

func TestIaCAdapterFactoryCreatesTerraformAdapter(t *testing.T) {
	tfPath := requireTerraform(t)
	expected := errors.New("write down failed")
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	factory := iac.NewIaCAdapterFactory(
		func(_ context.Context, source datasource.GenericDataSource, dsPath string) (string, error) {
			assert.Equal(t, moduleSource, source)
			assert.Equal(t, "network", dsPath)
			return "", expected
		},
	)
	tenant := tenantWithModule(moduleSource)

	err := factory.WithAdapter(
		dominfra.Infra{Type: dominfra.InfraTypeTerraform, Executable: tfPath},
		func(adapter portsiac.IaCAdapter) error {
			_, err := adapter.GetDiff(context.Background(), &tenant, nil)
			return err
		},
	)

	assert.ErrorIs(t, err, expected)
	assert.Empty(t, tenant.State)
}

func TestIaCAdapterFactoryRejectsUnsupportedInfra(t *testing.T) {
	factory := iac.NewIaCAdapterFactory(nil)
	called := false

	err := factory.WithAdapter(
		dominfra.Infra{Type: "pulumi"},
		func(portsiac.IaCAdapter) error {
			called = true
			return nil
		},
	)

	assert.ErrorContains(t, err, `unsupported iac adapter "pulumi"`)
	assert.False(t, called)
}

func TestTerraformAdapterApplyAndDiff_BuiltinProvider(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleRoot := t.TempDir()
	writeAliasedTerraformDataModule(t, filepath.Join(moduleRoot, "aliased"))
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "simple"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	materialized := map[string]int{}
	adapter, err := iac.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, materialized),
	)
	require.NoError(t, err)

	pt := builtinProviderType()
	mainProvider := terraformProvider(10, "main-provider", pt)
	eastProvider := terraformProvider(11, "east-provider", pt)
	westProvider := terraformProvider(12, "west-provider", pt)
	unaliasedProvider := terraformProvider(13, "unaliased-provider", pt)

	tenant := dominfra.NewFullInfraTenant(
		dominfra.InfraTenant{
			ID:              1,
			Name:            "prod",
			DefaultProvider: &mainProvider,
		},
		[]domblock.Block{
			{
				ID:   1,
				Name: "aliased_block",
				Template: domblock.BlockTemplate{
					Module: domblock.IaCModule{Path: "aliased", Source: moduleSource},
					FormFields: []domblock.Field{
						domblock.StringField{BaseField: domblock.BaseField{Name: "name"}},
						domblock.ProviderField{
							BaseField:      domblock.BaseField{Name: "east_provider"},
							ProviderTypeID: pt.ID,
							ProviderAlias:  "east",
						},
						domblock.ProviderField{
							BaseField:      domblock.BaseField{Name: "west_provider"},
							ProviderTypeID: pt.ID,
							ProviderAlias:  "west",
						},
					},
				},
				Values: map[string]any{
					"name":          "aliased",
					"east_provider": json.Number("11"),
					"west_provider": json.Number("12"),
				},
			},
			{
				ID:   2,
				Name: "empty_alias_block",
				Template: domblock.BlockTemplate{
					Module: domblock.IaCModule{Path: "simple", Source: moduleSource},
					FormFields: []domblock.Field{
						domblock.StringField{BaseField: domblock.BaseField{Name: "name"}},
						domblock.ProviderField{
							BaseField:      domblock.BaseField{Name: "terraform_provider"},
							ProviderTypeID: pt.ID,
						},
					},
				},
				Values: map[string]any{
					"name":               "empty-alias",
					"terraform_provider": json.Number("13"),
				},
			},
			{
				ID:   3,
				Name: "default_provider_block",
				Template: domblock.BlockTemplate{
					Module: domblock.IaCModule{Path: "simple", Source: moduleSource},
					FormFields: []domblock.Field{
						domblock.StringField{BaseField: domblock.BaseField{Name: "name"}},
					},
				},
				Values: map[string]any{"name": "default-provider"},
			},
		},
		[]provider.Provider{eastProvider, westProvider, unaliasedProvider},
	)

	ctx := context.Background()
	diff, err := adapter.GetDiff(ctx, &tenant, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"aliased": 1, "simple": 1}, materialized)
	assert.Contains(t, diff.Text, "Plan: 4 to add")
	assert.Contains(t, diff.Text, "module.aliased_block.terraform_data.east")
	assert.Contains(t, diff.Text, "module.empty_alias_block.terraform_data.item")
	assert.Contains(t, diff.Text, "module.default_provider_block.terraform_data.item")
	assert.True(t, diff.DirtyBlocks.Equal(mapset.NewSet[int64](1, 2, 3)))

	require.NoError(t, adapter.Apply(ctx, &tenant, nil))
	require.NotEmpty(t, tenant.State)
	require.True(t, json.Valid(tenant.State))

	diff, err = adapter.GetDiff(ctx, &tenant, nil)
	require.NoError(t, err)
	assert.Contains(t, diff.Text, "No changes")
	assert.Zero(t, diff.DirtyBlocks.Cardinality())
}

func TestTerraformAdapterGetDiffUpdatesTenantState(t *testing.T) {
	tfPath := requireTerraform(t)
	adapter, err := iac.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			t.Fatal("materializer called for tenant without blocks")
			return "", nil
		},
	)
	require.NoError(t, err)

	initialState := json.RawMessage(
		`{"version":4,"terraform_version":"1.6.0","serial":1,"lineage":"00000000-0000-0000-0000-000000000000","outputs":{},"resources":[],"check_results":null}`,
	)
	tenant := dominfra.NewFullInfraTenant(
		dominfra.InfraTenant{
			ID:    1,
			Name:  "prod",
			State: initialState,
		},
		nil,
		nil,
	)

	diff, err := adapter.GetDiff(context.Background(), &tenant, nil)
	require.NoError(t, err)

	assert.Contains(t, diff.Text, "No changes")
	assert.Zero(t, diff.DirtyBlocks.Cardinality())
	assert.NotEqual(t, string(initialState), string(tenant.State))
	require.True(t, json.Valid(tenant.State))
}

func TestTerraformAdapterPropagatesMaterializerError(t *testing.T) {
	tfPath := requireTerraform(t)
	expected := errors.New("write down failed")
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := iac.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			return "", expected
		},
	)
	require.NoError(t, err)
	tenant := tenantWithModule(moduleSource)

	_, err = adapter.GetDiff(context.Background(), &tenant, nil)

	assert.ErrorIs(t, err, expected)
	assert.Empty(t, tenant.State)
}

func TestTerraformAdapterRejectsRelativeMaterializedPath(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := iac.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			return "relative/module", nil
		},
	)
	require.NoError(t, err)
	tenant := tenantWithModule(moduleSource)

	_, err = adapter.GetDiff(context.Background(), &tenant, nil)

	assert.ErrorContains(t, err, "is not absolute")
	assert.Empty(t, tenant.State)
}

func TestTerraformAdapterTargetedApplyDoesNotChangeUnselectedBlocks(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleRoot := t.TempDir()
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "first"))
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "second"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	materialized := map[string]int{}
	adapter, err := iac.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, materialized),
	)
	require.NoError(t, err)

	pt := builtinProviderType()
	mainProvider := terraformProvider(10, "main-provider", pt)
	initial := fullTenantWithSimpleBlocks(
		moduleSource,
		mainProvider,
		[]namedValue{{name: "first"}, {name: "second"}},
		nil,
	)

	ctx := context.Background()
	require.NoError(t, adapter.Apply(ctx, &initial, nil))
	require.NotEmpty(t, initial.State)

	clear(materialized)
	changed := fullTenantWithSimpleBlocks(
		moduleSource,
		mainProvider,
		[]namedValue{{name: "first"}, {name: "second", input: "second-changed"}},
		initial.State,
	)
	targetedDiff, err := adapter.GetDiff(ctx, &changed, []int64{1})
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"first": 1, "second": 1}, materialized)
	assert.Contains(t, targetedDiff.Text, "No changes")
	assert.NotContains(t, targetedDiff.Text, "module.second")
	assert.Zero(t, targetedDiff.DirtyBlocks.Cardinality())

	clear(materialized)
	require.NoError(t, adapter.Apply(ctx, &changed, []int64{1}))
	assert.Equal(t, map[string]int{"first": 1, "second": 1}, materialized)

	fullDiff, err := adapter.GetDiff(ctx, &changed, nil)
	require.NoError(t, err)
	assert.Contains(t, fullDiff.Text, "module.second.terraform_data.item")
	assert.NotContains(t, fullDiff.Text, "\n  - destroy")
	assert.True(t, fullDiff.DirtyBlocks.Equal(mapset.NewSet[int64](2)))
}

type namedValue struct {
	name  string
	input string
}

func requireTerraform(t *testing.T) string {
	t.Helper()
	tfPath, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform binary not found in PATH")
	}
	return tfPath
}

func builtinProviderType() provider.ProviderType {
	return provider.ProviderType{
		ID:   1,
		Name: "terraform",
		Link: "terraform.io/builtin/terraform",
	}
}

func terraformProvider(id int64, name string, pt provider.ProviderType) provider.Provider {
	return provider.Provider{
		ID:     id,
		Name:   name,
		Type:   pt,
		Values: json.RawMessage(`{}`),
	}
}

func fullTenantWithSimpleBlocks(
	moduleSource datasource.GenericDataSource,
	defaultProvider provider.Provider,
	values []namedValue,
	state json.RawMessage,
) dominfra.FullInfraTenant {
	blocks := make([]domblock.Block, 0, len(values))
	for i, value := range values {
		id := int64(i + 1)
		input := value.input
		if input == "" {
			input = value.name
		}
		blocks = append(blocks, domblock.Block{
			ID:   id,
			Name: value.name,
			Template: domblock.BlockTemplate{
				Module: domblock.IaCModule{Path: value.name, Source: moduleSource},
				FormFields: []domblock.Field{
					domblock.StringField{BaseField: domblock.BaseField{Name: "name"}},
				},
			},
			Values: map[string]any{"name": input},
		})
	}
	return dominfra.NewFullInfraTenant(
		dominfra.InfraTenant{
			ID:              1,
			Name:            "prod",
			State:           state,
			DefaultProvider: &defaultProvider,
		},
		blocks,
		nil,
	)
}

func tenantWithModule(source datasource.GenericDataSource) dominfra.FullInfraTenant {
	return dominfra.NewFullInfraTenant(
		dominfra.InfraTenant{ID: 1, Name: "prod"},
		[]domblock.Block{{
			ID:   1,
			Name: "network",
			Template: domblock.BlockTemplate{
				Module: domblock.IaCModule{Path: "network", Source: source},
			},
		}},
		nil,
	)
}

func recordingFileMaterializer(
	t *testing.T,
	wantSource datasource.GenericDataSource,
	moduleRoot string,
	materialized map[string]int,
) iac.FileMaterializer {
	t.Helper()
	return func(_ context.Context, source datasource.GenericDataSource, dsPath string) (string, error) {
		assert.Equal(t, wantSource, source)
		materialized[dsPath]++
		return filepath.Join(moduleRoot, dsPath), nil
	}
}

func writeSimpleTerraformDataModule(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    terraform = {
      source = "terraform.io/builtin/terraform"
    }
  }
}

variable "name" {
  type = string
}

resource "terraform_data" "item" {
  input = var.name
}

output "id" {
  value = terraform_data.item.id
}
`), 0o600))
}

func writeAliasedTerraformDataModule(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    terraform = {
      source = "terraform.io/builtin/terraform"
      configuration_aliases = [
        terraform.east,
        terraform.west,
      ]
    }
  }
}

variable "name" {
  type = string
}

resource "terraform_data" "east" {
  provider = terraform.east
  input    = var.name
}

resource "terraform_data" "west" {
  provider = terraform.west
  input    = var.name
}

output "id" {
  value = terraform_data.east.id
}
`), 0o600))
}
