package iac

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"github.com/hashicorp/terraform-exec/tfexec"
	tfjson "github.com/hashicorp/terraform-json"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"

	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

const terraformPluginCacheEnv = "TF_PLUGIN_CACHE_DIR"

// FileMaterializer writes a data-source path to disk and returns its absolute directory.
type FileMaterializer func(ctx context.Context, source datasource.GenericDataSource, dsPath string) (string, error)

// TerraformAdapter runs Terraform CLI operations.
type TerraformAdapter struct {
	terraformPath   string
	envVars         map[string]string
	materializePath FileMaterializer
}

func defaultTerraformEnvVars() map[string]string {
	envVars := map[string]string{
		terraformPluginCacheEnv: filepath.Join(os.TempDir(), "iacinator", "tfcache"),
	}
	for _, key := range []string{"HOME", "PATH", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			envVars[key] = value
		}
	}
	return envVars
}

func NewTerraformAdapter(
	terraformPath string,
	envVars map[string]string,
	materializePath FileMaterializer,
) (*TerraformAdapter, error) {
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
	terraformEnvVars := defaultTerraformEnvVars()
	maps.Copy(terraformEnvVars, envVars)
	if terraformEnvVars[terraformPluginCacheEnv] == "" {
		return nil, fmt.Errorf("terraform plugin cache dir is empty")
	}
	if err := os.MkdirAll(terraformEnvVars[terraformPluginCacheEnv], 0o700); err != nil {
		return nil, fmt.Errorf("terraform plugin cache dir: %w", err)
	}
	return &TerraformAdapter{
		terraformPath:   terraformPath,
		envVars:         terraformEnvVars,
		materializePath: materializePath,
	}, nil
}

func (a *TerraformAdapter) withTenantProject(
	ctx context.Context,
	tenant *infra.FullInfraTenant,
	fn func(tf *tfexec.Terraform) error,
) error {
	moduleSources, err := a.materializeTerraformModules(ctx, tenant)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "iacinator-terraform-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTerraformWorkspace(tmpDir, tenant, moduleSources); err != nil {
		return err
	}

	tf, err := a.newTerraform(ctx, tmpDir)
	if err != nil {
		return err
	}

	fnErr := fn(tf)
	state, err := tf.StatePull(ctx)
	if err != nil {
		if fnErr != nil {
			return fnErr
		}
		return fmt.Errorf("terraform state pull: %w", err)
	}
	tenant.State = []byte(state)
	return fnErr
}

func (a *TerraformAdapter) materializeTerraformModules(
	ctx context.Context,
	tenant *infra.FullInfraTenant,
) (map[terraformModuleKey]string, error) {
	moduleSources := map[terraformModuleKey]string{}
	for blk := range tenant.GetBlocks() {
		module := blk.Template.Module
		key := newTerraformModuleKey(module)
		if _, ok := moduleSources[key]; ok {
			continue
		}
		if a.materializePath == nil {
			return nil, fmt.Errorf("materialize block %q module: file materializer is nil", blk.Name)
		}
		dir, err := a.materializePath(ctx, module.Source, key.path)
		if err != nil {
			return nil, fmt.Errorf("materialize block %q module: %w", blk.Name, err)
		}
		if !filepath.IsAbs(dir) {
			return nil, fmt.Errorf("materialize block %q module: returned path %q is not absolute", blk.Name, dir)
		}
		moduleSources[key] = filepath.Clean(dir)
	}
	return moduleSources, nil
}

func (a *TerraformAdapter) GetDiff(
	ctx context.Context,
	tenant *infra.FullInfraTenant,
	blockIDs []int64,
) (portsiac.Diff, error) {
	if blockIDs != nil && len(blockIDs) == 0 {
		return portsiac.Diff{}, nil
	}
	targets, err := terraformTargets(tenant, blockIDs)
	if err != nil {
		return portsiac.Diff{}, err
	}

	var diff portsiac.Diff
	if err := a.withTenantProject(ctx, tenant, func(tf *tfexec.Terraform) error {
		var planErr error
		diff, _, planErr = a.plan(ctx, tf, tenant, targets)
		return planErr
	}); err != nil {
		return portsiac.Diff{}, err
	}
	return diff, nil
}

