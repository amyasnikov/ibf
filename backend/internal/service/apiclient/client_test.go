package apiclient

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/provider"
)

func TestApiClient_PublicInfraListParsesQuery(t *testing.T) {
	c := New(Config{
		InfraService: fakeInfraService{
			listFunc: func(ctx context.Context, opts ...repository.QueryOption) (service.ListContainer[infra.Infra], error) {
				spec := repository.NewQuerySpec(opts...)
				if spec.Page != 2 || spec.PageSize != 10 {
					t.Fatalf("page/size: got %+v", spec)
				}
				want := []repository.Filter{{Field: "name", Op: repository.OpLike, Value: "prod"}}
				if !reflect.DeepEqual(spec.Filters, want) {
					t.Fatalf("filters\ngot  %#v\nwant %#v", spec.Filters, want)
				}
				return service.NewListContainer(1, 2, 10, []infra.Infra{{ID: 1}}), nil
			},
		},
	})

	answer := c.Get(context.Background(), "/api/v1/infras?ignored=true", map[string]any{
		"page": 2,
		"size": "10",
		"name": "prod",
	})

	if !answer.Ok || answer.Status != 200 {
		t.Fatalf("answer: %#v", answer)
	}
}

func TestApiClient_PublicTenantDetail(t *testing.T) {
	c := New(Config{
		TenantService: fakeTenantService{
			getByIDFunc: func(ctx context.Context, id int64) (infra.InfraTenant, error) {
				if id != 3 {
					t.Fatalf("id: got %d", id)
				}
				return infra.InfraTenant{ID: id, Infra: meta.Link{ID: 7}}, nil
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
			) (service.ListContainer[provider.Provider], error) {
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
				return service.NewListContainer(1, 1, 50, []provider.Provider{{ID: 1}}), nil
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
			) (service.ListContainer[provider.Provider], error) {
				called = true
				return service.ListContainer[provider.Provider]{}, nil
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
				return provider.Provider{ID: id, Infra: meta.Link{ID: 7}}, nil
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
				return provider.Provider{ID: 11, Infra: meta.Link{ID: 8}}, nil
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
			) (service.ListContainer[provider.ProviderType], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if infraID != 7 {
					t.Fatalf("infraID: got %d", infraID)
				}
				return service.NewListContainer(1, 1, 50, []provider.ProviderType{{ID: 1}}), nil
			},
			getByIDFunc: func(ctx context.Context, caller user.User, id int64) (provider.ProviderType, error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if id != 4 {
					t.Fatalf("id: got %d", id)
				}
				return provider.ProviderType{ID: id, Infra: meta.Link{ID: 7}}, nil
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
			) (service.ListContainer[block.BlockTemplate], error) {
				if !caller.IsSuperuser {
					t.Fatal("expected artificial superuser")
				}
				if infraID != 7 {
					t.Fatalf("infraID: got %d", infraID)
				}
				return service.NewListContainer(1, 1, 50, []block.BlockTemplate{{ID: 1}}), nil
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

func TestApiClient_InvalidPathAndUnsupportedBlocks(t *testing.T) {
	c := New(Config{})

	tests := []struct {
		name   string
		path   string
		status uint
	}{
		{name: "bad prefix", path: "/v1/infras", status: 400},
		{name: "zero id", path: "/api/v1/infras/0", status: 404},
		{name: "blocks unsupported", path: "/api/v1/tenants/1/blocks", status: 404},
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
	listFunc    func(context.Context, ...repository.QueryOption) (service.ListContainer[infra.InfraTenant], error)
	getByIDFunc func(context.Context, int64) (infra.InfraTenant, error)
}

func (f fakeTenantService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (service.ListContainer[infra.InfraTenant], error) {
	if f.listFunc == nil {
		return service.ListContainer[infra.InfraTenant]{}, errors.New("unexpected tenant list call")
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
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[provider.Provider], error)
	getByIDFunc func(context.Context, user.User, int64) (provider.Provider, error)
}

func (f fakeProviderService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[provider.Provider], error) {
	if f.listFunc == nil {
		return service.ListContainer[provider.Provider]{}, errors.New("unexpected provider list call")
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
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[provider.ProviderType], error)
	getByIDFunc func(context.Context, user.User, int64) (provider.ProviderType, error)
}

func (f fakeProviderTypeService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[provider.ProviderType], error) {
	if f.listFunc == nil {
		return service.ListContainer[provider.ProviderType]{}, errors.New("unexpected provider type list call")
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
	listFunc    func(context.Context, user.User, int64, ...repository.QueryOption) (service.ListContainer[block.BlockTemplate], error)
	getByIDFunc func(context.Context, user.User, int64) (block.BlockTemplate, error)
}

func (f fakeBlockTemplateService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[block.BlockTemplate], error) {
	if f.listFunc == nil {
		return service.ListContainer[block.BlockTemplate]{}, errors.New("unexpected block template list call")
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
