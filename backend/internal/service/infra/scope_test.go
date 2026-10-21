package infra

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/infrabuf/internal/ports/jobrunner"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

var infraScopeCaller = user.User{ID: 1, Username: "admin", IsSuperuser: true}

func TestInfraScopeService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	grantedToID := int64(20)
	defaultProviderID := int64(40)
	var created domaininfra.InfraScope
	var ownerChecked bool
	uow := fakeInfraScopeUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", DedupLength: 3,
				}, now, now), nil
			},
		},
		teamRepo: fakeScopeTeamRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
				assert.Equal(t, grantedToID, id)
				return meta.NewMeta(team.Team{ID: id, ShortName: "APP"}, now, now), nil
			},
		},
		providerRepo: fakeScopeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				assert.Equal(t, defaultProviderID, id)
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 10, Name: "core"})
				return item, nil
			},
		},
		scopeRepo: fakeInfraScopeRepo{
			createFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
			) (meta.WithMeta[domaininfra.InfraScope], error) {
				assert.Equal(t, int64(10), scope.Infra.ID)
				assert.Equal(t, grantedToID, scope.GrantedTo.ID)
				assert.NotNil(t, scope.DefaultProvider)
				assert.Equal(t, defaultProviderID, scope.DefaultProvider.ID)
				scope.ID = 30
				created = scope
				return meta.NewMeta(scope, now, now), nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{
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

	res, err := svc.Create(ctx, infraScopeCaller, InfraScopeCreateRequest{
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

func TestInfraScopeService_CreateValidatesDeduplicatorAgainstInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	uow := fakeInfraScopeUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", DedupLength: 4,
				}, now, now), nil
			},
		},
		scopeRepo: fakeInfraScopeRepo{},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	_, err := svc.Create(ctx, infraScopeCaller, InfraScopeCreateRequest{
		InfraID:      10,
		Name:         "prod",
		Deduplicator: "prd",
	})
	meta.AssertValidationErrorContains(t, err, "must be 4 characters")
}

func TestInfraScopeService_CreateRecordsAuditWithInfraContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var recorded []domainaudit.Entry
	uow := fakeInfraScopeUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", DedupLength: 3, Team: meta.Link{ID: 7},
				}, now, now), nil
			},
		},
		scopeRepo: fakeInfraScopeRepo{
			createFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
			) (meta.WithMeta[domaininfra.InfraScope], error) {
				scope.ID = 30
				return meta.NewMeta(scope, now, now), nil
			},
		},
		permissionRepo: fakeScopeOwnerTeamRepo{ownerTeamID: 7, consumerTeamID: 9},
		auditRepo: fakeScopeAuditRepo{createFunc: func(_ context.Context, entry domainaudit.Entry) error {
			recorded = append(recorded, entry)
			return nil
		}},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	_, err := svc.Create(ctx, infraScopeCaller, InfraScopeCreateRequest{
		InfraID: 10, Name: "prod", Deduplicator: "prd",
	})
	require.NoError(t, err)
	require.Len(t, recorded, 1)
	entry := recorded[0]
	assert.Equal(t, domainaudit.ActionCreate, entry.Action)
	assert.Equal(t, meta.EntityLink{
		EntityType: meta.EntityTypeInfraScope, ID: 30, Name: "prod",
	}, entry.Object)
	assert.Equal(t, meta.EntityLink{
		EntityType: meta.EntityTypeInfra, ID: 10, Name: "core",
	}, entry.Context)
	assert.Equal(t, []int64{7}, entry.OwnerTeams)
	require.NotNil(t, entry.Diff)
	require.Len(t, entry.Diff.Changes, 1)
	assert.Equal(t, "add", entry.Diff.Changes[0].Op)
	assert.Equal(t, "/infra_scope/30", entry.Diff.Changes[0].Path)
}

