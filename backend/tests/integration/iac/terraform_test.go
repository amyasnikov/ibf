//go:build integration

package iac

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/hashicorp/terraform-exec/tfexec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/datasource"
	dominfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/provider"
	tf "github.com/amyasnikov/ibf/internal/infra/iac/terraform"
	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
)

func TestTerraformExecVersionWithOpenTofu(t *testing.T) {
	tofuPath, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("tofu binary not found in PATH")
	}

	tofu, err := tfexec.NewTerraform(t.TempDir(), tofuPath)
	require.NoError(t, err)
	version, _, err := tofu.Version(context.Background(), false)
	require.NoError(t, err)
	assert.NotNil(t, version)
}

func TestTerraformAdapterDiffWithOpenTofu(t *testing.T) {
	tofuPath, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("tofu binary not found in PATH")
	}

	moduleRoot := t.TempDir()
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "simple"))
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tofuPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, map[string]int{}),
	)
	require.NoError(t, err)
	scope := fullScopeWithSimpleBlocks(
		moduleSource,
		terraformProvider(10, "main-provider", builtinProviderType()),
		[]namedValue{{name: "simple"}},
		nil,
	)

	diff, err := adapter.GetDiff(context.Background(), &scope, nil)
	require.NoError(t, err)
	assert.True(t, diff.HasDiff)
	assert.Contains(t, diff.Text, "OpenTofu will perform the following actions")
	assert.Contains(t, diff.Text, "Plan: 1 to add")
}

func TestFillProviderSchema_TLS(t *testing.T) {
	forEachTerraformCompatibleExecutable(t, func(t *testing.T, _ dominfra.InfraType, tfPath string) {
		testFillProviderSchemaTLS(t, tfPath)
	})
}

func testFillProviderSchemaTLS(t *testing.T, tfPath string) {
	cacheDir, err := os.MkdirTemp("", "ibf-tf-cache-*")
	require.NoError(t, err)
	defer os.RemoveAll(cacheDir)

	adapter, err := tf.NewTerraformAdapter(tfPath, map[string]string{"TF_PLUGIN_CACHE_DIR": cacheDir}, nil)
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
}

func TestIaCAdapterFactoryCreatesTerraformAdapter(t *testing.T) {
	forEachTerraformCompatibleExecutable(t, func(t *testing.T, infraType dominfra.InfraType, tfPath string) {
		expected := errors.New("write down failed")
		moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
		factory := tf.NewIaCAdapterFactory(
			func(_ context.Context, source datasource.GenericDataSource, dsPath string) (string, error) {
				assert.Equal(t, moduleSource, source)
				assert.Equal(t, "network", dsPath)
				return "", expected
			},
		)
		scope := scopeWithModule(moduleSource)

		err := factory.WithAdapter(
			dominfra.Infra{Type: infraType, Executable: tfPath},
			func(adapter portsiac.IaCAdapter) error {
				_, err := adapter.GetDiff(context.Background(), &scope, nil)
				return err
			},
		)

		assert.ErrorIs(t, err, expected)
		assert.Empty(t, scope.State)
	})
}

func TestIaCAdapterFactoryRejectsUnsupportedInfra(t *testing.T) {
	factory := tf.NewIaCAdapterFactory(nil)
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
	forEachTerraformCompatibleExecutable(t, func(t *testing.T, _ dominfra.InfraType, tfPath string) {
		testTerraformAdapterApplyAndDiffBuiltinProvider(t, tfPath)
	})
}

