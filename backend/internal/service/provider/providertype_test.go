package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	domainaudit "github.com/amyasnikov/ibf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

var providerSuperuserCaller = user.User{ID: 1, Username: "admin", IsSuperuser: true}

const providerSchemaSyncJobID int64 = 5

func providerSchemaSyncContext() context.Context {
	return domainjob.ContextWithJobID(context.Background(), providerSchemaSyncJobID)
}

func TestProviderTypeService_CreateSchedulesSchemaSync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 3, 13, 12, 0, 0, 0, time.UTC)
	var created domainprovider.ProviderType
	var lockedEntityID, lockedJobID int64
	repo := fakeProviderTypeRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			pt domainprovider.ProviderType,
		) (meta.WithMeta[domainprovider.ProviderType], error) {
			created = pt
			pt.ID = 11
			return meta.NewMeta(pt, now, now, meta.RelatedField{FieldName: "Infra", ID: infraID}), nil
		},
		setLockedByJobIDFunc: func(_ context.Context, entityID, jobID int64) error {
			lockedEntityID = entityID
			lockedJobID = jobID
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	var capturedStarter meta.Link
	var capturedOwnerTeams []int64
	jobRunner := fakeJobRunner{
		runJobWithMetaFunc: func(
			ctx context.Context, starter meta.Link, ownerTeams []int64, args portsjobrunner.JobArgs,
		) (domainjob.Job, error) {
			capturedStarter = starter
			capturedOwnerTeams = ownerTeams
			capturedArgs = args
			return domainjob.Job{ID: 99, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeProviderTypeUoW{providerTypeRepo: repo, jobRunner: jobRunner, auditEntries: &entries}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	res, err := svc.Create(ctx, providerSuperuserCaller, 3, ProviderTypeCreateRequest{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/secret_key"},
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(11), res.ID)
	assert.Equal(t, int64(3), res.Infra.ID)
	assert.Equal(t, "aws", created.Name)
	assert.Equal(t, []string{"/secret_key"}, created.SecretOverrides)
	assert.Equal(t, int64(11), lockedEntityID)
	assert.Equal(t, int64(99), lockedJobID)
	assert.Equal(t, meta.Link{ID: 1, Name: "admin"}, capturedStarter)
	assert.Equal(t, []int64{1}, capturedOwnerTeams)
	if syncArgs, ok := capturedArgs.(*ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(11), syncArgs.ProviderTypeID)
	}
	// The scheduled schema sync is covered by the create entry, not a separate execute entry.
	if assert.Len(t, entries, 1) {
		assert.Equal(t, domainaudit.ActionCreate, entries[0].Action)
		assert.Nil(t, entries[0].Job)
	}
}

func TestProviderTypeService_ListUsesAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeProviderTypeRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 1, nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domainprovider.ProviderType], error) {
			return []meta.WithMeta[domainprovider.ProviderType]{
				meta.NewMeta(domainprovider.ProviderType{
					ID:      5,
					Name:    "aws",
					Link:    "hashicorp/aws",
					Version: "1.2.3",
				}, now, now,
					meta.RelatedField{FieldName: "Infra", ID: 3},
					meta.Counter{Name: "Provider", Count: 2},
				),
			}, nil
		},
	}
	var anyConsumerCalled bool
	authorizer := fakeAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalled = true
			assert.Equal(t, int64(3), entity.GetID())
			return nil
		},
		requireOwnerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			t.Fatal("RequireOwner should not be used for provider type list")
			return nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authorizer,
	)

	qset := &queryparams.ProviderTypeQSet{}
	qset.Update(map[string]any{"page": 1, "size": 20})
	res, err := svc.List(ctx, providerSuperuserCaller, 3, qset)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	assert.Len(t, res.Items, 1)
	assert.Equal(t, 2, res.Items[0].ProviderCount)
}

