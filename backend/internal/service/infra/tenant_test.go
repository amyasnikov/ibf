package infra

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var infraTenantCaller = user.User{ID: 1, Username: "admin", IsSuperuser: true}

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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		State:        json.RawMessage(`{"serial":1}`),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	res, err := svc.List(ctx, repository.WithPage(1), repository.WithPageSize(20))
	assert.NoError(t, err)
	assert.Equal(t, 1, res.Total)
	assert.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].Infra.ID)
	assert.Equal(t, int64(20), res.Items[0].GrantedTo.ID)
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
				fakeWithInfraTenantUoW(uow, nil),
				fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
	lockingJobID := int64(11)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					LockedByJob:  meta.Link{ID: lockingJobID},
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
		jobRepo: fakeInfraTenantJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
			},
		},
	}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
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
	lockingJobID := int64(11)
	uow := fakeInfraTenantUoW{
		tenantRepo: fakeInfraTenantRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
				return meta.NewMeta(domaininfra.InfraTenant{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					LockedByJob:  meta.Link{ID: lockingJobID},
				}, now, now), nil
			},
			deleteFunc: func(ctx context.Context, id int64) error {
				deleted = true
				return nil
			},
		},
		jobRepo: fakeInfraTenantJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
			},
		},
	}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	err := svc.Delete(ctx, infraTenantCaller, 30)

	assertEntityLockedError(t, err)
	assert.False(t, deleted)
}

func TestInfraTenantService_ScheduleCalcDiffPreservesBlockIDs(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name     string
		blockIDs []int64
		wantNil  bool
	}{
		{name: "nil", wantNil: true},
		{name: "empty", blockIDs: []int64{}},
		{name: "targeted", blockIDs: []int64{10, 20}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := fakeInfraTenantRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
					return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
				},
			}
			var captured portsjobrunner.JobArgs
			var capturedStarter meta.Link
			var capturedOwnerTeams []int64
			runner := fakeJobRunner{
				runJobWithMetaFunc: func(
					ctx context.Context, starter meta.Link, ownerTeams []int64, args portsjobrunner.JobArgs,
				) (domainjob.Job, error) {
					capturedStarter = starter
					capturedOwnerTeams = ownerTeams
					captured = args
					return domainjob.Job{
						ID:       42,
						Workflow: domainjob.WorkflowCalcDiff,
						Status:   domainjob.JobStatusPending,
					}, nil
				},
			}
			authorized := false
			uow := fakeInfraTenantUoW{
				tenantRepo: repo,
				jobRunner:  runner,
				permissionRepo: fakeTenantOwnerTeamRepo{
					ownerTeamID: 10, granteeTeamID: 20,
				},
			}
			svc := NewInfraTenantService(
				fakeWithInfraTenantUoW(uow, nil),
				fakeWithInfraTenantUoW(uow, nil),
				fakeTenantAuthorizer{
					requireTenantGranteeFunc: func(
						ctx context.Context,
						repo repository.PermissionRepository,
						caller user.User,
						entity authz.Entity,
						opts ...authz.AuthorizerOption,
					) error {
						authorized = true
						assert.Equal(t, int64(30), entity.GetID())
						return nil
					},
				},
			)

			res, err := svc.ScheduleCalcDiff(ctx, infraTenantCaller, 30, tc.blockIDs)

			assert.NoError(t, err)
			assert.True(t, authorized)
			assert.Equal(t, int64(42), res.ID)
			assert.Equal(t, string(domainjob.WorkflowCalcDiff), res.Workflow)
			assert.Equal(t, meta.Link{ID: 1, Name: "admin"}, capturedStarter)
			assert.Equal(t, []int64{10, 20}, capturedOwnerTeams)
			args, ok := captured.(*CalcDiffArgs)
			require.True(t, ok)
			assert.Equal(t, int64(30), args.TenantID)
			if tc.wantNil {
				assert.Nil(t, args.BlockIDs)
			} else {
				assert.Equal(t, tc.blockIDs, args.BlockIDs)
			}
		})
	}
}

func TestTenantJobOwnerTeamsOmitsMissingAndDuplicateGrantee(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		granteeID int64
	}{
		{name: "missing"},
		{name: "same as owner", granteeID: 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			teams, err := tenantJobOwnerTeams(
				context.Background(),
				fakeTenantOwnerTeamRepo{ownerTeamID: 10, granteeTeamID: test.granteeID},
				30,
			)
			assert.NoError(t, err)
			assert.Equal(t, []int64{10}, teams)
		})
	}
}