func testTerraformAdapterApplyAndDiffBuiltinProvider(t *testing.T, tfPath string) {
	moduleRoot := t.TempDir()
	writeAliasedTerraformDataModule(t, filepath.Join(moduleRoot, "aliased"))
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "simple"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	materialized := map[string]int{}
	adapter, err := tf.NewTerraformAdapter(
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

	scope := dominfra.NewFullInfraScope(
		dominfra.InfraScope{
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
						domblock.StringField{
							BaseField: domblock.BaseField{Name: "name", Mode: domblock.FieldModeOptional},
						},
						domblock.ProviderField{
							BaseField:      domblock.BaseField{Name: "east_provider", Mode: domblock.FieldModeOptional},
							ProviderTypeID: pt.ID,
							ProviderAlias:  "east",
						},
						domblock.ProviderField{
							BaseField:      domblock.BaseField{Name: "west_provider", Mode: domblock.FieldModeOptional},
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
						domblock.StringField{
							BaseField: domblock.BaseField{Name: "name", Mode: domblock.FieldModeOptional},
						},
						domblock.ProviderField{
							BaseField: domblock.BaseField{
								Name: "terraform_provider",
								Mode: domblock.FieldModeOptional,
							},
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
						domblock.StringField{
							BaseField: domblock.BaseField{Name: "name", Mode: domblock.FieldModeOptional},
						},
					},
				},
				Values: map[string]any{"name": "default-provider"},
			},
		},
		[]provider.Provider{eastProvider, westProvider, unaliasedProvider},
	)

	ctx := context.Background()
	diff, err := adapter.GetDiff(ctx, &scope, nil)
	require.NoError(t, err)
	assert.Equal(t, portsiac.DiffFormatTFPlan, diff.Format)
	assert.True(t, diff.HasDiff)
	assert.Equal(t, map[string]int{"aliased": 1, "simple": 1}, materialized)
	assert.Contains(t, diff.Text, "Plan: 4 to add")
	assert.Contains(t, diff.Text, "module.aliased_block.terraform_data.east")
	assert.Contains(t, diff.Text, "module.empty_alias_block.terraform_data.item")
	assert.Contains(t, diff.Text, "module.default_provider_block.terraform_data.item")
	assert.True(t, diff.DirtyBlocks.Equal(mapset.NewSet[int64](1, 2, 3)))

	resources, err := adapter.GetImportResources(ctx, &scope, nil)
	require.NoError(t, err)
	assert.Equal(t, []portsiac.ResourceRef{
		{Block: "aliased_block", Resource: "module.aliased_block.terraform_data.east"},
		{Block: "aliased_block", Resource: "module.aliased_block.terraform_data.west"},
		{Block: "default_provider_block", Resource: "module.default_provider_block.terraform_data.item"},
		{Block: "empty_alias_block", Resource: "module.empty_alias_block.terraform_data.item"},
	}, resources)

	require.NoError(t, adapter.Apply(ctx, &scope, nil))
	require.NotEmpty(t, scope.State)
	require.True(t, json.Valid(scope.State))

	diff, err = adapter.GetDiff(ctx, &scope, nil)
	require.NoError(t, err)
	assert.False(t, diff.HasDiff)
	assert.Contains(t, diff.Text, "No changes")
	assert.Zero(t, diff.DirtyBlocks.Cardinality())
}

func TestTerraformAdapterImportContinuesAfterFailure(t *testing.T) {
	forEachTerraformCompatibleExecutable(t, func(t *testing.T, _ dominfra.InfraType, tfPath string) {
		testTerraformAdapterImportContinuesAfterFailure(t, tfPath)
	})
}

func testTerraformAdapterImportContinuesAfterFailure(t *testing.T, tfPath string) {
	moduleRoot := t.TempDir()
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "simple"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, map[string]int{}),
	)
	require.NoError(t, err)
	scope := fullScopeWithSimpleBlocks(
		moduleSource,
		terraformProvider(10, "main-provider", builtinProviderType()),
		[]namedValue{{name: "simple"}},
		nil,
	)

	results, err := adapter.Import(context.Background(), &scope, []portsiac.ImportResource{
		{Name: "module.simple.terraform_data.missing", ID: "missing"},
		{Name: "module.simple.terraform_data.item", ID: "imported-id"},
	})

	require.NoError(t, err)
	require.Len(t, results, 2)
	assert.Error(t, results[0].Err)
	assert.NoError(t, results[1].Err)
	assert.NotEmpty(t, results[0].Output)
	assert.NotEmpty(t, results[1].Output)
	assert.Contains(t, string(scope.State), "imported-id")
}

