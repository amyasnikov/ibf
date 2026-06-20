package iac

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/terraform-exec/tfexec"
	tfjson "github.com/hashicorp/terraform-json"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"

	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

// TerraformAdapter runs Terraform CLI (terraform-exec) to fetch provider schema JSON.
type TerraformAdapter struct {
	terraformPath string
}

// NewTerraformAdapter returns an adapter that invokes the Terraform binary at terraformPath.
func NewTerraformAdapter(terraformPath string) (*TerraformAdapter, error) {
	if terraformPath == "" {
		return nil, fmt.Errorf("terraform executable path is empty")
	}
	fi, err := os.Stat(terraformPath)
	if err != nil {
		return nil, fmt.Errorf("terraform binary: %w", err)
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("terraform path is a directory")
	}
	return &TerraformAdapter{terraformPath: terraformPath}, nil
}

func (a *TerraformAdapter) GetDiff(
	ctx context.Context,
	tenant *infra.FullInfraTenant,
	blockIDs []int64,
) (portsiac.Diff, error) {
	if blockIDs != nil && len(blockIDs) == 0 {
		return portsiac.Diff{}, nil
	}
	tmpDir, err := os.MkdirTemp("", "iacinator-terraform-*")
	if err != nil {
		return portsiac.Diff{}, err
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTerraformWorkspace(tmpDir, tenant); err != nil {
		return portsiac.Diff{}, err
	}
	targets, err := terraformTargets(tenant, blockIDs)
	if err != nil {
		return portsiac.Diff{}, err
	}

	tf, err := tfexec.NewTerraform(tmpDir, a.terraformPath)
	if err != nil {
		return portsiac.Diff{}, err
	}
	if err := tf.Init(ctx); err != nil {
		return portsiac.Diff{}, fmt.Errorf("terraform init: %w", err)
	}

	planPath := filepath.Join(tmpDir, "tfplan")
	opts := []tfexec.PlanOption{tfexec.Out(planPath)}
	for _, target := range targets {
		opts = append(opts, tfexec.Target(target))
	}
	if _, err := tf.Plan(ctx, opts...); err != nil {
		return portsiac.Diff{}, fmt.Errorf("terraform plan: %w", err)
	}
	text, err := tf.ShowPlanFileRaw(ctx, planPath)
	if err != nil {
		return portsiac.Diff{}, fmt.Errorf("terraform show plan: %w", err)
	}
	return portsiac.Diff{Text: text}, nil
}

func (a *TerraformAdapter) Apply(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) error {
	if blockIDs != nil && len(blockIDs) == 0 {
		return nil
	}
	tmpDir, err := os.MkdirTemp("", "iacinator-terraform-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTerraformWorkspace(tmpDir, tenant); err != nil {
		return err
	}
	targets, err := terraformTargets(tenant, blockIDs)
	if err != nil {
		return err
	}

	tf, err := tfexec.NewTerraform(tmpDir, a.terraformPath)
	if err != nil {
		return err
	}
	if err := tf.Init(ctx); err != nil {
		return fmt.Errorf("terraform init: %w", err)
	}

	opts := make([]tfexec.ApplyOption, 0, len(targets))
	for _, target := range targets {
		opts = append(opts, tfexec.Target(target))
	}
	if err := tf.Apply(ctx, opts...); err != nil {
		return fmt.Errorf("terraform apply: %w", err)
	}
	state, err := tf.StatePull(ctx)
	if err != nil {
		return fmt.Errorf("terraform state pull: %w", err)
	}
	tenant.State = []byte(state)
	return nil
}

// FillProviderSchema downloads the provider (terraform init) and sets providerType.Schema
// from `terraform providers schema -json` for that provider.
func (a *TerraformAdapter) FillProviderSchema(ctx context.Context, providerType *provider.ProviderType) error {
	tmpDir, err := os.MkdirTemp("", "iacinator-provider-schema-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := writeMinimalTerraformModule(
		tmpDir,
		providerType.Name,
		providerType.Link,
		providerType.Version,
	); err != nil {
		return err
	}

	tf, err := tfexec.NewTerraform(tmpDir, a.terraformPath)
	if err != nil {
		return err
	}

	if err := tf.Init(ctx, tfexec.Upgrade(true)); err != nil {
		return fmt.Errorf("terraform init: %w", err)
	}

	schemas, err := tf.ProvidersSchema(ctx)
	if err != nil {
		return fmt.Errorf("terraform providers schema: %w", err)
	}

	ps, err := selectProviderSchema(schemas)
	if err != nil {
		return err
	}

	converted, err := convertProviderSchema(ps)
	if err != nil {
		return fmt.Errorf("convert provider schema: %w", err)
	}
	providerType.Schema = converted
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
