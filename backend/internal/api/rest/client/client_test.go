package client

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	restapi "github.com/amyasnikov/iacinator/internal/api/rest"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

func assertSearch(t *testing.T, got *repository.SearchQuery, fields []string, value string) {
	t.Helper()
	if got == nil {
		t.Fatal("expected search, got nil")
	}
	if !reflect.DeepEqual(got.Fields, fields) || got.Value != value {
		t.Fatalf("search\ngot  %#v\nwant fields=%#v value=%q", got, fields, value)
	}
}

func TestApiClient_PublicInfraListParsesQuery(t *testing.T) {
	c := New(Config{
		InfraService: fakeInfraService{
			listFunc: func(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.Infra], error) {
				spec := repository.NewQuerySpec(opts...)
				if spec.Page != 2 || spec.PageSize != 10 {
					t.Fatalf("page/size: got %+v", spec)
				}
				assertSearch(t, spec.Search, []string{"name"}, "prod")
				if len(spec.Filters) != 0 {
					t.Fatalf("expected no filters, got %#v", spec.Filters)
				}
				return service.NewListContainer(1, 2, 10, []infra.Infra{{ID: 1}}), nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras?ignored=true", map[string]any{
		"page": 2,
		"size": "10",
		"q":    "prod",
	})

	if !answer.Ok || answer.Status != 200 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestCallServiceDeletionBlockedError(t *testing.T) {
	answer := callService(func() (any, error) {
		return nil, meta.NewDeletionBlockedError("data source is used")
	})

	assert.False(t, answer.Ok)
	assert.Equal(t, 409, answer.Status)
	assert.Equal(t, restapi.ApiError{
		Code:     409,
		Category: meta.ErrorKindDeletionBlocked,
		Detail:   "data source is used",
	}, answer.Data)
}

func TestApiClient_PublicTenantDetail(t *testing.T) {
	c := New(Config{
		TenantService: fakeTenantService{
			getByIDFunc: func(ctx context.Context, id int64) (infra.InfraTenant, error) {
				if id != 3 {
					t.Fatalf("id: got %d", id)
				}
				return infra.InfraTenant{
					InfraTenantListItem: infra.InfraTenantListItem{ID: id, Infra: meta.Link{ID: 7}},
				}, nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/tenants/3", nil)

	if !answer.Ok || answer.Status != 200 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_InfraScopedProviderList(t *testing.T) {
	called := false
	c := New(Config{
		CurrentInfraID: 7,
		ProviderService: fakeProviderService{
			listFunc: func(
				ctx context.Context,
				caller user.User,
				infraID int64,
				opts ...repository.QueryOption,
			) (service.ListContainer[provider.ProviderListItem], error) {
				called = true
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if infraID != 7 {
					t.Fatalf("infraID: got %d", infraID)
				}
				spec := repository.NewQuerySpec(opts...)
				if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-provider_type_id" {
					t.Fatalf("order: %#v", spec.OrderBy)
				}
				want := []repository.Filter{{Field: "provider_type_id", Op: repository.OpEq, Value: int64(2)}}
				if !reflect.DeepEqual(spec.Filters, want) {
					t.Fatalf("filters\ngot  %#v\nwant %#v", spec.Filters, want)
				}
				return service.NewListContainer(1, 1, 50, []provider.ProviderListItem{{ID: 1}}), nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras/7/providers", map[string]any{
		"provider_type": 2,
		"sort":          "-provider_type",
	})

	if !answer.Ok || answer.Status != 200 {
		t.Fatalf("answer: %#v", answer)
	}
	if !called {
		t.Fatal("expected provider service call")
	}
}

func TestApiClient_InfraScopedProviderListWrongInfra(t *testing.T) {
	called := false
	c := New(Config{
		CurrentInfraID: 7,
		ProviderService: fakeProviderService{
			listFunc: func(
				context.Context,
				user.User,
				int64,
				...repository.QueryOption,
			) (service.ListContainer[provider.ProviderListItem], error) {
				called = true
				return service.ListContainer[provider.ProviderListItem]{}, nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras/8/providers", nil)

	if answer.Ok || answer.Status != 403 {
		t.Fatalf("answer: %#v", answer)
	}
	if called {
		t.Fatal("service should not be called")
	}
}

func TestApiClient_ProviderDetailPostChecksInfra(t *testing.T) {
	c := New(Config{
		CurrentInfraID: 7,
		ProviderService: fakeProviderService{
			getByIDFunc: func(ctx context.Context, caller user.User, id int64) (provider.Provider, error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if id != 11 {
					t.Fatalf("id: got %d", id)
				}
				return provider.Provider{
					ProviderListItem: provider.ProviderListItem{ID: id, Infra: meta.Link{ID: 7}},
				}, nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/providers/11", nil)

	if !answer.Ok || answer.Status != 200 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_ProviderDetailWrongInfra(t *testing.T) {
	c := New(Config{
		CurrentInfraID: 7,
		ProviderService: fakeProviderService{
			getByIDFunc: func(context.Context, user.User, int64) (provider.Provider, error) {
				return provider.Provider{
					ProviderListItem: provider.ProviderListItem{ID: 11, Infra: meta.Link{ID: 8}},
				}, nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/providers/11", nil)

	if answer.Ok || answer.Status != 403 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_ProviderTypeListAndDetail(t *testing.T) {
	c := New(Config{
		CurrentInfraID: 7,
		ProviderTypeService: fakeProviderTypeService{
			listFunc: func(
				ctx context.Context,
				caller user.User,
				infraID int64,
				opts ...repository.QueryOption,
			) (service.ListContainer[provider.ProviderTypeListItem], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if infraID != 7 {
					t.Fatalf("infraID: got %d", infraID)
				}
				return service.NewListContainer(1, 1, 50, []provider.ProviderTypeListItem{{ID: 1}}), nil
			},
			getByIDFunc: func(ctx context.Context, caller user.User, id int64) (provider.ProviderType, error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if id != 4 {
					t.Fatalf("id: got %d", id)
				}
				return provider.ProviderType{
					ProviderTypeListItem: provider.ProviderTypeListItem{ID: id, Infra: meta.Link{ID: 7}},
				}, nil
			},
		},
	})

	listAnswer := c.Get(context.Background(), "/api/v1/infras/7/providertypes", nil)
	if !listAnswer.Ok || listAnswer.Status != 200 {
		t.Fatalf("list answer: %#v", listAnswer)
	}
	detailAnswer := c.Get(context.Background(), "/api/v1/providertypes/4", nil)
	if !detailAnswer.Ok || detailAnswer.Status != 200 {
		t.Fatalf("detail answer: %#v", detailAnswer)
	}
}

func TestApiClient_BlockTemplateListAndDetail(t *testing.T) {
	c := New(Config{
		CurrentInfraID: 7,
		BlockTemplateService: fakeBlockTemplateService{
			listFunc: func(
				ctx context.Context,
				caller user.User,
				infraID int64,
				opts ...repository.QueryOption,
			) (service.ListContainer[block.BlockTemplateListItem], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if infraID != 7 {
					t.Fatalf("infraID: got %d", infraID)
				}
				return service.NewListContainer(1, 1, 50, []block.BlockTemplateListItem{{ID: 1}}), nil
			},
			getByIDFunc: func(ctx context.Context, caller user.User, id int64) (block.BlockTemplate, error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if id != 5 {
					t.Fatalf("id: got %d", id)
				}
				return block.BlockTemplate{ID: id, Infra: meta.Link{ID: 7}}, nil
			},
		},
	})

	listAnswer := c.Get(context.Background(), "/api/v1/infras/7/blocktemplates", nil)
	if !listAnswer.Ok || listAnswer.Status != 200 {
		t.Fatalf("list answer: %#v", listAnswer)
	}
	detailAnswer := c.Get(context.Background(), "/api/v1/blocktemplates/5", nil)
	if !detailAnswer.Ok || detailAnswer.Status != 200 {
		t.Fatalf("detail answer: %#v", detailAnswer)
	}
}

func TestApiClient_BlockListByTenantTemplateAndDetail(t *testing.T) {
	c := New(Config{
		CurrentTenantID: 4,
		BlockService: fakeBlockService{
			listFunc: func(
				ctx context.Context,
				caller user.User,
				tenantID int64,
				opts ...repository.QueryOption,
			) (service.ListContainer[block.BlockListItem], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if tenantID != 4 {
					t.Fatalf("tenantID: got %d", tenantID)
				}
				spec := repository.NewQuerySpec(opts...)
				if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-name" {
					t.Fatalf("order: %#v", spec.OrderBy)
				}
				assertSearch(t, spec.Search, []string{"name"}, "network")
				if len(spec.Filters) != 0 {
					t.Fatalf("expected no filters, got %#v", spec.Filters)
				}
				return service.NewListContainer(1, 1, 50, []block.BlockListItem{{ID: 20}}), nil
			},
			listByTemplateFunc: func(
				ctx context.Context,
				caller user.User,
				templateID int64,
				opts ...repository.QueryOption,
			) (service.ListContainer[block.BlockListItem], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if templateID != 10 {
					t.Fatalf("templateID: got %d", templateID)
				}
				spec := repository.NewQuerySpec(opts...)
				want := []repository.Filter{{Field: "tenant_id", Op: repository.OpEq, Value: int64(4)}}
				if !reflect.DeepEqual(spec.Filters, want) {
					t.Fatalf("filters\ngot  %#v\nwant %#v", spec.Filters, want)
				}
				return service.NewListContainer(1, 1, 50, []block.BlockListItem{{ID: 21}}), nil
			},
			getByIDFunc: func(ctx context.Context, caller user.User, id int64) (block.Block, error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if id != 20 {
					t.Fatalf("id: got %d", id)
				}
				return block.Block{BlockListItem: block.BlockListItem{ID: id, Tenant: meta.Link{ID: 4}}}, nil
			},
		},
	})

	tenantListAnswer := c.Get(context.Background(), "/api/v1/tenants/4/blocks", map[string]any{
		"q":    "network",
		"sort": "-name",
	})
	if !tenantListAnswer.Ok || tenantListAnswer.Status != 200 {
		t.Fatalf("tenant list answer: %#v", tenantListAnswer)
	}
	templateListAnswer := c.Get(context.Background(), "/api/v1/blocktemplates/10/blocks", nil)
	assert.False(t, templateListAnswer.Ok, "must not be ok due to 404")
	assert.Equal(t, 404, templateListAnswer.Status, "list by template is not available in api client")
	detailAnswer := c.Get(context.Background(), "/api/v1/blocks/20", nil)
	if !detailAnswer.Ok || detailAnswer.Status != 200 {
		t.Fatalf("detail answer: %#v", detailAnswer)
	}
}

func TestApiClient_BlockAccessDeniedOutsideTenant(t *testing.T) {
	c := New(Config{
		CurrentTenantID: 4,
		BlockService: fakeBlockService{
			listFunc: func(context.Context, user.User, int64, ...repository.QueryOption) (
				service.ListContainer[block.BlockListItem],
				error,
			) {
				t.Fatal("service should not be called for wrong tenant list")
				return service.ListContainer[block.BlockListItem]{}, nil
			},
			getByIDFunc: func(context.Context, user.User, int64) (block.Block, error) {
				return block.Block{BlockListItem: block.BlockListItem{ID: 20, Tenant: meta.Link{ID: 5}}}, nil
			},
		},
	})

	listAnswer := c.Get(context.Background(), "/api/v1/tenants/5/blocks", nil)
	if listAnswer.Ok || listAnswer.Status != 403 {
		t.Fatalf("list answer: %#v", listAnswer)
	}
	detailAnswer := c.Get(context.Background(), "/api/v1/blocks/20", nil)
	if detailAnswer.Ok || detailAnswer.Status != 403 {
		t.Fatalf("detail answer: %#v", detailAnswer)
	}
}

func TestApiClient_InvalidPath(t *testing.T) {
	c := New(Config{})

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{name: "bad prefix", path: "/v1/infras", status: 400},
		{name: "zero id", path: "/api/v1/infras/0", status: 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer := c.Get(context.Background(), tt.path, nil)
			if answer.Ok || answer.Status != tt.status {
				t.Fatalf("answer: %#v", answer)
			}
		})
	}
}

func TestApiClient_QueryValidationError(t *testing.T) {
	c := New(Config{
		InfraService: fakeInfraService{
			listFunc: func(context.Context, ...repository.QueryOption) (service.ListContainer[infra.Infra], error) {
				t.Fatal("service should not be called")
				return service.ListContainer[infra.Infra]{}, nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras", map[string]any{"sort": "bad"})

	if answer.Ok || answer.Status != 400 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_ServiceNotFoundMapsTo404(t *testing.T) {
	c := New(Config{
		InfraService: fakeInfraService{
			getByIDFunc: func(context.Context, int64) (infra.Infra, error) {
				return infra.Infra{}, repository.ErrNotFound
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras/1", nil)

	if answer.Ok || answer.Status != 404 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_QueryLimit(t *testing.T) {
	c := New(Config{
		QueryLimit: 1,
		InfraService: fakeInfraService{
			listFunc: func(context.Context, ...repository.QueryOption) (service.ListContainer[infra.Infra], error) {
				return service.NewListContainer(0, 1, 50, []infra.Infra{}), nil
			},
		},
	})

	first := c.Get(context.Background(), "/api/v1/infras", nil)
	if !first.Ok || first.Status != 200 {
		t.Fatalf("first answer: %#v", first)
	}
	second := c.Get(context.Background(), "/api/v1/infras", nil)
	if second.Ok || second.Status != 429 {
		t.Fatalf("second answer: %#v", second)
	}
}

type fakeInfraService struct {
	listFunc    func(context.Context, ...repository.QueryOption) (service.ListContainer[infra.Infra], error)
	getByIDFunc func(context.Context, int64) (infra.Infra, error)
}

func (f fakeInfraService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (service.ListContainer[infra.Infra], error) {
	if f.listFunc == nil {
		return service.ListContainer[infra.Infra]{}, errors.New("unexpected infra list call")
	}
	return f.listFunc(ctx, opts...)
}

func (f fakeInfraService) GetByID(ctx context.Context, id int64) (infra.Infra, error) {
	if f.getByIDFunc == nil {
		return infra.Infra{}, errors.New("unexpected infra get call")
	}
	return f.getByIDFunc(ctx, id)
}

type fakeTenantService struct {
	listFunc    func(context.Context, ...repository.QueryOption) (service.ListContainer[infra.InfraTenantListItem], error)
	getByIDFunc func(context.Context, int64) (infra.InfraTenant, error)
}

func (f fakeTenantService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (service.ListContainer[infra.InfraTenantListItem], error) {
	if f.listFunc == nil {
		return service.ListContainer[infra.InfraTenantListItem]{}, errors.New("unexpected tenant list call")
	}
	return f.listFunc(ctx, opts...)
}

func (f fakeTenantService) GetByID(ctx context.Context, id int64) (infra.InfraTenant, error) {
	if f.getByIDFunc == nil {
		return infra.InfraTenant{}, errors.New("unexpected tenant get call")
	}
	return f.getByIDFunc(ctx, id)
}

type fakeProviderService struct {
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[provider.ProviderListItem], error)
	getByIDFunc func(context.Context, user.User, int64) (provider.Provider, error)
}

func (f fakeProviderService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[provider.ProviderListItem], error) {
	if f.listFunc == nil {
		return service.ListContainer[provider.ProviderListItem]{}, errors.New("unexpected provider list call")
	}
	return f.listFunc(ctx, caller, infraID, opts...)
}

func (f fakeProviderService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (provider.Provider, error) {
	if f.getByIDFunc == nil {
		return provider.Provider{}, errors.New("unexpected provider get call")
	}
	return f.getByIDFunc(ctx, caller, id)
}

type fakeProviderTypeService struct {
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[provider.ProviderTypeListItem], error)
	getByIDFunc func(context.Context, user.User, int64) (provider.ProviderType, error)
}

func (f fakeProviderTypeService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[provider.ProviderTypeListItem], error) {
	if f.listFunc == nil {
		return service.ListContainer[provider.ProviderTypeListItem]{}, errors.New("unexpected provider type list call")
	}
	return f.listFunc(ctx, caller, infraID, opts...)
}

func (f fakeProviderTypeService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (provider.ProviderType, error) {
	if f.getByIDFunc == nil {
		return provider.ProviderType{}, errors.New("unexpected provider type get call")
	}
	return f.getByIDFunc(ctx, caller, id)
}

type fakeBlockTemplateService struct {
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[block.BlockTemplateListItem], error)
	getByIDFunc func(context.Context, user.User, int64) (block.BlockTemplate, error)
}

func (f fakeBlockTemplateService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[block.BlockTemplateListItem], error) {
	if f.listFunc == nil {
		return service.ListContainer[block.BlockTemplateListItem]{}, errors.New("unexpected block template list call")
	}
	return f.listFunc(ctx, caller, infraID, opts...)
}

func (f fakeBlockTemplateService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (block.BlockTemplate, error) {
	if f.getByIDFunc == nil {
		return block.BlockTemplate{}, errors.New("unexpected block template get call")
	}
	return f.getByIDFunc(ctx, caller, id)
}

type fakeBlockService struct {
	listFunc           func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[block.BlockListItem], error)
	listByTemplateFunc func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[block.BlockListItem], error)
	getByIDFunc        func(context.Context, user.User, int64) (block.Block, error)
}

func (f fakeBlockService) List(
	ctx context.Context,
	caller user.User,
	tenantID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[block.BlockListItem], error) {
	if f.listFunc == nil {
		return service.ListContainer[block.BlockListItem]{}, errors.New("unexpected block list call")
	}
	return f.listFunc(ctx, caller, tenantID, opts...)
}

func (f fakeBlockService) ListByTemplate(
	ctx context.Context,
	caller user.User,
	templateID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[block.BlockListItem], error) {
	if f.listByTemplateFunc == nil {
		return service.ListContainer[block.BlockListItem]{}, errors.New("unexpected block list by template call")
	}
	return f.listByTemplateFunc(ctx, caller, templateID, opts...)
}

func (f fakeBlockService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (block.Block, error) {
	if f.getByIDFunc == nil {
		return block.Block{}, errors.New("unexpected block get call")
	}
	return f.getByIDFunc(ctx, caller, id)
}