func TestInfraTenantService_ScheduleApplyPlanned(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraTenantRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
			return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
		},
	}
	var captured portsjobrunner.JobArgs
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			captured = args
			return domainjob.Job{
				ID:       43,
				Workflow: domainjob.WorkflowApplyPlanned,
				Status:   domainjob.JobStatusPending,
			}, nil
		},
	}
	uow := fakeInfraTenantUoW{
		tenantRepo: repo,
		jobRunner:  runner,
		jobRepo: fakeInfraTenantJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, []int64{10, 20}), nil
		}},
	}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	res, err := svc.ScheduleApplyPlanned(ctx, infraTenantCaller, 30, 42)

	assert.NoError(t, err)
	assert.Equal(t, int64(43), res.ID)
	assert.Equal(t, string(domainjob.WorkflowApplyPlanned), res.Workflow)
	args, ok := captured.(*ApplyArgs)
	require.True(t, ok)
	assert.Equal(t, int64(30), args.TenantID)
	assert.Equal(t, []int64{10, 20}, args.BlockIDs)
	assert.Equal(t, int64(42), args.PlanJobID)
	assert.Equal(t, []byte("digest"), args.Digest)
}

func TestInfraTenantService_ScheduleApplyPlannedRejectsUnauthorized(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraTenantRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
			return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
		},
	}
	ranJob := false
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			ranJob = true
			return domainjob.Job{}, nil
		},
	}
	uow := fakeInfraTenantUoW{tenantRepo: repo, jobRunner: runner}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{
			requireTenantGranteeFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				return meta.NewAuthorizationError("nope")
			},
		},
	)

	_, err := svc.ScheduleApplyPlanned(ctx, infraTenantCaller, 30, 42)

	assert.ErrorContains(t, err, "nope")
	assert.False(t, ranJob)
}

func TestInfraTenantService_ScheduleApplyPlannedRejectsLockedTenant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	lockingJobID := int64(11)
	repo := fakeInfraTenantRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
			return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
		},
		lockForScheduleFunc: func(ctx context.Context, tenantID int64) (*int64, error) {
			return &lockingJobID, nil
		},
	}
	ranJob := false
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			ranJob = true
			return domainjob.Job{}, nil
		},
	}
	uow := fakeInfraTenantUoW{
		tenantRepo: repo,
		jobRunner:  runner,
		jobRepo: fakeInfraTenantJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, nil), nil
		}},
	}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	_, err := svc.ScheduleApplyPlanned(ctx, infraTenantCaller, 30, 42)

	assertEntityLockedError(t, err)
	assert.False(t, ranJob)
}

func TestInfraTenantService_ScheduleApplyPlannedPropagatesJobRunnerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraTenantRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraTenant], error) {
			return meta.NewMeta(domaininfra.InfraTenant{ID: id, Name: "prod"}, now, now), nil
		},
	}
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeInfraTenantUoW{
		tenantRepo: repo,
		jobRunner:  runner,
		jobRepo: fakeInfraTenantJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, nil), nil
		}},
	}
	svc := NewInfraTenantService(
		fakeWithInfraTenantUoW(uow, nil),
		fakeWithInfraTenantUoW(uow, nil),
		fakeTenantAuthorizer{},
	)

	_, err := svc.ScheduleApplyPlanned(ctx, infraTenantCaller, 30, 42)

	assert.ErrorContains(t, err, "runner failed")
}

func TestPlannedApplyArgsRejectsInvalidPlanJob(t *testing.T) {
	t.Parallel()

	valid := completedDiffJob(42, 30, nil)
	tests := []struct {
		name string
		job  domainjob.Job
		err  error
	}{
		{name: "missing", err: repository.ErrNotFound},
		{
			name: "failed",
			job:  domainjob.Job{ID: 42, Workflow: domainjob.WorkflowCalcDiff, Status: domainjob.JobStatusFailed},
		},
		{
			name: "not a diff",
			job:  domainjob.Job{ID: 42, Workflow: domainjob.WorkflowApplyPlanned, Status: domainjob.JobStatusCompleted},
		},
		{name: "wrong tenant", job: completedDiffJob(42, 31, nil)},
		{name: "malformed output", job: func() domainjob.Job {
			job := valid
			job.Output = []byte(`{`)
			return job
		}()},
		{name: "missing digest", job: func() domainjob.Job {
			job := valid
			job.Output = []byte(`{}`)
			return job
		}()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := plannedApplyArgs(context.Background(), fakeInfraTenantJobRepo{
				getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
					return tc.job, tc.err
				},
			}, 30, 42)
			assert.Error(t, err)
		})
	}
}

func completedDiffJob(id, tenantID int64, blockIDs []int64) domainjob.Job {
	args, _ := json.Marshal(CalcDiffArgs{TenantID: tenantID, BlockIDs: blockIDs})
	output, _ := json.Marshal(DiffJobOutput{Digest: []byte("digest")})
	return domainjob.Job{
		ID:        id,
		Workflow:  domainjob.WorkflowCalcDiff,
		Status:    domainjob.JobStatusCompleted,
		Arguments: args,
		Output:    output,
	}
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