func TestTerraformAdapterGetDiffUpdatesScopeState(t *testing.T) {
	tfPath := requireTerraform(t)
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			t.Fatal("materializer called for scope without blocks")
			return "", nil
		},
	)
	require.NoError(t, err)

	initialState := json.RawMessage(
		`{"version":4,"terraform_version":"1.6.0","serial":1,"lineage":"00000000-0000-0000-0000-000000000000","outputs":{},"resources":[],"check_results":null}`,
	)
	scope := dominfra.NewFullInfraScope(
		dominfra.InfraScope{
			ID:    1,
			Name:  "prod",
			State: initialState,
		},
		nil,
		nil,
	)

	diff, err := adapter.GetDiff(context.Background(), &scope, nil)
	require.NoError(t, err)

	assert.Equal(t, portsiac.DiffFormatTFPlan, diff.Format)
	assert.False(t, diff.HasDiff)
	assert.Contains(t, diff.Text, "No changes")
	assert.Zero(t, diff.DirtyBlocks.Cardinality())
	assert.NotEqual(t, string(initialState), string(scope.State))
	require.True(t, json.Valid(scope.State))
}

func TestTerraformAdapterKeepsStateProvidersConfiguredWithoutBlocks(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleRoot := t.TempDir()
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "simple"))
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, map[string]int{}),
	)
	require.NoError(t, err)
	mainProvider := terraformProvider(10, "main-provider", builtinProviderType())
	applied := fullScopeWithSimpleBlocks(moduleSource, mainProvider, []namedValue{{name: "simple"}}, nil)
	applied = dominfra.NewFullInfraScope(applied.InfraScope, slices.Collect(applied.GetBlocks()),
		[]provider.Provider{mainProvider})

	ctx := context.Background()
	require.NoError(t, adapter.Apply(ctx, &applied, nil))
	require.True(t, mapset.NewSet[int64](10).Equal(applied.StateProviderIDs))

	// all blocks are deleted: the provider is not used by any block, but the state still has its resource
	withoutProvider := dominfra.NewFullInfraScope(
		dominfra.InfraScope{ID: 1, Name: "prod", State: applied.State},
		nil,
		[]provider.Provider{mainProvider},
	)
	_, err = adapter.GetDiff(ctx, &withoutProvider, nil)
	require.Error(t, err, "terraform needs the provider of resources in state")

	orphaned := dominfra.NewFullInfraScope(
		dominfra.InfraScope{ID: 1, Name: "prod", State: applied.State, StateProviderIDs: applied.StateProviderIDs},
		nil,
		[]provider.Provider{mainProvider},
	)
	diff, err := adapter.GetDiff(ctx, &orphaned, nil)
	require.NoError(t, err)
	assert.True(t, diff.HasDiff)
	assert.Contains(t, diff.Text, "1 to destroy")

	require.NoError(t, adapter.Apply(ctx, &orphaned, nil))
	assert.True(t, orphaned.StateProviderIDs.IsEmpty())
}

func TestTerraformAdapterPropagatesMaterializerError(t *testing.T) {
	tfPath := requireTerraform(t)
	expected := errors.New("write down failed")
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			return "", expected
		},
	)
	require.NoError(t, err)
	scope := scopeWithModule(moduleSource)

	_, err = adapter.GetDiff(context.Background(), &scope, nil)

	assert.ErrorIs(t, err, expected)
	assert.Empty(t, scope.State)
}

func TestTerraformAdapterRejectsRelativeMaterializedPath(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		func(context.Context, datasource.GenericDataSource, string) (string, error) {
			return "relative/module", nil
		},
	)
	require.NoError(t, err)
	scope := scopeWithModule(moduleSource)

	_, err = adapter.GetDiff(context.Background(), &scope, nil)

	assert.ErrorContains(t, err, "is not absolute")
	assert.Empty(t, scope.State)
}

