package iac

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

type AdapterType string

var (
	TerraformAdapterType AdapterType = "terraform"
)

type Diff struct {
	Text        string
	DirtyBlocks mapset.Set[int64] // IDs of blocks that have diff
}

type IaCSchemaFiller interface {
	FillProviderSchema(ctx context.Context, providerType *provider.ProviderType) error
}

type IaCTenantApplier interface {
	GetDiff(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) (Diff, error)
	Apply(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) error
}
