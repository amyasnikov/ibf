package infra

import "context"

type ApplyService struct {
	withUoW     WithInfraTenantUoW
	withUoWTX   WithInfraTenantUoW
	withApplier withIaCApplier
}

func (s *ApplyService) CalcDiff(ctx context.Context, tenantId int64, blockIDs []int64)
