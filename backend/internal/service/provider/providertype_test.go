package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var providerSuperuserCaller = user.User{ID: 1, IsSuperuser: true}

func TestProviderTypeService_CreateSchedulesSchemaSync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 3, 13, 12, 0, 0, 0, time.UTC)
	var created domainprovider.ProviderType
	var updatedFields []repository.Field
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
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			updatedFields = append(updatedFields, fields...)
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			capturedArgs = args
			return domainjob.Job{ID: 99, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		jobRunner,
		authz.NewAuthorizer(false),
	)

	res, err := svc.Create(ctx, providerSuperuserCaller, 3, ProviderTypeCreateRequest{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(11), res.ID)
	assert.Equal(t, int64(3), res.Infra.ID)
	assert.True(t, created.SchemaIsSyncing)
	if syncArgs, ok := capturedArgs.(*worker.ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(11), syncArgs.ProviderTypeID)
	}
	require.Len(t, updatedFields, 1)
	assert.Equal(t, "last_sync_job_id", updatedFields[0].Name)
	assert.Equal(t, int64(99), updatedFields[0].Value)
}

func TestProviderTypeService_ListUsesAnyGranteeAuthorization(t *testing.T) {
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
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}),
			}, nil
		},
	}
	var anyGranteeCalled bool
	authorizer := fakeAuthorizer{
		requireAnyGranteeFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyGranteeCalled = true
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
		fakeJobRunner{},
		authorizer,
	)

	res, err := svc.List(ctx, providerSuperuserCaller, 3, repository.WithPage(1), repository.WithPageSize(20))
	assert.NoError(t, err)
	assert.True(t, anyGranteeCalled)
	assert.Len(t, res.Items, 1)
}

func TestProviderTypeService_GetByIDUsesAnyGranteeAuthorization(t *testing.T) {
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
	var anyGranteeCalled bool
	authorizer := fakeAuthorizer{
		requireAnyGranteeFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyGranteeCalled = true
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
		fakeJobRunner{},
		authorizer,
	)

	res, err := svc.GetByID(ctx, providerSuperuserCaller, 5)
	assert.NoError(t, err)
	assert.True(t, anyGranteeCalled)
	assert.Equal(t, int64(5), res.ID)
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
		runJobFunc: func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		jobRunner,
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
	var updatedFields []repository.Field
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:      id,
				Name:    "aws",
				Link:    "hashicorp/aws",
				Version: "1.2.3",
				Schema: domainprovider.ProviderSchema{
					Provider: []byte(`{"title":"old"}`),
				},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
			updated = pt
			updatedPTFields = fields
			return nil
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			updatedFields = append(updatedFields, fields...)
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			capturedArgs = args
			return domainjob.Job{ID: 100, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		jobRunner,
		authz.NewAuthorizer(false),
	)

	version := "1.2.4"
	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{Version: &version})
	assert.NoError(t, err)
	assert.Equal(t, "1.2.4", updated.Version)
	assert.True(t, updated.SchemaIsSyncing)
	assert.Equal(
		t,
		[]repository.ProviderTypeField{
			repository.ProviderTypeFieldVersion,
			repository.ProviderTypeFieldSchemaIsSyncing,
		},
		updatedPTFields,
	)
	if syncArgs, ok := capturedArgs.(*worker.ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(5), syncArgs.ProviderTypeID)
	}
	require.Len(t, updatedFields, 1)
	assert.Equal(t, "last_sync_job_id", updatedFields[0].Name)
	assert.Equal(t, int64(100), updatedFields[0].Value)
}

func TestProviderTypeService_UpdateRejectsWhenSchemaIsSyncing(t *testing.T) {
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
				SchemaIsSyncing: true,
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		fakeJobRunner{},
		authz.NewAuthorizer(false),
	)

	version := "1.2.4"
	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{Version: &version})
	meta.AssertValidationErrorContains(t, err, "editing is prohibited while schema is syncing")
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
		fakeJobRunner{},
		authz.NewAuthorizer(false),
	)

	err := svc.Update(ctx, providerSuperuserCaller, 5, ProviderTypeUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestProviderTypeService_ScheduleSchemaSyncSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updatedFields []repository.Field
	repo := fakeProviderTypeRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
			return meta.NewMeta(domainprovider.ProviderType{
				ID:              id,
				Name:            "aws",
				Link:            "hashicorp/aws",
				Version:         "1.2.3",
				SchemaIsSyncing: false,
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			updatedFields = append(updatedFields, fields...)
			return nil
		},
	}
	var capturedArgs portsjobrunner.JobArgs
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			capturedArgs = args
			return domainjob.Job{ID: 42, Workflow: domainjob.WorkflowProviderTypeSchemaSync}, nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		jobRunner,
		authz.NewAuthorizer(false),
	)

	res, err := svc.ScheduleSchemaSync(ctx, providerSuperuserCaller, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(42), res.ID)
	assert.Equal(t, "provider_type_schema_sync", res.Workflow)
	if syncArgs, ok := capturedArgs.(*worker.ProviderTypeSchemaSyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(5), syncArgs.ProviderTypeID)
	}
	require.Len(t, updatedFields, 2)
	assert.Equal(t, "schema_is_syncing", updatedFields[0].Name)
	assert.Equal(t, true, updatedFields[0].Value)
	assert.Equal(t, "last_sync_job_id", updatedFields[1].Name)
	assert.Equal(t, int64(42), updatedFields[1].Value)
}

