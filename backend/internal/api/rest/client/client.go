package client

import (
	"context"
	"fmt"
	"strings"

	restapi "github.com/amyasnikov/iacinator/internal/api/rest"
	"github.com/amyasnikov/iacinator/internal/api/rest/queryparams"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/api"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type ApiClient struct {
	currentInfraID int64
	currentScopeID int64
	queryCount     uint
	queryLimit     uint

	blockTemplateService blockTemplateService
	blockService         blockService
	scopeService         infraScopeService
	infraService         infraService
	providerService      providerService
	providerTypeService  providerTypeService
}

type Config struct {
	CurrentInfraID int64
	CurrentScopeID int64
	QueryLimit     uint

	BlockTemplateService blockTemplateService
	BlockService         blockService
	ScopeService         infraScopeService
	InfraService         infraService
	ProviderService      providerService
	ProviderTypeService  providerTypeService
}

func New(config Config) *ApiClient {
	return &ApiClient{
		currentInfraID:       config.CurrentInfraID,
		currentScopeID:       config.CurrentScopeID,
		queryLimit:           config.QueryLimit,
		blockTemplateService: config.BlockTemplateService,
		blockService:         config.BlockService,
		scopeService:         config.ScopeService,
		infraService:         config.InfraService,
		providerService:      config.ProviderService,
		providerTypeService:  config.ProviderTypeService,
	}
}

func (c *ApiClient) Get(ctx context.Context, path string, queryOptions map[string]any) api.APIAnswer {
	if c.queryLimit > 0 && c.queryCount >= c.queryLimit {
		return badAnswer(
			429,
			restapi.ErrorKindRateLimited,
			fmt.Sprintf("too many requests. No more than %d are allowed", c.queryLimit),
		)
	}
	defer func() { c.queryCount += 1 }()
	path, found := strings.CutPrefix(path, "/api/v1/")
	if !found {
		return badAnswer(400, restapi.ErrorKindMalformed, "path must start with /api/v1/")
	}
	path, _, _ = strings.Cut(path, "?")
	pathParts := normalizePathParts(strings.Split(path, "/"))
	entityPath, err := newPath(pathParts)
	if err != nil {
		return badAnswer(404, restapi.ErrorKindNotFound, "not found")
	}
	return c.callService(ctx, entityPath, queryOptions)
}

func (c *ApiClient) callService(ctx context.Context, entityPath path, queryOptions map[string]any) api.APIAnswer {
	switch {
	case entityPath.isSameType(infraListPath):
		return c.callListService(
			ctx,
			queryOptions,
			&queryparams.InfraQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.infraService.List(ctx, opts...)
			},
		)
	case entityPath.isSameType(infraDetailPath):
		return callService(func() (any, error) {
			return c.infraService.GetByID(ctx, entityPath.id)
		})
	case entityPath.isSameType(scopeListPath):
		return c.callListService(
			ctx,
			queryOptions,
			&queryparams.InfraScopeQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.scopeService.List(ctx, opts...)
			},
		)
	case entityPath.isSameType(scopeDetailPath):
		return callService(func() (any, error) {
			return c.scopeService.GetByID(ctx, entityPath.id)
		})
	case entityPath.isSameType(providerTypeListPath):
		return c.callInfraListService(
			entityPath.id,
			queryOptions,
			&queryparams.ProviderTypeQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.providerTypeService.List(ctx, artificialSuperuser(), entityPath.id, opts...)
			},
		)
	case entityPath.isSameType(providerTypeDetailPath):
		return callService(func() (any, error) {
			item, err := c.providerTypeService.GetByID(ctx, artificialSuperuser(), entityPath.id)
			if err != nil {
				return nil, err
			}
			if item.Infra.ID != c.currentInfraID {
				return nil, meta.NewAuthorizationError("access denied")
			}
			return item, nil
		})
	case entityPath.isSameType(providerListPath):
		return c.callInfraListService(
			entityPath.id,
			queryOptions,
			&queryparams.ProviderQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.providerService.List(ctx, artificialSuperuser(), entityPath.id, opts...)
			},
		)
	case entityPath.isSameType(providerDetailPath):
		return callService(func() (any, error) {
			item, err := c.providerService.GetByID(ctx, artificialSuperuser(), entityPath.id)
			if err != nil {
				return nil, err
			}
			if item.Infra.ID != c.currentInfraID {
				return nil, meta.NewAuthorizationError("access denied")
			}
			return item, nil
		})
	case entityPath.isSameType(blockTemplateListPath):
		return c.callInfraListService(
			entityPath.id,
			queryOptions,
			&queryparams.BlockTemplateQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.blockTemplateService.List(ctx, artificialSuperuser(), entityPath.id, opts...)
			},
		)
	case entityPath.isSameType(blockTemplateDetailPath):
		return callService(func() (any, error) {
			item, err := c.blockTemplateService.GetByID(ctx, artificialSuperuser(), entityPath.id)
			if err != nil {
				return nil, err
			}
			if item.Infra.ID != c.currentInfraID {
				return nil, meta.NewAuthorizationError("access denied")
			}
			return item, nil
		})
	case entityPath.isSameType(blockListPath):
		return c.callScopeListService(
			entityPath.id,
			queryOptions,
			&queryparams.BlockQuery{},
			func(opts ...repository.QueryOption) (any, error) {
				return c.blockService.List(ctx, artificialSuperuser(), entityPath.id, opts...)
			},
		)
	case entityPath.isSameType(blockDetailPath):
		return callService(func() (any, error) {
			item, err := c.blockService.GetByID(ctx, artificialSuperuser(), entityPath.id)
			if err != nil {
				return nil, err
			}
			if item.Scope.ID != c.currentScopeID {
				return nil, meta.NewAuthorizationError("access denied")
			}
			return item, nil
		})
	default:
		return badAnswer(404, restapi.ErrorKindNotFound, "not found")
	}
}

