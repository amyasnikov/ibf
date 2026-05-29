package client

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

type InfraService interface {
	List(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.Infra], error)
	GetByID(ctx context.Context, id int64) (infra.Infra, error)
}

type InfraTenantService interface {
	List(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.InfraTenant], error)
	GetByID(ctx context.Context, id int64) (infra.InfraTenant, error)
}

type ProviderTypeService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[provider.ProviderType], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.ProviderType, error)
}

type ProviderService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[provider.Provider], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.Provider, error)
}

type BlockTemplateService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[block.BlockTemplate], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.BlockTemplate, error)
}

type BlockService interface {
	List(
		ctx context.Context,
		caller user.User,
		tenantID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[block.Block], error)
	ListByTemplate(
		ctx context.Context,
		caller user.User,
		templateID int64,
		opts ...repository.QueryOption,
	) (service.ListContainer[block.Block], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.Block, error)
}

type expectedError interface {
	ErrorKind() meta.ErrorKind
}
