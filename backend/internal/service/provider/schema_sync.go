package provider

import (
	"context"
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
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
		withUoWTX:    withUoWTX,
		withAdapter: withAdapter,
	}
}

func (s *ProviderTypeSchemaSyncService) SyncProviderTypeSchema(
	ctx context.Context,
	logger portslogger.Logger,
	providerTypeID int64,
) error {
	syncErr := s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		item, err := uow.ProviderTypeRepo().GetByID(ctx, providerTypeID)
		if err != nil {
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
	if err := s.completeSyncing(ctx, providerTypeID); err != nil {
		logger.Error("failed to complete provider type schema sync", "error", err)
	}
	return syncErr
}

func (s *ProviderTypeSchemaSyncService) completeSyncing(
	ctx context.Context,
	providerTypeID int64,
) error {
	return s.withUoWTX(ctx, func(uow ProviderTypeUoW) error {
		return uow.ProviderTypeRepo().UpdateFields(
			ctx,
			providerTypeID,
			repository.Field{Name: "schema_is_syncing", Value: false},
		)
	})
}
