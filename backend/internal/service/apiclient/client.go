package apiclient

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/api"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

type ApiClient struct {
	currentInfraID  int64
	currentTenantID int64
	queryCount      uint
	queryLimit      uint

	blockTemplateService block.BlockTemplateService
	tenantService        infra.InfraTenantService
	infraService         infra.InfraService
	providerService      provider.ProviderService
	providerTypeService  provider.ProviderTypeService
	blockService         any // TODO: replace with service
}

func (c *ApiClient) Get(ctx context.Context, path string, queryOptions map[string]any) api.APIAnswer {
	if c.queryCount > c.queryLimit {
		return badAnswer(429, fmt.Sprintf("too many requests. No more than %d are allowed", c.queryCount))
	}
	defer func() { c.queryCount += 1 }()
	path, found := strings.CutPrefix(path, "/api/v1/")
	if !found {
		return badAnswer(400, "path must start with /api/v1/")
	}
	pathParts := strings.SplitN(path, "?", 1)
	path = pathParts[0]
	pathParts = normalizePathParts(strings.Split(path, "/"))
	entityPath, err := newPath(pathParts)
	if err != nil {
		badAnswer(404, "not found")
	}
	return c.callService(ctx, entityPath, queryOptions)
}

func (c *ApiClient) callService(ctx context.Context, entityPath path, queryOptions map[string]any) api.APIAnswer {
	if entityPath.isSameType(infraDetailPath) {
		return callService(func() (infra.Infra, error) {
			return c.infraService.GetByID(ctx, entityPath.id)
		})
	}
}

func badAnswer(code uint, errorMessage string) api.APIAnswer {
	return api.APIAnswer{
		Ok:     false,
		Status: code,
		Data:   map[string]string{"error": errorMessage},
	}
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
	if errors.Is(err, context.Canceled) {
		return badAnswer(400, "request canceled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return badAnswer(408, "request timed out")
	}
	if errors.Is(err, repository.ErrNotFound) {
		return badAnswer(404, "not found")
	}
	if e, ok := err.(expectedError); ok {
		if e.ErrorKind() == meta.ErrorKindAuthorization {
			return badAnswer(403, "access denied")
		}
	}
	return badAnswer(500, err.Error())
}
