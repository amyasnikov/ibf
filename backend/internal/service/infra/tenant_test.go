package infra

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
		tenantRepo: fakeInfraTenantRepo{
			createFunc: func(
				ctx context.Context,
				gotGrantedToID *int64,
				tenant domaininfra.InfraTenant,
			) (meta.WithMeta[domaininfra.InfraTenant], error) {
				assert.Equal(t, int64(10), tenant.Infra.ID)
				assert.NotNil(t, gotGrantedToID)
				assert.Equal(t, grantedToID, *gotGrantedToID)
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
		InfraID:      10,
		Name:         "prod",
		Deduplicator: "prd",
		GrantedToID:  &grantedToID,
	})
	assert.NoError(t, err)
	assert.True(t, ownerChecked)
	assert.Equal(t, int64(30), res.ID)
	assert.Equal(t, int64(10), res.Infra.ID)
	assert.Equal(t, "prod", res.Name)
	assert.Equal(t, "prod", created.Name)
	assert.Equal(t, "prd", created.Deduplicator)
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
	item := meta.NewMeta(domaininfra.InfraTenant{
		ID:           30,
		Name:         "prod",
		Deduplicator: "prd",
		Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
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
}

func TestInfraTenantService_UpdateClearsGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var gotGrantedToID *int64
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
			updateFunc: func(ctx context.Context, grantedToID *int64, tenant domaininfra.InfraTenant) error {
				gotGrantedToID = grantedToID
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
			ensureTenantLockFunc: func(ctx context.Context, tenantID int64) error {
				assert.Equal(t, int64(30), tenantID)
				return meta.NewEntityLockedError(
					meta.EntityTypeInfraTenant,
					30,
					infraTenantCaller.ID,
					nil,
					string(domaininfra.TenantLockReasonApply),
					time.Now().UTC(),
					time.Now().UTC().Add(domaininfra.DefaultTenantLockTTL),
				)
			},
			updateFunc: func(ctx context.Context, grantedToID *int64, tenant domaininfra.InfraTenant) error {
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
			ensureTenantLockFunc: func(ctx context.Context, tenantID int64) error {
				assert.Equal(t, int64(30), tenantID)
				return meta.NewEntityLockedError(
					meta.EntityTypeInfraTenant,
					30,
					infraTenantCaller.ID,
					nil,
					string(domaininfra.TenantLockReasonApply),
					time.Now().UTC(),
					time.Now().UTC().Add(domaininfra.DefaultTenantLockTTL),
				)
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