func TestTerraformAdapterTargetedApplyDoesNotChangeUnselectedBlocks(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleRoot := t.TempDir()
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "first"))
	writeSimpleTerraformDataModule(t, filepath.Join(moduleRoot, "second"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	materialized := map[string]int{}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, materialized),
	)
	require.NoError(t, err)

	pt := builtinProviderType()
	mainProvider := terraformProvider(10, "main-provider", pt)
	initial := fullScopeWithSimpleBlocks(
		moduleSource,
		mainProvider,
		[]namedValue{{name: "first"}, {name: "second"}},
		nil,
	)

	ctx := context.Background()
	require.NoError(t, adapter.Apply(ctx, &initial, nil))
	require.NotEmpty(t, initial.State)

	clear(materialized)
	changed := fullScopeWithSimpleBlocks(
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

func TestTerraformAdapterApplyVerifiedReturnsBlockOutputs(t *testing.T) {
	forEachTerraformCompatibleExecutable(t, func(t *testing.T, _ dominfra.InfraType, tfPath string) {
		testTerraformAdapterApplyVerifiedReturnsBlockOutputs(t, tfPath)
	})
}

func testTerraformAdapterApplyVerifiedReturnsBlockOutputs(t *testing.T, tfPath string) {
	moduleRoot := t.TempDir()
	writeOutputsTerraformModule(t, filepath.Join(moduleRoot, "first"))
	writeOutputsTerraformModule(t, filepath.Join(moduleRoot, "second"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, map[string]int{}),
	)
	require.NoError(t, err)
	mainProvider := terraformProvider(10, "main-provider", builtinProviderType())
	ctx := context.Background()

	initial := fullScopeWithSimpleBlocks(
		moduleSource,
		mainProvider,
		[]namedValue{{name: "first"}, {name: "second"}},
		nil,
	)
	diff, err := adapter.GetDiff(ctx, &initial, nil)
	require.NoError(t, err)
	assert.Contains(t, diff.Text, "Block outputs will be updated.")
	assert.NotContains(t, diff.Text, "b_1 =")

	outputs, err := adapter.ApplyVerified(ctx, &initial, nil, diff.Digest)
	require.NoError(t, err)
	require.Len(t, outputs, 2)
	assert.Equal(t, "first", outputs[1]["name"])
	assert.NotEmpty(t, outputs[1]["id"])
	assert.NotContains(t, outputs[1], "secret")
	assert.Equal(t, "second", outputs[2]["name"])

	changed := fullScopeWithSimpleBlocks(
		moduleSource,
		mainProvider,
		[]namedValue{{name: "first"}, {name: "second", input: "second-changed"}},
		initial.State,
	)
	diff, err = adapter.GetDiff(ctx, &changed, []int64{2})
	require.NoError(t, err)
	outputs, err = adapter.ApplyVerified(ctx, &changed, []int64{2}, diff.Digest)
	require.NoError(t, err)
	require.Len(t, outputs, 1)
	assert.Equal(t, "second-changed", outputs[2]["name"])

	diff, err = adapter.GetDiff(ctx, &changed, nil)
	require.NoError(t, err)
	assert.False(t, diff.HasDiff)
	assert.Contains(t, diff.Text, "No changes")
}

func TestTerraformAdapterPassesContextToModule(t *testing.T) {
	tfPath := requireTerraform(t)
	moduleRoot := t.TempDir()
	writeContextTerraformModule(t, filepath.Join(moduleRoot, "context"))

	moduleSource := datasource.GenericDataSource{ID: 1, Name: "modules"}
	adapter, err := tf.NewTerraformAdapter(
		tfPath,
		nil,
		recordingFileMaterializer(t, moduleSource, moduleRoot, map[string]int{}),
	)
	require.NoError(t, err)

	mainProvider := terraformProvider(10, "main-provider", builtinProviderType())
	ctxTemplate := domblock.BlockTemplate{
		Module: domblock.IaCModule{Path: "context", Source: moduleSource},
		FormFields: []domblock.Field{
			domblock.ContextField{BaseField: domblock.BaseField{Name: "ctx"}},
		},
	}
	scopeLink := domblock.ScopeLink{ID: 1, Name: "prod", Deduplicator: "prd_"}
	scope := dominfra.NewFullInfraScope(
		dominfra.InfraScope{ID: 1, Name: "prod", Deduplicator: "prd_", DefaultProvider: &mainProvider},
		[]domblock.Block{
			{ID: 1, Name: "database", Scope: scopeLink, Template: ctxTemplate},
			{ID: 2, Name: "cache", Scope: scopeLink, Template: ctxTemplate},
		},
		nil,
	)

	require.NoError(t, adapter.Apply(context.Background(), &scope, nil))

	assert.Equal(t, map[string]map[string]string{
		"module.cache.terraform_data.item":    {"block_name": "cache", "deduplicator": "prd_"},
		"module.database.terraform_data.item": {"block_name": "database", "deduplicator": "prd_"},
	}, terraformDataInputs(t, scope.State))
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

func forEachTerraformCompatibleExecutable(
	t *testing.T,
	testFn func(t *testing.T, infraType dominfra.InfraType, executable string),
) {
	t.Helper()
	for _, tc := range []struct {
		name      string
		binary    string
		infraType dominfra.InfraType
	}{
		{name: "terraform", binary: "terraform", infraType: dominfra.InfraTypeTerraform},
		{name: "opentofu", binary: "tofu", infraType: dominfra.InfraTypeOpenTofu},
	} {
		t.Run(tc.name, func(t *testing.T) {
			executable, err := exec.LookPath(tc.binary)
			if err != nil {
				t.Skipf("%s binary not found in PATH", tc.binary)
			}
			testFn(t, tc.infraType, executable)
		})
	}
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

func fullScopeWithSimpleBlocks(
	moduleSource datasource.GenericDataSource,
	defaultProvider provider.Provider,
	values []namedValue,
	state json.RawMessage,
) dominfra.FullInfraScope {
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
					domblock.StringField{BaseField: domblock.BaseField{Name: "name", Mode: domblock.FieldModeOptional}},
				},
			},
			Values: map[string]any{"name": input},
		})
	}
	return dominfra.NewFullInfraScope(
		dominfra.InfraScope{
			ID:              1,
			Name:            "prod",
			State:           state,
			DefaultProvider: &defaultProvider,
		},
		blocks,
		nil,
	)
}

