package provider

import (
	"context"

	portslogger "github.com/amyasnikov/iacinator/internal/ports/logger"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type ProviderTypeSchemaSyncService struct {
	withUoWTX WithProviderTypeUoW
}

func NewProviderTypeSchemaSyncService(withUoWTX WithProviderTypeUoW) *ProviderTypeSchemaSyncService {
	return &ProviderTypeSchemaSyncService{
		withUoWTX: withUoWTX,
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
		logger.Info(
			"Provider type schema sync is not implemented yet",
			"provider_type_id", providerTypeID,
			"link", item.Obj.Link,
			"version", item.Obj.Version,
		)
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