func TestProviderTypeService_GetByIDUsesAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:              id,
				Name:            "aws",
				Link:            "hashicorp/aws",
				Version:         "1.2.3",
				SecretOverrides: []string{"/secret_key"},
				Schema: domainprovider.ProviderSchema{Provider: []byte(
					`{"type":"object","properties":{"secret_key":{"type":"string"}}}`,
				)},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	var anyConsumerCalled bool
	authorizer := fakeAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalled = true
			assert.Equal(t, int64(5), entity.GetID())
			return nil
		},
		requireOwnerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			t.Fatal("RequireOwner should not be used for provider type get")
			return nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authorizer,
	)

	res, err := svc.GetByID(ctx, providerSuperuserCaller, 5)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, []string{"/secret_key"}, res.SecretOverrides)
	assert.JSONEq(t, `{
		"type":"object",
		"properties":{"secret_key":{"type":"string","x-secret":true}}
	}`, string(res.Schema.Provider))
}

func TestProviderTypeService_CreatePropagatesJobRunnerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeProviderTypeRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			pt domainprovider.ProviderType,
		) (meta.WithMeta[domainprovider.ProviderType], error) {
			pt.ID = 11
			return meta.NewMeta(pt, time.Now(), time.Now(), meta.RelatedField{FieldName: "Infra", ID: infraID}), nil
		},
	}
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo, jobRunner: jobRunner}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := svc.Create(ctx, providerSuperuserCaller, 3, ProviderTypeCreateRequest{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	})
	assert.ErrorContains(t, err, "runner failed")
}

func TestProviderTypeService_UpdateVersionSchedulesSchemaSync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updated domainprovider.ProviderType
	var updatedPTFields []repository.ProviderTypeField
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
				Schema: domainprovider.ProviderSchema{
					Provider: []byte(`{
						"type":"object",
						"required":["region"],
						"properties":{"region":{"type":"string"}}
					}`),
				},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
			updated = pt
			updatedPTFields = fields
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			capturedArgs = args
			return domainjob.Job{ID: 100, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeProviderTypeUoW{providerTypeRepo: repo, jobRunner: jobRunner, auditEntries: &entries}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	version := "1.2.4"
	overrides := []string{"/secret_key"}
	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{
		Version:         &version,
		SecretOverrides: &overrides,
	})
	assert.NoError(t, err)
	assert.Equal(t, "1.2.4", updated.Version)
	assert.Equal(t, overrides, updated.SecretOverrides)
	assert.Equal(
		t,
		[]repository.ProviderTypeField{
			repository.ProviderTypeFieldVersion,
			repository.ProviderTypeFieldSecretOverrides,
		},
		updatedPTFields,
	)
	if syncArgs, ok := capturedArgs.(*ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(5), syncArgs.ProviderTypeID)
	}
	if assert.Len(t, entries, 1) {
		assert.Equal(t, domainaudit.ActionUpdate, entries[0].Action)
		assert.Nil(t, entries[0].Job)
	}
}

func TestProviderTypeService_UpdateSecretOverridesDoesNotScheduleSchemaSync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updated domainprovider.ProviderType
	var updatedFields []repository.ProviderTypeField
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				SecretOverrides: []string{"/old"},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
			updated = pt
			updatedFields = fields
			return nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	overrides := []string{}
	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{SecretOverrides: &overrides})
	require.NoError(t, err)
	assert.Empty(t, updated.SecretOverrides)
	assert.Equal(t, []repository.ProviderTypeField{
		repository.ProviderTypeFieldSecretOverrides,
	}, updatedFields)
}

func TestProviderTypeService_UpdateRejectsWhenLocked(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	lockingJobID := int64(11)
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
			}, now, now), nil
		},
		updateFunc: func(context.Context, domainprovider.ProviderType, ...repository.ProviderTypeField) error {
			return nil
		},
		lockForScheduleFunc: func(ctx context.Context, id int64) (*int64, error) {
			return &lockingJobID, nil
		},
	}
	uow := fakeProviderTypeUoW{
		providerTypeRepo: repo,
		jobRepo: fakeJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
			},
		},
	}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	version := "1.2.4"
	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{Version: &version})
	assertEntityLockedError(t, err)
}