func TestProviderTypeService_ScheduleSchemaSyncRejectsAlreadySyncing(t *testing.T) {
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
				SchemaIsSyncing: true,
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		fakeJobRunner{},
		authz.NewAuthorizer(false),
	)

	_, err := svc.ScheduleSchemaSync(ctx, providerSuperuserCaller, 5)
	meta.AssertValidationErrorContains(t, err, "schema sync is already in progress")
}

func TestProviderTypeService_ScheduleSchemaSyncPropagatesJobRunnerError(t *testing.T) {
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
				SchemaIsSyncing: false,
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			return nil
		},
	}
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, args portsjobrunner.JobArgs) (domainjob.Job, error) {
			return domainjob.Job{}, errors.New("runner failed")
		},
	}
	uow := fakeProviderTypeUoW{providerTypeRepo: repo}
	svc := NewProviderTypeService(
		fakeWithProviderTypeUoW(uow, nil),
		fakeWithProviderTypeUoW(uow, nil),
		jobRunner,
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

	ctx := context.Background()
	now := time.Now().UTC()
	var updatedPT domainprovider.ProviderType
	var updatedPTFields []repository.ProviderTypeField
	var updatedFields []repository.Field
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID:              id,
					Name:            "aws",
					Link:            "hashicorp/aws",
					Version:         "1.2.3",
					SchemaIsSyncing: true,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
				updatedPT = pt
				updatedPTFields = fields
				return nil
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				updatedFields = append(updatedFields, fields...)
				return nil
			},
		},
		fakeInfraRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
				return meta.NewMeta(domaininfra.Infra{
					ID:   id,
					Name: "core",
					Type: domaininfra.InfraTypeTerraform,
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
	assert.Equal(t, []repository.ProviderTypeField{repository.ProviderTypeFieldSchema}, updatedPTFields)
	require.Len(t, updatedFields, 1)
	assert.Equal(t, "schema_is_syncing", updatedFields[0].Name)
	assert.Equal(t, false, updatedFields[0].Value)
	assert.Empty(t, logger.errors)
}

func TestProviderTypeSchemaSyncService_RejectsNonTerraformInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updatedFields []repository.Field
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "custom", Link: "custom/provider", Version: "1.0.0",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				updatedFields = append(updatedFields, fields...)
				return nil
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
	assert.ErrorContains(t, err, "only terraform is supported")
	require.Len(t, updatedFields, 1, "completeSyncing must still run")
	assert.Equal(t, false, updatedFields[0].Value)
}

func TestProviderTypeSchemaSyncService_PropagatesGetByIDError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var updatedFields []repository.Field
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.WithMeta[domainprovider.ProviderType]{}, errors.New("provider type not found")
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				updatedFields = append(updatedFields, fields...)
				return nil
			},
		},
		fakeInfraRepo{},
		fakeTerraformProviderSchemaFiller{},
	)
	logger := &fakeLogger{}

	err := svc.SyncProviderTypeSchema(ctx, logger, 5)
	assert.ErrorContains(t, err, "provider type not found")
	require.Len(t, updatedFields, 1, "completeSyncing must still run")
}

func TestProviderTypeSchemaSyncService_PropagatesInfraRepoError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updatedFields []repository.Field
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				updatedFields = append(updatedFields, fields...)
				return nil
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
	require.Len(t, updatedFields, 1, "completeSyncing must still run")
}

func TestProviderTypeSchemaSyncService_PropagatesFillSchemaError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updatedFields []repository.Field
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				updatedFields = append(updatedFields, fields...)
				return nil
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
	require.Len(t, updatedFields, 1, "completeSyncing must still run")
	assert.Equal(t, false, updatedFields[0].Value)
}

func TestProviderTypeSchemaSyncService_LogsCompleteSyncingError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	svc := newSchemaSyncService(
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error {
				return nil
			},
			updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
				return errors.New("db connection lost")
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
	assert.Contains(t, logger.errors[0], "failed to complete provider type schema sync")
}
