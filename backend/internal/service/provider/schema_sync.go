package provider

import (
	"context"
	"fmt"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/joblock"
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

func (s *ProviderTypeSchemaSyncService) SyncProviderTypeSchema(ctx context.Context, providerTypeID int64) error {
	jobID := domainjob.JobIDFromContext(ctx)
	if jobID == 0 {
		return joblock.ErrLockNotOwned
	}
	return s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, providerTypeID)
		if err != nil {
			return err
		}
		lockedByJob := item.Obj.LockedByJob
		if err := joblock.AssertOwned(lockedByJob, jobID); err != nil {
			return err
		}
		infraId := item.GetLink("Infra").ID
		infra, err := uow.InfraRepo().GetByID(ctx, infraId)
		if err != nil {
			return err
		}
		if infra.Obj.Type != domaininfra.InfraTypeTerraform && infra.Obj.Type != domaininfra.InfraTypeOpenTofu {
			return fmt.Errorf("only terraform and opentofu are supported for provider type schema sync")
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
}
