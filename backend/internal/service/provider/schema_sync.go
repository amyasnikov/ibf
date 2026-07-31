package provider

import (
	"context"
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

type ProviderTypeSchemaSyncService struct {
	withUoWTX   withProviderTypeUoW
	withAdapter portsiac.WithIaCAdapter
}

func NewProviderTypeSchemaSyncService(
	withUoWTX withProviderTypeUoW,
	withAdapter portsiac.WithIaCAdapter,
) *ProviderTypeSchemaSyncService {
	return &ProviderTypeSchemaSyncService{
		withUoWTX:   withUoWTX,
		withAdapter: withAdapter,
	}
}

func (s *ProviderTypeSchemaSyncService) SyncProviderTypeSchema(
	ctx context.Context,
	logger portslogger.Logger,
	providerTypeID int64,
) error {
	jobIDPtr := domainjob.JobIDFromContext(ctx)
	if jobIDPtr == nil {
		return joblock.ErrLockNotOwned
	}
	jobID := *jobIDPtr
	syncErr := s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, providerTypeID)
		if err != nil {
			return err
		}
		lockedByJob := item.Obj.LockedByJob
		if lockedByJob.IsEmpty() {
			return joblock.ErrLockNotOwned
		}
		if err := joblock.AssertOwned(&lockedByJob.ID, jobID); err != nil {
			return err
		}
		infraId := item.GetLink("Infra").ID
		infra, err := uow.InfraRepo().GetByID(ctx, infraId)
		if err != nil {
			return err
		}
		if infra.Obj.Type != domaininfra.InfraTypeTerraform {
			return fmt.Errorf("only terraform is supported for provider type schema sync")
		}
		if err := s.withAdapter(infra.Obj, func(adapter portsiac.IaCAdapter) error {
			return adapter.FillProviderSchema(ctx, &item.Obj)
		}); err != nil {
			return err
		}
		if err := uow.ProviderTypeRepo().Update(
			ctx,
			item.Obj,
			repository.ProviderTypeFieldSchema,
		); err != nil {
			return err
		}
		return nil
	})
	if err := s.releaseLock(ctx, providerTypeID, jobID); err != nil {
		logger.Error("failed to release provider type lock", "error", err)
	}
	return syncErr
}

func (s *ProviderTypeSchemaSyncService) releaseLock(
	ctx context.Context,
	providerTypeID, jobID int64,
) error {
	return s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		_, err := uow.ProviderTypeRepo().ClearLockedByJobID(ctx, providerTypeID, jobID)
		return err
	})
}
