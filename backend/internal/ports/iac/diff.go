package iac

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/infra"
)

type Diff struct {
	Text string
}

type Differ interface {
	GetDiff(ctx context.Context, tenant *infra.FullInfraTenant, blockIDs []int64) (Diff, error)
}