func (a *TerraformAdapter) Apply(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) error {
	if blockIDs != nil && len(blockIDs) == 0 {
		return nil
	}
	targets, err := terraformTargets(tenant, blockIDs)
	if err != nil {
		return err
	}

	return a.withTenantProject(ctx, tenant, func(tf *tfexec.Terraform) error {
		opts := make([]tfexec.ApplyOption, 0, len(targets))
		for _, target := range targets {
			opts = append(opts, tfexec.Target(target))
		}
		return applyTerraform(ctx, tf, opts...)
	})
}

func (a *TerraformAdapter) ApplyVerified(
	ctx context.Context,
	tenant *infra.FullInfraTenant,
	blockIDs []int64,
	expectedDigest []byte,
) error {
	if blockIDs != nil && len(blockIDs) == 0 {
		return nil
	}
	targets, err := terraformTargets(tenant, blockIDs)
	if err != nil {
		return err
	}
	return a.withTenantProject(ctx, tenant, func(tf *tfexec.Terraform) error {
		diff, planPath, err := a.plan(ctx, tf, tenant, targets)
		if err != nil {
			return err
		}
		if !bytes.Equal(diff.Digest, expectedDigest) {
			return fmt.Errorf("terraform plan digest mismatch")
		}
		return applyTerraform(ctx, tf, tfexec.DirOrPlan(planPath))
	})
}

func (a *TerraformAdapter) plan(
	ctx context.Context,
	tf *tfexec.Terraform,
	tenant *infra.FullInfraTenant,
	targets []string,
) (portsiac.Diff, string, error) {
	planPath := filepath.Join(tf.WorkingDir(), "tfplan")
	opts := []tfexec.PlanOption{tfexec.Out(planPath)}
	for _, target := range targets {
		opts = append(opts, tfexec.Target(target))
	}
	if _, err := tf.Plan(ctx, opts...); err != nil {
		return portsiac.Diff{}, "", fmt.Errorf("terraform plan: %w", err)
	}
	text, err := tf.ShowPlanFileRaw(ctx, planPath)
	if err != nil {
		return portsiac.Diff{}, "", fmt.Errorf("terraform show plan: %w", err)
	}
	plan, err := tf.ShowPlanFile(ctx, planPath)
	if err != nil {
		return portsiac.Diff{}, "", fmt.Errorf("terraform show plan json: %w", err)
	}
	digest, err := terraformPlanDigest(plan)
	if err != nil {
		return portsiac.Diff{}, "", err
	}
	return portsiac.Diff{
		Text:        text,
		Digest:      digest,
		DirtyBlocks: dirtyBlockIDs(tenant, plan),
	}, planPath, nil
}

func terraformPlanDigest(plan *tfjson.Plan) ([]byte, error) {
	data, err := json.Marshal(plan)
	if err != nil {
		return nil, fmt.Errorf("marshal terraform plan: %w", err)
	}
	digest := sha256.Sum256(data)
	return digest[:], nil
}

func applyTerraform(ctx context.Context, tf *tfexec.Terraform, opts ...tfexec.ApplyOption) error {
	if err := tf.Apply(ctx, opts...); err != nil {
		return fmt.Errorf("terraform apply: %w", err)
	}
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

	tf, err := a.newTerraform(ctx, tmpDir, tfexec.Upgrade(true))
	if err != nil {
		return err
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

func (a *TerraformAdapter) newTerraform(
	ctx context.Context,
	workingDir string,
	initOptions ...tfexec.InitOption,
) (*tfexec.Terraform, error) {
	tf, err := tfexec.NewTerraform(workingDir, a.terraformPath)
	if err != nil {
		return nil, err
	}
	if err := tf.SetEnv(a.envVars); err != nil {
		return nil, fmt.Errorf("terraform env: %w", err)
	}
	if err := tf.Init(ctx, initOptions...); err != nil {
		return nil, fmt.Errorf("terraform init: %w", err)
	}
	return tf, nil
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
