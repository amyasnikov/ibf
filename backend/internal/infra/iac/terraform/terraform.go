// Package terraform executes Terraform-compatible CLIs, including Terraform and OpenTofu.
package terraform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/terraform-exec/tfexec"
	tfjson "github.com/hashicorp/terraform-json"

	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/provider"

	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
)

const terraformPluginCacheEnv = "TF_PLUGIN_CACHE_DIR"

// FileMaterializer writes a data-source path to disk and returns its absolute directory.
type FileMaterializer func(ctx context.Context, source datasource.GenericDataSource, dsPath string) (string, error)

// TerraformAdapter runs operations with a Terraform-compatible CLI.
type TerraformAdapter struct {
	terraformPath   string
	envVars         map[string]string
	materializePath FileMaterializer
}

func defaultTerraformEnvVars() map[string]string {
	envVars := map[string]string{
		terraformPluginCacheEnv: filepath.Join(os.TempDir(), "ibf", "tfcache"),
	}
	for _, key := range []string{"HOME", "PATH", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			envVars[key] = value
		}
	}
	return envVars
}

// NewTerraformAdapter creates an adapter for a Terraform-compatible CLI.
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

func (a *TerraformAdapter) withScopeProject(
	ctx context.Context,
	scope *infra.FullInfraScope,
	fn func(tf *tfexec.Terraform) error,
) error {
	moduleSources, err := a.materializeTerraformModules(ctx, scope)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "ibf-terraform-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTerraformWorkspace(tmpDir, scope, moduleSources); err != nil {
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
	scope.State = []byte(state)
	// on a parse error the previous IDs are kept: with the reservation made before apply and import they still
	// cover every provider the new state can refer to
	providerIDs, err := stateProviderIDs(scope)
	if err != nil {
		return errors.Join(fnErr, err)
	}
	scope.StateProviderIDs = providerIDs
	return fnErr
}