func TestProviderTypeService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestProviderTypeService_ScheduleSchemaSyncSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var lockedEntityID, lockedJobID int64
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		setLockedByJobIDFunc: func(_ context.Context, entityID, jobID int64) error {
			lockedEntityID = entityID
			lockedJobID = jobID
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			capturedArgs = args
			return domainjob.Job{ID: 42, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeProviderTypeUoW{providerTypeRepo: repo, jobRunner: jobRunner, auditEntries: &entries}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	res, err := svc.ScheduleSchemaSync(ctx, providerSuperuserCaller, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(42), res.ID)
	assert.Equal(t, "provider_type_schema_sync", res.Workflow)
	if syncArgs, ok := capturedArgs.(*ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(5), syncArgs.ProviderTypeID)
	}
	assert.Equal(t, int64(5), lockedEntityID)
	assert.Equal(t, int64(42), lockedJobID)
	if assert.Len(t, entries, 1) {
		assert.Equal(t, domainaudit.ActionExecute, entries[0].Action)
		assert.Equal(t, meta.EntityLink{EntityType: meta.EntityTypeProviderType, ID: 5, Name: "aws"}, entries[0].Object)
		assert.Equal(t, meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: 3, Name: "core"}, entries[0].Context)
		assert.Equal(t, []int64{1}, entries[0].OwnerTeams)
		assert.Nil(t, entries[0].Diff)
		if assert.NotNil(t, entries[0].Job) {
			assert.Equal(t, int64(42), entries[0].Job.ID)
			assert.Equal(t, "provider_type_schema_sync", entries[0].Job.Workflow)
			assert.JSONEq(t, `{"provider_type_id":5}`, string(entries[0].Job.Arguments))
		}
	}
}

func TestProviderTypeService_ScheduleSchemaSyncRejectsAlreadySyncing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	lockingJobID := int64(11)
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		lockForScheduleFunc: func(ctx context.Context, id int64) (*int64, error) {
			return &lockingJobID, nil
		},
	}
	uow := fakeProviderTypeUoW{
		providerTypeRepo: repo,
		jobRepo: fakeJobRepo{
			getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
				return domainjob.Job{ID: id, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
			},
		},
	}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := svc.ScheduleSchemaSync(ctx, providerSuperuserCaller, 5)
	assertEntityLockedError(t, err)
}

func TestProviderTypeService_ScheduleSchemaSyncPropagatesJobRunnerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo, jobRunner: jobRunner}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := svc.ScheduleSchemaSync(ctx, providerSuperuserCaller, 5)
	assert.ErrorContains(t, err, "runner failed")
}

func newSchemaSyncService(
	ptRepo fakeProviderTypeRepo,
	infraRepo fakeInfraRepo,
	filler fakeTerraformProviderSchemaFiller,
) *ProviderTypeSchemaSyncService {
	uow := fakeProviderTypeUoW{providerTypeRepo: ptRepo, infraRepo: infraRepo}
	return NewProviderTypeSchemaSyncService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithIaCAdapter(filler),
	)
}