func (c *ApiClient) callListService(
	ctx context.Context,
	queryOptions map[string]any,
	query queryparams.Query,
	callable func(opts ...repository.QueryOption) (any, error),
) api.APIAnswer {
	if caller, ok := user.UserFromContext(ctx); ok {
		query.SetCaller(caller)
	}
	opts, err := queryparams.OptionsFromMap(query, queryOptions)
	if err != nil {
		return badAnswer(400, restapi.ErrorKindMalformed, err.Error())
	}
	return callService(func() (any, error) {
		return callable(opts...)
	})
}

func (c *ApiClient) callInfraListService(
	infraID int64,
	queryOptions map[string]any,
	query queryparams.Query,
	callable func(opts ...repository.QueryOption) (any, error),
) api.APIAnswer {
	if infraID != c.currentInfraID {
		return badErrorAnswer(meta.NewAuthorizationError("access denied"))
	}
	opts, err := queryparams.OptionsFromMap(query, queryOptions)
	if err != nil {
		return badAnswer(400, restapi.ErrorKindMalformed, err.Error())
	}
	return callService(func() (any, error) {
		return callable(opts...)
	})
}

func (c *ApiClient) callScopeListService(
	scopeID int64,
	queryOptions map[string]any,
	query queryparams.Query,
	callable func(opts ...repository.QueryOption) (any, error),
) api.APIAnswer {
	if scopeID != c.currentScopeID {
		return badErrorAnswer(meta.NewAuthorizationError("access denied"))
	}
	opts, err := queryparams.OptionsFromMap(query, queryOptions)
	if err != nil {
		return badAnswer(400, restapi.ErrorKindMalformed, err.Error())
	}
	return callService(func() (any, error) {
		return callable(opts...)
	})
}

func artificialSuperuser() user.User {
	return user.User{IsSuperuser: true}
}

func badAnswer(code int, category meta.ErrorKind, errorMessage string) api.APIAnswer {
	apiErr := restapi.ApiError{
		Code:     code,
		Category: category,
		Detail:   errorMessage,
	}
	return badApiErrorAnswer(apiErr)
}

func badApiErrorAnswer(apiErr restapi.ApiError) api.APIAnswer {
	return api.APIAnswer{
		Ok:     false,
		Status: apiErr.Code,
		Data:   apiErr,
	}
}

func badErrorAnswer(err error) api.APIAnswer {
	return badApiErrorAnswer(restapi.NewApiError(err))
}

func goodAnswer(data any) api.APIAnswer {
	return api.APIAnswer{
		Ok:     true,
		Status: 200,
		Data:   data,
	}
}

func normalizePathParts(parts []string) []string {
	res := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			res = append(res, part)
		}
	}
	return res
}

func callService[T any](callable func() (T, error)) api.APIAnswer {
	res, err := callable()
	if err == nil {
		return goodAnswer(res)
	}
	return badErrorAnswer(err)
}
