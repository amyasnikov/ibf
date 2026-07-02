package infra

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var infraTenantCaller = user.User{ID: 1, IsSuperuser: true}

func TestInfraTenantService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	grantedToID := int64(20)
	defaultProviderID := int64(40)
	var created domaininfra.InfraTenant
	var ownerChecked bool
	uow := fakeInfraTenantUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", DedupLength: 3,
				}, now, now), nil
			},
		},
		teamRepo: fakeTenantTeamRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
				assert.Equal(t, grantedToID, id)
				return meta.NewMeta(team.Team{ID: id, ShortName: "APP"}, now, now), nil
			},
		},
		providerRepo: fakeTenantProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				assert.Equal(t, defaultProviderID, id)
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 10, Name: "core"})
				return item, nil
			},
		},
		tenantRepo: fakeInfraTenantRepo{
			createFunc: func(
				ctx context.Context,
				gotGrantedToID *int64,
				tenant domaininfra.InfraTenant,
			) (meta.WithMeta[domaininfra.InfraTenant], error) {
				assert.Equal(t, int64(10), tenant.Infra.ID)
				assert.NotNil(t, gotGrantedToID)
				assert.Equal(t, grantedToID, *gotGrantedToID)
				assert.NotNil(t, tenant.DefaultProvider)
				assert.Equal(t, defaultProviderID, tenant.DefaultProvider.ID)
				tenant.ID = 30
				created = tenant
				result := meta.NewMeta(tenant, now, now)
				result.SetLink("GrantedTo", meta.Link{ID: grantedToID, Name: "APP"})
				return result, nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{
			requireOwnerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				ownerChecked = true
				assert.Equal(t, int64(10), entity.GetID())
				return nil
			},
		},
	)

	res, err := svc.Create(ctx, infraTenantCaller, InfraTenantCreateRequest{
		InfraID:           10,
		Name:              "prod",
		Deduplicator:      "prd",
		GrantedToID:       &grantedToID,
		DefaultProviderID: &defaultProviderID,
	})
	assert.NoError(t, err)
	assert.True(t, ownerChecked)
	assert.Equal(t, int64(30), res.ID)
	assert.Equal(t, int64(10), res.Infra.ID)
	assert.Equal(t, "prod", res.Name)
	assert.Equal(t, "prod", created.Name)
	assert.Equal(t, "prd", created.Deduplicator)
	assert.Equal(t, defaultProviderID, created.DefaultProvider.ID)
}

func TestInfraTenantService_CreateValidatesDeduplicatorAgainstInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	uow := fakeInfraTenantUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", DedupLength: 4,
				}, now, now), nil
			},
		},
		tenantRepo: fakeInfraTenantRepo{},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	_, err := svc.Create(ctx, infraTenantCaller, InfraTenantCreateRequest{
		InfraID:      10,
		Name:         "prod",
		Deduplicator: "prd",
	})
	meta.AssertValidationErrorContains(t, err, "must be 4 characters")
}

func TestInfraTenantService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	diffAt := now.Add(-time.Minute)
	item := meta.NewMeta(domaininfra.InfraTenant{
		ID:           30,
		Name:         "prod",
		Deduplicator: "prd",
		Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
		State:        json.RawMessage(`{"serial":1}`),
		LastDiff:     "plan: 1 to add",
		LastDiffAt:   &diffAt,
	}, now, now)
	item.SetLink("GrantedTo", meta.Link{ID: 20, Name: "APP"})
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
				return 1, nil
			},
			getListFunc: func(
				ctx context.Context,
				opts ...repository.QueryOption,
			) ([]meta.WithMeta[domaininfra.InfraTenant], error) {
				return []meta.WithMeta[domaininfra.InfraTenant]{item}, nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	res, err := svc.List(ctx, repository.WithPage(1), repository.WithPageSize(20))
	assert.NoError(t, err)
	assert.Equal(t, 1, res.Total)
	assert.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].Infra.ID)
	assert.Equal(t, int64(20), res.Items[0].GrantedTo.ID)
	assert.Equal(t, "plan: 1 to add", res.Items[0].LastDiff)
	assert.Equal(t, &diffAt, res.Items[0].LastDiffAt)
	assert.Empty(t, res.Items[0].State)
	data, err := json.Marshal(res.Items[0])
	assert.NoError(t, err)
	assert.NotContains(t, string(data), `"state"`)
}