func TestProviderTypeSchemaSyncService_SyncsSchemaSuccessfully(t *testing.T) {
	t.Parallel()

	for _, infraType := range []domaininfra.InfraType{
		domaininfra.InfraTypeTerraform,
		domaininfra.InfraTypeOpenTofu,
	} {
		t.Run(string(infraType), func(t *testing.T) {
			ctx := providerSchemaSyncContext()
			now := time.Now().UTC()
			var updatedPT domainprovider.ProviderType
			var updatedPTFields []repository.ProviderTypeField
			var clearedEntityID, clearedJobID int64
			svc := newSchemaSyncService(
				fakeProviderTypeRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
						return meta.NewMeta(domainprovider.ProviderType{
							ID:              id,
							Name:            "aws",
							Link:            "hashicorp/aws",
							Version:         "1.2.3",
							SecretOverrides: []string{"/secret_key"},
							LockedByJob:     meta.Link{ID: providerSchemaSyncJobID},
						}, now, now,
							meta.RelatedField{FieldName: "Infra", ID: 3},
						), nil
					},
					updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
						updatedPT = pt
						updatedPTFields = fields
						return nil
					},
					clearLockedByJobIDFunc: func(_ context.Context, entityID, jobID int64) (bool, error) {
						clearedEntityID = entityID
						clearedJobID = jobID
						return true, nil
					},
				},
				fakeInfraRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
						return meta.NewMeta(domaininfra.Infra{
							ID: id, Name: "core", Type: infraType,
						}, now, now), nil
					},
				},
				fakeTerraformProviderSchemaFiller{
					fillProviderSchemaFunc: func(ctx context.Context, pt *domainprovider.ProviderType) error {
						pt.Schema = domainprovider.ProviderSchema{Provider: []byte(`{"filled":true}`)}
						return nil
					},
				},
			)
			logger := &fakeLogger{}

			err := svc.SyncProviderTypeSchema(ctx, logger, 5)
			assert.NoError(t, err)
			assert.JSONEq(t, `{"filled":true}`, string(updatedPT.Schema.Provider))
			assert.Equal(t, []string{"/secret_key"}, updatedPT.SecretOverrides)
			assert.Equal(t, []repository.ProviderTypeField{repository.ProviderTypeFieldSchema}, updatedPTFields)
			assert.Equal(t, int64(5), clearedEntityID)
			assert.Equal(t, providerSchemaSyncJobID, clearedJobID)
			assert.Empty(t, logger.errors)
		})
	}
}

func TestProviderTypeSchemaSyncService_RejectsUnsupportedInfra(t *testing.T) {
	t.Parallel()

	ctx := providerSchemaSyncContext()
	now := time.Now().UTC()
	var cleared bool
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "custom", Link: "custom/provider", Version: "1.0.0",
					LockedByJob: meta.Link{ID: providerSchemaSyncJobID},
				}, now, now,
					meta.RelatedField{FieldName: "Infra", ID: 3},
				), nil
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				cleared = true
				return true, nil
			},
		},
		fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "other", Type: "pulumi",
				}, now, now), nil
			},
		},
		fakeTerraformProviderSchemaFiller{},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.ErrorContains(t, err, "only terraform and opentofu are supported")
	assert.True(t, cleared, "lock must still be released")
}

func TestProviderTypeSchemaSyncService_PropagatesGetByIDError(t *testing.T) {
	t.Parallel()

	ctx := providerSchemaSyncContext()
	var cleared bool
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.WithMeta[domainprovider.ProviderType]{}, errors.New("provider type not found")
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				cleared = true
				return true, nil
			},
		},
		fakeInfraRepo{},
		fakeTerraformProviderSchemaFiller{},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.ErrorContains(t, err, "provider type not found")
	assert.True(t, cleared, "lock must still be released")
}

func TestProviderTypeSchemaSyncService_PropagatesInfraRepoError(t *testing.T) {
	t.Parallel()

	ctx := providerSchemaSyncContext()
	now := time.Now().UTC()
	var cleared bool
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
					LockedByJob: meta.Link{ID: providerSchemaSyncJobID},
				}, now, now,
					meta.RelatedField{FieldName: "Infra", ID: 3},
				), nil
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				cleared = true
				return true, nil
			},
		},
		fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.WithMeta[domaininfra.Infra]{}, errors.New("infra not found")
			},
		},
		fakeTerraformProviderSchemaFiller{},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.ErrorContains(t, err, "infra not found")
	assert.True(t, cleared, "lock must still be released")
}

