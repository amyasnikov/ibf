package client

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

type infraService interface {
	List(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.Infra], error)
	GetByID(ctx context.Context, id int64) (infra.Infra, error)
}

type infraTenantService interface {
	List(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.InfraTenantListItem], error)
	GetByID(ctx context.Context, id int64) (infra.InfraTenant, error)
}

type providerTypeService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[provider.ProviderTypeListItem], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.ProviderType, error)
}

type providerService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[provider.ProviderListItem], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.Provider, error)
}

type blockTemplateService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[block.BlockTemplateListItem], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.BlockTemplate, error)
}

type blockService interface {
	List(
		ctx context.Context,
		caller user.User,
		tenantID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[block.BlockListItem], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.Block, error)
}