func scopeWithModule(source datasource.GenericDataSource) dominfra.FullInfraScope {
	return dominfra.NewFullInfraScope(
		dominfra.InfraScope{ID: 1, Name: "prod"},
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
) tf.FileMaterializer {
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

func writeOutputsTerraformModule(t *testing.T, dir string) {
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

output "name" {
  value = terraform_data.item.output
}

output "secret" {
  value     = "secret-${var.name}"
  sensitive = true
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

func writeContextTerraformModule(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    terraform = {
      source = "terraform.io/builtin/terraform"
    }
  }
}

variable "ctx" {
  type = object({
    block_name   = string
    deduplicator = string
  })
}

resource "terraform_data" "item" {
  input = var.ctx
}
`), 0o600))
}

func terraformDataInputs(t *testing.T, rawState json.RawMessage) map[string]map[string]string {
	t.Helper()
	var state struct {
		Resources []struct {
			Module    string `json:"module"`
			Type      string `json:"type"`
			Name      string `json:"name"`
			Instances []struct {
				Attributes struct {
					Input struct {
						Value map[string]string `json:"value"`
					} `json:"input"`
				} `json:"attributes"`
			} `json:"instances"`
		} `json:"resources"`
	}
	require.NoError(t, json.Unmarshal(rawState, &state))

	inputs := map[string]map[string]string{}
	for _, resource := range state.Resources {
		require.Len(t, resource.Instances, 1)
		inputs[resource.Module+"."+resource.Type+"."+resource.Name] = resource.Instances[0].Attributes.Input.Value
	}
	return inputs
}