func TestProviderTypeSchemaSyncService_PropagatesFillSchemaError(t *testing.T) {
	t.Parallel()

	ctx := providerSchemaSyncContext()
	now := time.Now().UTC()
	var cleared bool
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
					LockedByJob: meta.Link{ID: providerSchemaSyncJobID},
				}, now, now,
					meta.RelatedField{FieldName: "Infra", ID: 3},
				), nil
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				cleared = true
				return true, nil
			},
		},
		fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", Type: domaininfra.InfraTypeTerraform,
				}, now, now), nil
			},
		},
		fakeTerraformProviderSchemaFiller{
			fillProviderSchemaFunc: func(ctx context.Context, pt *domainprovider.ProviderType) error {
				return errors.New("schema fetch failed")
			},
		},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.ErrorContains(t, err, "schema fetch failed")
	assert.True(t, cleared, "lock must still be released")
}

func TestProviderTypeSchemaSyncService_LogsCompleteSyncingError(t *testing.T) {
	t.Parallel()

	ctx := providerSchemaSyncContext()
	now := time.Now().UTC()
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
					LockedByJob: meta.Link{ID: providerSchemaSyncJobID},
				}, now, now,
					meta.RelatedField{FieldName: "Infra", ID: 3},
				), nil
			},
			updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
				return nil
			},
			clearLockedByJobIDFunc: func(context.Context, int64, int64) (bool, error) {
				return false, errors.New("db connection lost")
			},
		},
		fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID: id, Name: "core", Type: domaininfra.InfraTypeTerraform,
				}, now, now), nil
			},
		},
		fakeTerraformProviderSchemaFiller{
			fillProviderSchemaFunc: func(ctx context.Context, pt *domainprovider.ProviderType) error {
				return nil
			},
		},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.NoError(t, err, "sync itself succeeded, only completeSyncing failed")
	require.Len(t, logger.errors, 1)
	assert.Contains(t, logger.errors[0], "failed to release provider type lock")
}

func assertEntityLockedError(t *testing.T, err error) {
	t.Helper()

	var e interface {
		ErrorKind() meta.ErrorKind
	}
	if assert.ErrorAs(t, err, &e) {
		assert.Equal(t, meta.ErrorKindEntityLocked, e.ErrorKind())
	}
}

func TestProviderTypeServiceUpdateDefaultsDoesNotScheduleSchemaSync(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	var updated domainprovider.ProviderType
	var updatedFields []repository.ProviderTypeField
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				Schema: domainprovider.ProviderSchema{Provider: []byte(`{
					"type":"object",
					"properties":{"region":{"type":"string"},"token":{"type":"string","x-secret":true}}
				}`)},
				DefaultValues: map[string]any{"token": "old"},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
			updated = pt
			updatedFields = fields
			return nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil), fakeWithProviderTypeUoW(uow, nil), authz.NewAuthorizer(false),
	)
	defaults := map[string]any{"region": "eu-central-1"}
	err := svc.Update(
		context.Background(),
		providerSuperuserCaller,
		5,
		ProviderTypeUpdateRequest{DefaultValues: &defaults},
	)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"region": "eu-central-1", "token": "old"}, updated.DefaultValues)
	assert.Equal(t, []repository.ProviderTypeField{repository.ProviderTypeFieldDefaultValues}, updatedFields)
}

func TestProviderTypeServiceGetByIDReturnsSafeDefaults(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				Schema: domainprovider.ProviderSchema{Provider: []byte(`{
					"type":"object",
					"properties":{"token":{"type":"string","x-secret":true}}
				}`)},
				DefaultValues: map[string]any{"region": "eu", "token": "hidden"},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil), fakeWithProviderTypeUoW(uow, nil), authz.NewAuthorizer(false),
	)
	result, err := svc.GetByID(context.Background(), providerSuperuserCaller, 5)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"region": "eu"}, result.DefaultValues)
	assert.Equal(t, map[string]domainprovider.ValueMeta{
		"/token": {Secret: true},
	}, result.DefaultValueMeta)
}
