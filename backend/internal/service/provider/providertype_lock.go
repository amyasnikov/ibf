package provider

import (
	"context"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

func (s *ProviderTypeService) scheduleSchemaSyncLocked(
	ctx context.Context,
	uow ProviderTypeUoW,
	caller user.User,
	providerTypeID int64,
) (domainjob.Job, error) {
	tx, err := joblock.PgxTxFromUoW(uow)
	if err != nil {
		return domainjob.Job{}, err
	}
	return joblock.AcquireForSchedule(
		ctx,
		tx,
		meta.EntityTypeProviderType,
		providerTypeID,
		caller.ID,
		uow.ProviderTypeRepo(),
		uow.JobRepo(),
		s.jobRunner,
		&worker.ProviderTypeSchemaSyncArgs{ProviderTypeID: providerTypeID},
	)
}

func (s *ProviderTypeService) rejectIfProviderTypeLocked(
	ctx context.Context,
	uow ProviderTypeUoW,
	id int64,
) error {
	item, err := uow.ProviderTypeRepo().GetByID(ctx, id)
	if err != nil {
		return err
	}
	return joblock.RejectIfLocked(
		ctx,
		meta.EntityTypeProviderType,
		id,
		joblock.LockedByJobIDPtr(item.GetLink("LockedBy")),
		uow.JobRepo(),
	)
}
