package repository

import "context"

type InfraDataSourceRepository interface {
	ApplyRefCountDelta(ctx context.Context, infraID int64, oldRefs, newRefs []int64) error
}
