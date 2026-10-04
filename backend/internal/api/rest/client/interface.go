package client

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/block"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/provider"
)

type infraService interface {
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[infra.InfraBrief], error)
	GetByID(ctx context.Context, id int64) (infra.Infra, error)
}

type infraScopeService interface {
	List(ctx context.Context, qset repository.QueryOptionSet) (service.ListContainer[infra.InfraScopeBrief], error)
	GetByID(ctx context.Context, id int64) (infra.InfraScope, error)
}

type providerTypeService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[provider.ProviderTypeBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.ProviderType, error)
}

type providerService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[provider.ProviderBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (provider.Provider, error)
}

type blockTemplateService interface {
	List(
		ctx context.Context,
		caller user.User,
		infraID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[block.BlockTemplateBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.BlockTemplate, error)
}

type blockService interface {
	List(
		ctx context.Context,
		caller user.User,
		scopeID int64,
		qset repository.QueryOptionSet,
	) (service.ListContainer[block.BlockBrief], error)
	GetByID(ctx context.Context, caller user.User, id int64) (block.Block, error)
}

type qSet interface {
	repository.QueryOptionSet
	SetCaller(caller user.User)
}
