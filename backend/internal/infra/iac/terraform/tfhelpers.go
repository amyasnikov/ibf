package terraform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/hashicorp/terraform-exec/tfexec"
	tfjson "github.com/hashicorp/terraform-json"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

const terraformStateFilename = "terraform.tfstate"

type terraformConfig struct {
	Terraform map[string]any              `json:"terraform,omitempty"`
	Provider  map[string][]map[string]any `json:"provider,omitempty"`
	Module    map[string]map[string]any   `json:"module,omitempty"`
}

type terraformModuleKey struct {
	dataSourceID int64
	path         string
}

func newTerraformModuleKey(module domblock.IaCModule) terraformModuleKey {
	return terraformModuleKey{dataSourceID: module.Source.ID, path: module.Path}
}

func writeTerraformWorkspace(
	dir string,
	scope *infra.FullInfraScope,
	moduleSources map[terraformModuleKey]string,
) error {
	cfg, err := renderTerraformConfig(scope, moduleSources)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf.json"), data, 0o600); err != nil {
		return err
	}
	if hasTerraformState(scope.State) {
		return os.WriteFile(filepath.Join(dir, terraformStateFilename), scope.State, 0o600)
	}
	return nil
}

func renderTerraformConfig(
	scope *infra.FullInfraScope,
	moduleSources map[terraformModuleKey]string,
) (terraformConfig, error) {
	cfg := terraformConfig{
		Provider: map[string][]map[string]any{},
		Module:   map[string]map[string]any{},
	}
	requiredProviders := map[string]map[string]string{}

	addProvider := func(p provider.Provider) (string, string, error) {
		if p.Type.Name == "" || p.Type.Link == "" || p.Name == "" {
			return "", "", fmt.Errorf("provider %d has incomplete terraform identity", p.ID)
		}
		req := map[string]string{"source": p.Type.Link}
		if p.Type.Version != "" {
			req["version"] = p.Type.Version
		}
		requiredProviders[p.Type.Name] = req

		for _, config := range cfg.Provider[p.Type.Name] {
			if config["alias"] == p.Name {
				return p.Type.Name, p.Name, nil
			}
		}
		config, err := providerConfig(p)
		if err != nil {
			return "", "", err
		}
		cfg.Provider[p.Type.Name] = append(cfg.Provider[p.Type.Name], config)
		return p.Type.Name, p.Name, nil
	}

	for blk := range scope.GetBlocks() {
		key := newTerraformModuleKey(blk.Template.Module)
		source, ok := moduleSources[key]
		if !ok {
			return terraformConfig{}, fmt.Errorf("block %q module was not materialized", blk.Name)
		}
		module, err := renderTerraformModule(scope, blk, source, addProvider)
		if err != nil {
			return terraformConfig{}, err
		}
		cfg.Module[blk.Name] = module
	}
	if len(requiredProviders) > 0 {
		cfg.Terraform = map[string]any{"required_providers": requiredProviders}
	}
	if len(cfg.Provider) == 0 {
		cfg.Provider = nil
	} else {
		sortProviderConfigs(cfg.Provider)
	}
	if len(cfg.Module) == 0 {
		cfg.Module = nil
	}
	return cfg, nil
}

func renderTerraformModule(
	scope *infra.FullInfraScope,
	blk domblock.Block,
	source string,
	addProvider func(provider.Provider) (string, string, error),
) (map[string]any, error) {
	module := map[string]any{"source": source}
	providers := map[string]string{}
	hasProviderField := false

	for bf := range blk.GetBoundFields() {
		if !bf.HasValue() {
			continue
		}
		field := bf.Field
		name := field.GetName()
		value := bf.ValueOrDefault()
		switch f := field.(type) {
		case domblock.ProviderField:
			hasProviderField = true
			providerID := bf.ValueOrDefaultInt64()
			if providerID == 0 {
				return nil, fmt.Errorf("block %q provider field %q has invalid value %v", blk.Name, name, value)
			}
			p, err := scope.ResolveProvider(providerID)
			if err != nil {
				return nil, err
			}
			localName, alias, err := addProvider(p)
			if err != nil {
				return nil, err
			}
			moduleProvider := localName
			if f.ProviderAlias != "" {
				moduleProvider += "." + f.ProviderAlias
			}
			providers[moduleProvider] = localName + "." + alias
		case domblock.BlockField:
			if value == nil {
				continue
			}
			blockID := bf.ValueOrDefaultInt64()
			if blockID == 0 {
				return nil, fmt.Errorf("block %q relation field %q has invalid value %v", blk.Name, name, value)
			}
			target, err := scope.ResolveBlock(blockID)
			if err != nil {
				return nil, err
			}
			module[name] = fmt.Sprintf("${module.%s.%s}", target.Name, f.BlockAccessor)
		default:
			module[name] = value
		}
	}
	if !hasProviderField && scope.DefaultProvider != nil {
		localName, alias, err := addProvider(*scope.DefaultProvider)
		if err != nil {
			return nil, err
		}
		providers[localName] = localName + "." + alias
	}
	if len(providers) > 0 {
		module["providers"] = providers
	}
	return module, nil
}