func TestInfraScopeService_UpdateAndDeleteRecordAuditWithInfraContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var recorded []domainaudit.Entry
	uow := fakeInfraScopeUoW{
		infraRepo: fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{ID: id, Name: "core", Team: meta.Link{ID: 7}}, now, now), nil
			},
		},
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				return nil
			},
			getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
				return meta.NewDeletePreviewImpact(nil, nil), nil
			},
			deleteFunc: func(ctx context.Context, id int64) error { return nil },
		},
		permissionRepo: fakeScopeOwnerTeamRepo{ownerTeamID: 7, consumerTeamID: 9},
		auditRepo: fakeScopeAuditRepo{createFunc: func(_ context.Context, entry domainaudit.Entry) error {
			recorded = append(recorded, entry)
			return nil
		}},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	name := "renamed"
	require.NoError(t, svc.Update(ctx, infraScopeCaller, 30, InfraScopeUpdateRequest{Name: &name}))
	require.NoError(t, svc.Delete(ctx, infraScopeCaller, 30))

	require.Len(t, recorded, 2)
	infraContext := meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: 10, Name: "core"}
	for _, entry := range recorded {
		assert.Equal(t, infraContext, entry.Context)
		assert.Equal(t, meta.EntityTypeInfraScope, entry.Object.EntityType)
		assert.Equal(t, int64(30), entry.Object.ID)
		assert.Equal(t, []int64{7}, entry.OwnerTeams)
	}
	assert.Equal(t, domainaudit.ActionUpdate, recorded[0].Action)
	require.NotNil(t, recorded[0].Diff)
	require.Len(t, recorded[0].Diff.Changes, 1)
	assert.Equal(t, "/infra_scope/30/name", recorded[0].Diff.Changes[0].Path)
	assert.Equal(t, domainaudit.ActionDelete, recorded[1].Action)
}

func TestInfraScopeService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	item := meta.NewMeta(domaininfra.InfraScope{
		ID:           30,
		Name:         "prod",
		Deduplicator: "prd",
		Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
		GrantedTo:    meta.Link{ID: 20, Name: "APP"},
		State:        json.RawMessage(`{"serial":1}`),
	}, now, now)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
				return 1, nil
			},
			getListFunc: func(
				ctx context.Context,
				opts ...repository.QueryOption,
			) ([]meta.WithMeta[domaininfra.InfraScope], error) {
				return []meta.WithMeta[domaininfra.InfraScope]{item}, nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	qset := &queryparams.InfraScopeQSet{}
	qset.Update(map[string]any{"page": 1, "size": 20})
	res, err := svc.List(ctx, qset)
	assert.NoError(t, err)
	assert.Equal(t, 1, res.Total)
	assert.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].Infra.ID)
	assert.Equal(t, int64(20), res.Items[0].GrantedTo.ID)
	data, err := json.Marshal(res.Items[0])
	assert.NoError(t, err)
	assert.NotContains(t, string(data), `"state"`)
}

func TestInfraScopeService_GetByIDIncludesState(t *testing.T) {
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
			uow := fakeInfraScopeUoW{
				scopeRepo: fakeInfraScopeRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
						return meta.NewMeta(domaininfra.InfraScope{
							ID:           id,
							Name:         "prod",
							Deduplicator: "prd",
							Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
							State:        tc.state,
						}, now, now), nil
					},
				},
			}
			svc := NewInfraScopeService(
				fakeWithInfraScopeUoW(uow, nil),
				fakeWithInfraScopeUoW(uow, nil),
				fakeScopeAuthorizer{},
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

func TestInfraScopeService_UpdateClearsGrant(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var gotGrantedToID *int64
	var updatedFields []repository.InfraScopeField
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					GrantedTo:    meta.Link{ID: 20, Name: "APP"},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				gotGrantedToID = linkIDPtr(scope.GrantedTo)
				updatedFields = fields
				return nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	var request InfraScopeUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"granted_to":null}`), &request))

	err := svc.Update(ctx, infraScopeCaller, 30, request)
	assert.NoError(t, err)
	assert.Nil(t, gotGrantedToID)
	assert.Equal(t, []repository.InfraScopeField{repository.InfraScopeFieldGrantedTo}, updatedFields)
}

func TestInfraScopeService_UpdateSetsDefaultProvider(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var gotDefaultProviderID int64
	var updatedFields []repository.InfraScopeField
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				gotDefaultProviderID = scope.DefaultProvider.ID
				updatedFields = fields
				return nil
			},
		},
		providerRepo: fakeScopeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 10, Name: "core"})
				return item, nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	var request InfraScopeUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":40}`), &request))

	err := svc.Update(ctx, infraScopeCaller, 30, request)
	assert.NoError(t, err)
	assert.Equal(t, int64(40), gotDefaultProviderID)
	assert.Equal(t, []repository.InfraScopeField{repository.InfraScopeFieldDefaultProvider}, updatedFields)
}

