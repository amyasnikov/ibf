package iac

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

const terraformStateFilename = "terraform.tfstate"

type terraformConfig struct {
	Terraform map[string]any              `json:"terraform,omitempty"`
	Provider  map[string][]map[string]any `json:"provider,omitempty"`
	Module    map[string]map[string]any   `json:"module,omitempty"`
}

func writeTerraformWorkspace(dir string, tenant *infra.FullInfraTenant) error {
	cfg, err := renderTerraformConfig(tenant)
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
	if hasTerraformState(tenant.State) {
		return os.WriteFile(filepath.Join(dir, terraformStateFilename), tenant.State, 0o600)
	}
	return nil
}

func renderTerraformConfig(tenant *infra.FullInfraTenant) (terraformConfig, error) {
	cfg := terraformConfig{
		Provider: map[string][]map[string]any{},
		Module:   map[string]map[string]any{},
	}
	requiredProviders := map[string]map[string]string{}
	seenProviderConfigs := map[string]struct{}{}

	addProvider := func(p provider.Provider) (string, string, error) {
		localName := p.Type.Name
		if localName == "" || p.Type.Link == "" || p.Name == "" {
			return "", "", fmt.Errorf("provider %d has incomplete terraform identity", p.ID)
		}
		req := map[string]string{"source": p.Type.Link}
		if p.Type.Version != "" {
			req["version"] = p.Type.Version
		}
		if existing, ok := requiredProviders[localName]; ok && !sameRequiredProvider(existing, req) {
			return "", "", fmt.Errorf("conflicting required provider %q", localName)
		}
		requiredProviders[localName] = req

		key := localName + "\x00" + p.Name
		if _, ok := seenProviderConfigs[key]; ok {
			return localName, p.Name, nil
		}
		config, err := providerConfig(p)
		if err != nil {
			return "", "", err
		}
		cfg.Provider[localName] = append(cfg.Provider[localName], config)
		seenProviderConfigs[key] = struct{}{}
		return localName, p.Name, nil
	}

	blocks := sortedTenantBlocks(tenant)
	for i := range blocks {
		blk := blocks[i]
		module, err := renderTerraformModule(tenant, blk, addProvider)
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
	tenant *infra.FullInfraTenant,
	blk domblock.Block,
	addProvider func(provider.Provider) (string, string, error),
) (map[string]any, error) {
	module := map[string]any{"source": blk.Template.Module.Path}
	providers := map[string]string{}
	hasProviderField := false

	for _, field := range blk.Template.FormFields {
		name := field.GetName()
		value := blk.Values[name]
		switch f := field.(type) {
		case domblock.ProviderField:
			hasProviderField = true
			providerID, err := relationID(value)
			if err != nil {
				return nil, fmt.Errorf("block %q provider field %q: %w", blk.Name, name, err)
			}
			p, err := tenant.ResolveProvider(providerID)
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
			blockID, err := relationID(value)
			if err != nil {
				return nil, fmt.Errorf("block %q relation field %q: %w", blk.Name, name, err)
			}
			target, err := tenant.ResolveBlock(blockID)
			if err != nil {
				return nil, err
			}
			module[name] = fmt.Sprintf("${module.%s.%s}", target.Name, f.BlockAccessor)
		default:
			module[name] = value
		}
	}
	if !hasProviderField && tenant.DefaultProvider != nil && tenant.DefaultProvider.ID != 0 {
		p, err := tenant.ResolveProvider(tenant.DefaultProvider.ID)
		if err != nil {
			return nil, err
		}
		localName, alias, err := addProvider(p)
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

func terraformTargets(tenant *infra.FullInfraTenant, blockIDs []int64) ([]string, error) {
	if blockIDs == nil {
		return nil, nil
	}
	seen := make(map[string]struct{}, len(blockIDs))
	targets := make([]string, 0, len(blockIDs))
	for _, id := range blockIDs {
		blk, err := tenant.ResolveBlock(id)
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

func sortedTenantBlocks(tenant *infra.FullInfraTenant) []domblock.Block {
	blocks := []domblock.Block{}
	for blk := range tenant.GetBlocks() {
		blocks = append(blocks, blk)
	}
	sort.Slice(blocks, func(i, j int) bool {
		if blocks[i].ID == blocks[j].ID {
			return blocks[i].Name < blocks[j].Name
		}
		return blocks[i].ID < blocks[j].ID
	})
	return blocks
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

func relationID(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case json.Number:
		id, err := v.Int64()
		if err != nil {
			return 0, err
		}
		return id, nil
	default:
		return 0, fmt.Errorf("expected relation id, got %T", value)
	}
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

func sameRequiredProvider(a, b map[string]string) bool {
	return a["source"] == b["source"] && a["version"] == b["version"]
}
