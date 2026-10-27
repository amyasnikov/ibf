package iac

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
)

var ErrPlanDigestMismatch = meta.SimpleError{
	Message: "infrastructure changed since this diff was calculated; calculate a new diff before applying",
	Kind:    meta.ErrorKindValidation,
}

type DiffFormat string

const DiffFormatTFPlan DiffFormat = "tf-plan"

type Diff struct {
	Format      DiffFormat
	HasDiff     bool
	Text        string
	Digest      []byte
	DirtyBlocks mapset.Set[int64] // IDs of blocks that have diff
}

// BlockOutputs maps a block ID to that block's module outputs (output name -> value).
type BlockOutputs map[int64]map[string]any

type ResourceRef struct {
	Block    string `json:"block"`
	Resource string `json:"resource"`
}

type ImportResource struct {
	Name string
	ID   string
}

type ImportResult struct {
	Resource string
	Output   string
	Err      error
}

type IaCAdapter interface {
	GetDiff(ctx context.Context, scope *infra.FullInfraScope, blockIDs []int64) (Diff, error)
	GetImportResources(ctx context.Context, scope *infra.FullInfraScope, blockIDs []int64) ([]ResourceRef, error)
	// ApplyVerified returns the complete outputs of the applied blocks (all scope blocks when blockIDs is nil).
	ApplyVerified(
		ctx context.Context,
		scope *infra.FullInfraScope,
		blockIDs []int64,
		expectedDigest []byte,
	) (BlockOutputs, error)
	Import(ctx context.Context, scope *infra.FullInfraScope, resources []ImportResource) ([]ImportResult, error)
	FillProviderSchema(ctx context.Context, providerType *provider.ProviderType) error
}

type WithIaCAdapter func(infra.Infra, func(IaCAdapter) error) error