func terraformTargets(scope *infra.FullInfraScope, blockIDs []int64) ([]string, error) {
	if blockIDs == nil {
		return nil, nil
	}
	seen := make(map[string]struct{}, len(blockIDs))
	targets := make([]string, 0, len(blockIDs))
	for _, id := range blockIDs {
		blk, err := scope.ResolveBlock(id)
		if err != nil {
			return nil, err
		}
		target := "module." + blk.Name
		if _, ok := seen[target]; ok {
			continue
		}
		seen[target] = struct{}{}
		targets = append(targets, target)
	}
	sort.Strings(targets)
	return targets, nil
}

func providerConfig(p provider.Provider) (map[string]any, error) {
	config := map[string]any{}
	if len(bytes.TrimSpace(p.Values)) > 0 {
		if err := json.Unmarshal(p.Values, &config); err != nil {
			return nil, fmt.Errorf("provider %q values: %w", p.Name, err)
		}
		if config == nil {
			config = map[string]any{}
		}
	}
	config["alias"] = p.Name
	return config, nil
}

func hasTerraformState(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("{}")) && !bytes.Equal(trimmed, []byte("null"))
}

func sortProviderConfigs(providers map[string][]map[string]any) {
	for localName := range providers {
		sort.Slice(providers[localName], func(i, j int) bool {
			return fmt.Sprint(providers[localName][i]["alias"]) < fmt.Sprint(providers[localName][j]["alias"])
		})
	}
}

func dirtyBlockIDs(scope *infra.FullInfraScope, plan *tfjson.Plan) mapset.Set[int64] {
	dirty := mapset.NewSet[int64]()
	if plan == nil {
		return dirty
	}
	dirtyRootModules := map[string]struct{}{}
	for _, change := range plan.ResourceChanges {
		if change == nil ||
			change.Change == nil ||
			change.Change.Actions.NoOp() ||
			change.Change.Actions.Read() ||
			change.ModuleAddress == "" {
			continue
		}
		if rootModule := rootModuleAddress(change.ModuleAddress); rootModule != "" {
			dirtyRootModules[rootModule] = struct{}{}
		}
	}
	if len(dirtyRootModules) == 0 {
		return dirty
	}

	for block := range scope.GetBlocks() {
		if _, ok := dirtyRootModules[block.Name]; ok {
			dirty.Add(block.ID)
		}
	}
	return dirty
}

func createdResourceRefs(plan *tfjson.Plan) []portsiac.ResourceRef {
	if plan == nil {
		return nil
	}
	refs := map[string]portsiac.ResourceRef{}
	for _, change := range plan.ResourceChanges {
		if change == nil || change.Change == nil || change.Mode != tfjson.ManagedResourceMode ||
			(!change.Change.Actions.Create() && !change.Change.Actions.Replace()) || change.Address == "" {
			continue
		}
		block := rootModuleAddress(change.Address)
		if block == "" {
			continue
		}
		refs[change.Address] = portsiac.ResourceRef{Block: block, Resource: change.Address}
	}
	result := make([]portsiac.ResourceRef, 0, len(refs))
	for _, ref := range refs {
		result = append(result, ref)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Block == result[j].Block {
			return result[i].Resource < result[j].Resource
		}
		return result[i].Block < result[j].Block
	})
	return result
}

func rootModuleAddress(moduleAddress string) string {
	module, ok := strings.CutPrefix(moduleAddress, "module.")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(module, ".")
	return name
}

func applyTerraform(ctx context.Context, tf *tfexec.Terraform, opts ...tfexec.ApplyOption) error {
	if err := tf.Apply(ctx, opts...); err != nil {
		return fmt.Errorf("terraform apply: %w", err)
	}
	return nil
}

func writeMinimalTerraformModule(dir, localName, source, version string) error {
	content := fmt.Sprintf(`terraform {
  required_providers {
    %[1]s = {
      source  = %[2]q
      version = %[3]q
    }
  }
}
`, localName, source, version)
	return os.WriteFile(filepath.Join(dir, "providers.tf"), []byte(content), 0o600)
}

func selectProviderSchema(schemas *tfjson.ProviderSchemas) (*tfjson.ProviderSchema, error) {
	if schemas == nil || len(schemas.Schemas) == 0 {
		return nil, fmt.Errorf("empty provider schemas output")
	}
	var first *tfjson.ProviderSchema
	for _, ps := range schemas.Schemas {
		first = ps
		break
	}
	return first, nil
}
