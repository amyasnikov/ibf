package infra

import "context"

type ApplyService struct {
	withUoW     WithInfraTenantUoW
	withUoWTX   WithInfraTenantUoW
	withApplier withIaCApplier
}

func (s *ApplyService) CalcDiff(ctx context.Context, tenantID int64, blockIDs []int64) error {
	return nil
}