func TestInfraTenantService_GetByIDIncludesState(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name  string
		state json.RawMessage
		want  string
	}{
		{name: "stored", state: json.RawMessage(`{"serial":1}`), want: `{"serial":1}`},
		{name: "empty", want: `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			uow := fakeInfraTenantUoW{
				tenantRepo: fakeInfraTenantRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
						return meta.NewMeta(domaininfra.InfraTenant{
							ID:           id,
							Name:         "prod",
							Deduplicator: "prd",
							Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
							State:        tc.state,
						}, now, now), nil
					},
				},
			}
			svc := NewInfraTenantService(
				withInfraTenantUoW(uow, nil),
				withInfraTenantUoW(uow, nil),
				fakeTenantAuthorizer{},
			)

			res, err := svc.GetByID(ctx, 30)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.want, string(res.State))
			data, err := json.Marshal(res)
			assert.NoError(t, err)
			assert.Contains(t, string(data), `"state"`)
		})
	}
}

func TestInfraTenantService_UpdateClearsGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var gotGrantedToID *int64
	var updatedFields []repository.InfraTenantField
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				item := meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now)
				item.SetLink("GrantedTo", meta.Link{ID: 20, Name: "APP"})
				return item, nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				gotGrantedToID = grantedToID
				updatedFields = fields
				return nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)
	var request InfraTenantUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"granted_to":null}`), &request))

	err := svc.Update(ctx, infraTenantCaller, 30, request)
	assert.NoError(t, err)
	assert.Nil(t, gotGrantedToID)
	assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldGrantedTo}, updatedFields)
}

func TestInfraTenantService_UpdateSetsDefaultProvider(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var gotDefaultProviderID int64
	var updatedFields []repository.InfraTenantField
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				gotDefaultProviderID = tenant.DefaultProvider.ID
				updatedFields = fields
				return nil
			},
		},
		providerRepo: fakeTenantProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 10, Name: "core"})
				return item, nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)
	var request InfraTenantUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":40}`), &request))

	err := svc.Update(ctx, infraTenantCaller, 30, request)
	assert.NoError(t, err)
	assert.Equal(t, int64(40), gotDefaultProviderID)
	assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldDefaultProvider}, updatedFields)
}

func TestInfraTenantService_UpdateClearsDefaultProvider(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	cleared := false
	var updatedFields []repository.InfraTenantField
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:              id,
					Name:            "prod",
					Deduplicator:    "prd",
					Infra:           domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					DefaultProvider: &domainprovider.Provider{ID: 40, Name: "aws-main"},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				cleared = tenant.DefaultProvider == nil
				updatedFields = fields
				return nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)
	var request InfraTenantUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":null}`), &request))

	err := svc.Update(ctx, infraTenantCaller, 30, request)
	assert.NoError(t, err)
	assert.True(t, cleared)
	assert.Equal(t, []repository.InfraTenantField{repository.InfraTenantFieldDefaultProvider}, updatedFields)
}

func TestInfraTenantService_UpdateRejectsDefaultProviderFromAnotherInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	updated := false
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				updated = true
				return nil
			},
		},
		providerRepo: fakeTenantProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 99, Name: "edge"})
				return item, nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)
	var request InfraTenantUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":40}`), &request))

	err := svc.Update(ctx, infraTenantCaller, 30, request)
	meta.AssertValidationErrorContains(t, err, "provider does not belong to tenant infra")
	assert.False(t, updated)
}

func TestInfraTenantService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	err := svc.Update(ctx, infraTenantCaller, 30, InfraTenantUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes")
}

func TestInfraTenantService_UpdateRejectsLockedTenant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	updated := false
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			getTenantLockFunc: func(ctx context.Context, tenantID int64) (domaininfra.TenantLock, error) {
				assert.Equal(t, int64(30), tenantID)
				return domaininfra.NewTenantLock(
					tenantID,
					infraTenantCaller.ID,
					new(int64(11)),
					domaininfra.TenantLockReasonApply,
				), nil
			},
			updateFunc: func(
				ctx context.Context,
				grantedToID *int64,
				tenant domaininfra.InfraTenant,
				fields ...repository.InfraTenantField,
			) error {
				updated = true
				return nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)
	name := "dev"

	err := svc.Update(ctx, infraTenantCaller, 30, InfraTenantUpdateRequest{Name: &name})

	assertEntityLockedError(t, err)
	assert.False(t, updated)
}

func TestInfraTenantService_DeleteRejectsLockedTenant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	deleted := false
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			getTenantLockFunc: func(ctx context.Context, tenantID int64) (domaininfra.TenantLock, error) {
				assert.Equal(t, int64(30), tenantID)
				return domaininfra.NewTenantLock(
					tenantID,
					infraTenantCaller.ID,
					new(int64(11)),
					domaininfra.TenantLockReasonApply,
				), nil
			},
			deleteFunc: func(ctx context.Context, id int64) error {
				deleted = true
				return nil
			},
		},
	}
	svc := NewInfraTenantService(
		withInfraTenantUoW(uow, nil),
		withInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	err := svc.Delete(ctx, infraTenantCaller, 30)

	assertEntityLockedError(t, err)
	assert.False(t, deleted)
}

type expectedError interface {
	ErrorKind() meta.ErrorKind
}

func assertEntityLockedError(t *testing.T, err error) {
	t.Helper()

	var e expectedError
	if assert.ErrorAs(t, err, &e) {
		assert.Equal(t, meta.ErrorKindEntityLocked, e.ErrorKind())
	}
}