func (a *TerraformAdapter) materializeTerraformModules(
	ctx context.Context,
	scope *infra.FullInfraScope,
) (map[terraformModuleKey]string, error) {
	moduleSources := map[terraformModuleKey]string{}
	for blk := range scope.GetBlocks() {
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
	scope *infra.FullInfraScope,
	blockIDs []int64,
) (portsiac.Diff, error) {
	if blockIDs != nil && len(blockIDs) == 0 {
		return portsiac.Diff{Format: portsiac.DiffFormatTFPlan}, nil
	}
	targets, err := terraformTargets(scope, blockIDs)
	if err != nil {
		return portsiac.Diff{}, err
	}

	var diff portsiac.Diff
	if err := a.withScopeProject(ctx, scope, func(tf *tfexec.Terraform) error {
		var planErr error
		diff, _, _, planErr = a.plan(ctx, tf, scope, targets)
		return planErr
	}); err != nil {
		return portsiac.Diff{}, err
	}
	return diff, nil
}

func (a *TerraformAdapter) GetImportResources(
	ctx context.Context,
	scope *infra.FullInfraScope,
	blockIDs []int64,
) ([]portsiac.ResourceRef, error) {
	if blockIDs != nil && len(blockIDs) == 0 {
		return nil, nil
	}
	targets, err := terraformTargets(scope, blockIDs)
	if err != nil {
		return nil, err
	}

	var resources []portsiac.ResourceRef
	if err := a.withScopeProject(ctx, scope, func(tf *tfexec.Terraform) error {
		_, _, plan, err := a.plan(ctx, tf, scope, targets)
		if err == nil {
			resources = createdResourceRefs(plan)
		}
		return err
	}); err != nil {
		return nil, err
	}
	return resources, nil
}

func (a *TerraformAdapter) Apply(ctx context.Context, scope *infra.FullInfraScope, blockIDs []int64) error {
	if blockIDs != nil && len(blockIDs) == 0 {
		return nil
	}
	targets, err := terraformTargets(scope, blockIDs)
	if err != nil {
		return err
	}

	return a.withScopeProject(ctx, scope, func(tf *tfexec.Terraform) error {
		opts := make([]tfexec.ApplyOption, 0, len(targets))
		for _, target := range targets {
			opts = append(opts, tfexec.Target(target))
		}
		return applyTerraform(ctx, tf, opts...)
	})
}

func (a *TerraformAdapter) ApplyVerified(
	ctx context.Context,
	scope *infra.FullInfraScope,
	blockIDs []int64,
	expectedDigest []byte,
) (portsiac.BlockOutputs, error) {
	if blockIDs != nil && len(blockIDs) == 0 {
		return portsiac.BlockOutputs{}, nil
	}
	targets, err := terraformTargets(scope, blockIDs)
	if err != nil {
		return nil, err
	}
	var outputs portsiac.BlockOutputs
	if err := a.withScopeProject(ctx, scope, func(tf *tfexec.Terraform) error {
		diff, planPath, plan, err := a.plan(ctx, tf, scope, targets)
		if err != nil {
			return err
		}
		if !bytes.Equal(diff.Digest, expectedDigest) {
			return portsiac.ErrPlanDigestMismatch
		}
		if err := applyTerraform(ctx, tf, tfexec.DirOrPlan(planPath)); err != nil {
			return err
		}
		raw, err := tf.Output(ctx)
		if err != nil {
			return fmt.Errorf("terraform output: %w", err)
		}
		outputs, err = blockOutputs(scope, blockIDs, plan, raw)
		return err
	}); err != nil {
		return nil, err
	}
	return outputs, nil
}

func (a *TerraformAdapter) Import(
	ctx context.Context,
	scope *infra.FullInfraScope,
	resources []portsiac.ImportResource,
) ([]portsiac.ImportResult, error) {
	results := make([]portsiac.ImportResult, 0, len(resources))
	err := a.withScopeProject(ctx, scope, func(tf *tfexec.Terraform) error {
		for _, resource := range resources {
			var stdout, stderr bytes.Buffer
			tf.SetStdout(&stdout)
			tf.SetStderr(&stderr)
			err := tf.Import(ctx, resource.Name, resource.ID)
			output := strings.TrimSpace(strings.TrimSpace(stdout.String()) + "\n" + strings.TrimSpace(stderr.String()))
			if output == "" && err != nil {
				output = err.Error()
			}
			results = append(results, portsiac.ImportResult{
				Resource: resource.Name,
				Output:   output,
				Err:      err,
			})
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		tf.SetStdout(nil)
		tf.SetStderr(nil)
		return nil
	})
	return results, err
}

func (a *TerraformAdapter) plan(
	ctx context.Context,
	tf *tfexec.Terraform,
	scope *infra.FullInfraScope,
	targets []string,
) (portsiac.Diff, string, *tfjson.Plan, error) {
	planPath := filepath.Join(tf.WorkingDir(), "tfplan")
	opts := []tfexec.PlanOption{tfexec.Out(planPath)}
	for _, target := range targets {
		opts = append(opts, tfexec.Target(target))
	}
	hasDiff, err := tf.Plan(ctx, opts...)
	if err != nil {
		return portsiac.Diff{}, "", nil, fmt.Errorf("terraform plan: %w", err)
	}
	text, err := tf.ShowPlanFileRaw(ctx, planPath)
	if err != nil {
		return portsiac.Diff{}, "", nil, fmt.Errorf("terraform show plan: %w", err)
	}
	plan, err := tf.ShowPlanFile(ctx, planPath, tfexec.JSONNumber(true))
	if err != nil {
		return portsiac.Diff{}, "", nil, fmt.Errorf("terraform show plan json: %w", err)
	}
	digest, err := terraformPlanDigest(plan)
	if err != nil {
		return portsiac.Diff{}, "", nil, err
	}
	return portsiac.Diff{
		Format:      portsiac.DiffFormatTFPlan,
		HasDiff:     hasDiff,
		Text:        hideOutputChanges(text, plan),
		Digest:      digest,
		DirtyBlocks: dirtyBlockIDs(scope, plan),
	}, planPath, plan, nil
}

// FillProviderSchema downloads the provider (terraform init) and sets providerType.Schema
// from `terraform providers schema -json` for that provider.
func (a *TerraformAdapter) FillProviderSchema(ctx context.Context, providerType *provider.ProviderType) error {
	tmpDir, err := os.MkdirTemp("", "ibf-provider-schema-*")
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