func TestInfraScopeService_UpdateClearsDefaultProvider(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	cleared := false
	var updatedFields []repository.InfraScopeField
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:              id,
					Name:            "prod",
					Deduplicator:    "prd",
					Infra:           domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					DefaultProvider: &domainprovider.Provider{ID: 40, Name: "aws-main"},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				cleared = scope.DefaultProvider == nil
				updatedFields = fields
				return nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	var request InfraScopeUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":null}`), &request))

	err := svc.Update(ctx, infraScopeCaller, 30, request)
	assert.NoError(t, err)
	assert.True(t, cleared)
	assert.Equal(t, []repository.InfraScopeField{repository.InfraScopeFieldDefaultProvider}, updatedFields)
}

func TestInfraScopeService_UpdateRejectsDefaultProviderFromAnotherInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	updated := false
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				updated = true
				return nil
			},
		},
		providerRepo: fakeScopeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				item := meta.NewMeta(domainprovider.Provider{ID: id, Name: "aws-main"}, now, now)
				item.SetLink("Infra", meta.Link{ID: 99, Name: "edge"})
				return item, nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	var request InfraScopeUpdateRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"default_provider":40}`), &request))

	err := svc.Update(ctx, infraScopeCaller, 30, request)
	meta.AssertValidationErrorContains(t, err, "provider does not belong to scope infra")
	assert.False(t, updated)
}

func TestInfraScopeService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
				}, now, now), nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	err := svc.Update(ctx, infraScopeCaller, 30, InfraScopeUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes")
}

func TestInfraScopeService_UpdateRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	updated := false
	lockingJobID := int64(11)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
					ID:           id,
					Name:         "prod",
					Deduplicator: "prd",
					Infra:        domaininfra.Infra{ID: 10, Name: "core", DedupLength: 3},
					LockedByJob:  meta.Link{ID: lockingJobID},
				}, now, now), nil
			},
			updateFunc: func(
				ctx context.Context,
				scope domaininfra.InfraScope,
				fields ...repository.InfraScopeField,
			) error {
				updated = true
				return nil
			},
		},
		jobRepo: fakeInfraScopeJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	name := "dev"

	err := svc.Update(ctx, infraScopeCaller, 30, InfraScopeUpdateRequest{Name: &name})

	assertEntityLockedError(t, err)
	assert.False(t, updated)
}

func TestInfraScopeService_DeleteRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	deleted := false
	lockingJobID := int64(11)
	uow := fakeInfraScopeUoW{
		scopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return meta.NewMeta(domaininfra.InfraScope{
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
		jobRepo: fakeInfraScopeJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
			},
		},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	err := svc.Delete(ctx, infraScopeCaller, 30)

	assertEntityLockedError(t, err)
	assert.False(t, deleted)
}

func TestInfraScopeService_ScheduleCalcDiffPreservesBlockIDs(t *testing.T) {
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
			repo := fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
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
			uow := fakeInfraScopeUoW{
				scopeRepo: repo,
				jobRunner: runner,
				permissionRepo: fakeScopeOwnerTeamRepo{
					ownerTeamID: 10, consumerTeamID: 20,
				},
			}
			svc := NewInfraScopeService(
				fakeWithInfraScopeUoW(uow, nil),
				fakeWithInfraScopeUoW(uow, nil),
				fakeScopeAuthorizer{
					requireScopeConsumerFunc: func(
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

			res, err := svc.ScheduleCalcDiff(ctx, infraScopeCaller, 30, tc.blockIDs)

			assert.NoError(t, err)
			assert.True(t, authorized)
			assert.Equal(t, int64(42), res.ID)
			assert.Equal(t, string(domainjob.WorkflowCalcDiff), res.Workflow)
			assert.Equal(t, meta.Link{ID: 1, Name: "admin"}, capturedStarter)
			assert.Equal(t, []int64{10, 20}, capturedOwnerTeams)
			args, ok := captured.(*CalcDiffArgs)
			require.True(t, ok)
			assert.Equal(t, int64(30), args.ScopeID)
			if tc.wantNil {
				assert.Nil(t, args.BlockIDs)
			} else {
				assert.Equal(t, tc.blockIDs, args.BlockIDs)
			}
		})
	}
}

func TestScopeAccessTeamsOmitsMissingAndDuplicateConsumer(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		consumerID int64
	}{
		{name: "missing"},
		{name: "same as owner", consumerID: 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			teams, err := authz.ScopeAccessTeams(
				context.Background(),
				fakeScopeOwnerTeamRepo{ownerTeamID: 10, consumerTeamID: test.consumerID},
				30,
			)
			assert.NoError(t, err)
			assert.Equal(t, []int64{10}, teams)
		})
	}
}

func TestInfraScopeService_ScheduleApplyPlanned(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraScopeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
			return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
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
	uow := fakeInfraScopeUoW{
		scopeRepo: repo,
		jobRunner: runner,
		jobRepo: fakeInfraScopeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, []int64{10, 20}), nil
		}},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	res, err := svc.ScheduleApplyPlanned(ctx, infraScopeCaller, 30, 42)

	assert.NoError(t, err)
	assert.Equal(t, int64(43), res.ID)
	assert.Equal(t, string(domainjob.WorkflowApplyPlanned), res.Workflow)
	args, ok := captured.(*ApplyArgs)
	require.True(t, ok)
	assert.Equal(t, int64(30), args.ScopeID)
	assert.Equal(t, []int64{10, 20}, args.BlockIDs)
	assert.Equal(t, int64(42), args.PlanJobID)
	assert.Equal(t, []byte("digest"), args.Digest)
}

func TestInfraScopeService_ExecutionAuditUsesScopeContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		workflow domainjob.Workflow
		invoke   func(context.Context, *InfraScopeService) error
	}{
		{
			name:     "apply planned",
			workflow: domainjob.WorkflowApplyPlanned,
			invoke: func(ctx context.Context, svc *InfraScopeService) error {
				_, err := svc.ScheduleApplyPlanned(ctx, infraScopeCaller, 30, 42)
				return err
			},
		},
		{
			name:     "do import",
			workflow: domainjob.WorkflowDoImport,
			invoke: func(ctx context.Context, svc *InfraScopeService) error {
				_, err := svc.ScheduleDoImport(ctx, infraScopeCaller, 30, []ImportResource{
					{Name: "module.app.test_item.main", ID: "one"},
				})
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			now := time.Now().UTC()
			var recorded []domainaudit.Entry
			uow := fakeInfraScopeUoW{
				scopeRepo: fakeInfraScopeRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
						return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
					},
				},
				jobRunner: fakeJobRunner{
					runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
						return domainjob.Job{ID: 43, Workflow: test.workflow, Status: domainjob.JobStatusPending}, nil
					},
				},
				jobRepo: fakeInfraScopeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
					return completedDiffJob(42, 30, []int64{10, 20}), nil
				}},
				auditRepo: fakeScopeAuditRepo{createFunc: func(_ context.Context, entry domainaudit.Entry) error {
					recorded = append(recorded, entry)
					return nil
				}},
			}
			svc := NewInfraScopeService(
				fakeWithInfraScopeUoW(uow, nil),
				fakeWithInfraScopeUoW(uow, nil),
				fakeScopeAuthorizer{},
			)

			require.NoError(t, test.invoke(context.Background(), svc))
			require.Len(t, recorded, 1)
			entry := recorded[0]
			scopeLink := meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: 30, Name: "prod"}
			assert.Equal(t, domainaudit.ActionExecute, entry.Action)
			assert.Equal(t, scopeLink, entry.Object)
			assert.Equal(t, scopeLink, entry.Context)
			require.NotNil(t, entry.Job)
			assert.Equal(t, int64(43), entry.Job.ID)
			assert.Equal(t, string(test.workflow), entry.Job.Workflow)
		})
	}
}

func TestInfraScopeService_ScheduleApplyPlannedRejectsUnauthorized(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraScopeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
			return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
		},
	}
	ranJob := false
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			ranJob = true
			return domainjob.Job{}, nil
		},
	}
	uow := fakeInfraScopeUoW{scopeRepo: repo, jobRunner: runner}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{
			requireScopeConsumerFunc: func(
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

	_, err := svc.ScheduleApplyPlanned(ctx, infraScopeCaller, 30, 42)

	assert.ErrorContains(t, err, "nope")
	assert.False(t, ranJob)
}

func TestInfraScopeService_ScheduleCalcImportValidatesBlocks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blockIDs []int64
		blocks   []domainblock.Block
		wantErr  bool
	}{
		{
			name:     "new blocks",
			blockIDs: []int64{1, 2},
			blocks: []domainblock.Block{
				{ID: 1, Status: domainblock.BlockStatusNew},
				{ID: 2, Status: domainblock.BlockStatusNew},
			},
		},
		{name: "empty", wantErr: true},
		{
			name:     "missing",
			blockIDs: []int64{1, 2},
			blocks:   []domainblock.Block{{ID: 1, Status: domainblock.BlockStatusNew}},
			wantErr:  true,
		},
		{
			name:     "not new",
			blockIDs: []int64{1},
			blocks:   []domainblock.Block{{ID: 1, Status: domainblock.BlockStatusApplied}},
			wantErr:  true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			now := time.Now().UTC()
			queried := false
			scheduled := false
			items := make([]meta.WithMeta[domainblock.Block], len(test.blocks))
			for i, block := range test.blocks {
				items[i] = meta.NewMeta(block, now, now)
			}
			uow := fakeInfraScopeUoW{
				scopeRepo: fakeInfraScopeRepo{
					getByIDFunc: func(context.Context, int64) (meta.WithMeta[domaininfra.InfraScope], error) {
						return meta.NewMeta(domaininfra.InfraScope{ID: 30}, now, now), nil
					},
				},
				blockRepo: fakeScopeBlockRepo{
					getListFunc: func(
						_ context.Context,
						opts ...repository.QueryOption,
					) (repository.PaginatedList[meta.WithMeta[domainblock.Block]], error) {
						queried = true
						spec := repository.NewQuerySpec(opts...)
						assert.Equal(t, []repository.Filter{
							{Field: "scope_id", Op: repository.OpEq, Value: int64(30)},
							{Field: "id", Op: repository.OpIn, Value: test.blockIDs},
						}, spec.Filters)
						return repository.PaginatedList[meta.WithMeta[domainblock.Block]]{Items: items}, nil
					},
				},
				jobRunner: fakeJobRunner{
					runJobWithMetaFunc: func(
						context.Context,
						meta.Link,
						[]int64,
						portsjobrunner.JobArgs,
					) (domainjob.Job, error) {
						scheduled = true
						return domainjob.Job{
							ID:       42,
							Workflow: domainjob.WorkflowCalcImport,
							Status:   domainjob.JobStatusPending,
						}, nil
					},
				},
			}
			svc := NewInfraScopeService(
				fakeWithInfraScopeUoW(uow, nil),
				fakeWithInfraScopeUoW(uow, nil),
				fakeScopeAuthorizer{},
			)

			_, err := svc.ScheduleCalcImport(context.Background(), infraScopeCaller, 30, test.blockIDs)

			assert.Equal(t, test.wantErr, err != nil)
			assert.Equal(t, len(test.blockIDs) > 0, queried)
			assert.Equal(t, !test.wantErr, scheduled)
		})
	}
}

func TestInfraScopeService_ScheduleImportsRequireOwner(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		invoke func(*InfraScopeService) error
	}{
		{
			name: "calc import",
			invoke: func(svc *InfraScopeService) error {
				_, err := svc.ScheduleCalcImport(context.Background(), infraScopeCaller, 30, []int64{1})
				return err
			},
		},
		{
			name: "do import",
			invoke: func(svc *InfraScopeService) error {
				_, err := svc.ScheduleDoImport(context.Background(), infraScopeCaller, 30, []ImportResource{
					{Name: "module.app.test_item.main", ID: "one"},
				})
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			now := time.Now().UTC()
			uow := fakeInfraScopeUoW{scopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(context.Context, int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return meta.NewMeta(domaininfra.InfraScope{ID: 30}, now, now), nil
				},
			}}
			svc := NewInfraScopeService(
				fakeWithInfraScopeUoW(uow, nil),
				fakeWithInfraScopeUoW(uow, nil),
				fakeScopeAuthorizer{
					requireOwnerFunc: func(
						context.Context,
						repository.PermissionRepository,
						user.User,
						authz.Entity,
						...authz.AuthorizerOption,
					) error {
						return meta.NewAuthorizationError("owner required")
					},
					requireScopeConsumerFunc: func(
						context.Context,
						repository.PermissionRepository,
						user.User,
						authz.Entity,
						...authz.AuthorizerOption,
					) error {
						t.Fatal("consumer authorization must not be used")
						return nil
					},
				},
			)

			assert.ErrorContains(t, test.invoke(svc), "owner required")
		})
	}
}

func TestValidateCalcImportBlocks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blocks   []domainblock.Block
		blockIDs []int64
		wantErr  bool
	}{
		{
			name:     "new blocks",
			blocks:   []domainblock.Block{{ID: 1, Status: domainblock.BlockStatusNew}},
			blockIDs: []int64{1},
		},
		{name: "empty", wantErr: true},
		{
			name:     "missing",
			blocks:   []domainblock.Block{{ID: 1, Status: domainblock.BlockStatusNew}},
			blockIDs: []int64{2},
			wantErr:  true,
		},
		{
			name:     "not new",
			blocks:   []domainblock.Block{{ID: 1, Status: domainblock.BlockStatusApplied}},
			blockIDs: []int64{1},
			wantErr:  true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			scope := domaininfra.NewFullInfraScope(domaininfra.InfraScope{}, test.blocks, nil)

			err := validateCalcImportBlocks(scope, test.blockIDs)

			assert.Equal(t, test.wantErr, err != nil)
		})
	}
}

func TestValidateImportResources(t *testing.T) {
	t.Parallel()

	assert.NoError(t, validateImportResources([]ImportResource{{Name: "module.app.test_item.main", ID: "one"}}))
	assert.Error(t, validateImportResources(nil))
	assert.Error(t, validateImportResources([]ImportResource{{Name: " ", ID: "one"}}))
	assert.Error(t, validateImportResources([]ImportResource{
		{Name: "module.app.test_item.main", ID: "one"},
		{Name: "module.app.test_item.main", ID: "two"},
	}))
}

func TestInfraScopeService_ScheduleApplyPlannedRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	lockingJobID := int64(11)
	repo := fakeInfraScopeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
			return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
		},
		lockForScheduleFunc: func(ctx context.Context, scopeID int64) (*int64, error) {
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
	uow := fakeInfraScopeUoW{
		scopeRepo: repo,
		jobRunner: runner,
		jobRepo: fakeInfraScopeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, nil), nil
		}},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	_, err := svc.ScheduleApplyPlanned(ctx, infraScopeCaller, 30, 42)

	assertEntityLockedError(t, err)
	assert.False(t, ranJob)
}

func TestInfraScopeService_ScheduleApplyPlannedPropagatesJobRunnerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraScopeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
			return meta.NewMeta(domaininfra.InfraScope{ID: id, Name: "prod"}, now, now), nil
		},
	}
	runner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeInfraScopeUoW{
		scopeRepo: repo,
		jobRunner: runner,
		jobRepo: fakeInfraScopeJobRepo{getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
			return completedDiffJob(42, 30, nil), nil
		}},
	}
	svc := NewInfraScopeService(
		fakeWithInfraScopeUoW(uow, nil),
		fakeWithInfraScopeUoW(uow, nil),
		fakeScopeAuthorizer{},
	)

	_, err := svc.ScheduleApplyPlanned(ctx, infraScopeCaller, 30, 42)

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
		{name: "wrong scope", job: completedDiffJob(42, 31, nil)},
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
			_, err := plannedApplyArgs(context.Background(), fakeInfraScopeJobRepo{
				getByIDFunc: func(context.Context, int64) (domainjob.Job, error) {
					return tc.job, tc.err
				},
			}, 30, 42)
			assert.Error(t, err)
		})
	}
}

func completedDiffJob(id, scopeID int64, blockIDs []int64) domainjob.Job {
	args, _ := json.Marshal(CalcDiffArgs{ScopeID: scopeID, BlockIDs: blockIDs})
	output, _ := json.Marshal(DiffResult{Digest: []byte("digest")})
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
