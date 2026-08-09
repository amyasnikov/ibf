package iac

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

type Diff struct {
	Text        string
	Digest      []byte
	DirtyBlocks mapset.Set[int64] // IDs of blocks that have diff
}

type IaCAdapter interface {
	GetDiff(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) (Diff, error)
	Apply(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) error
	ApplyVerified(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64, expectedDigest []byte) error
	FillProviderSchema(ctx context.Context, providerType *provider.ProviderType) error
}

type WithIaCAdapter func(infra.Infra, func(IaCAdapter) error) error
