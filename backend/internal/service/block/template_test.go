package block

import (
	"context"
	"testing"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

var blockTemplateCaller = user.User{ID: 1, IsSuperuser: true}

func validBlockTemplateCreateRequest() BlockTemplateCreateRequest {
	return BlockTemplateCreateRequest{
		Name: "network",
		FormFields: []domblock.Field{
			domblock.StringField{Name: "region", Mode: domblock.FieldModeOptional},
		},
		IaC: IaCCreateRequest{
			DataSourceID: 2,
			Path:         "modules/network",
		},
	}
}

func validDomainBlockTemplate() domblock.BlockTemplate {
	return domblock.BlockTemplate{
		ID:   10,
		Name: "network",
		FormFields: []domblock.Field{
			domblock.StringField{Name: "region", Mode: domblock.FieldModeOptional},
		},
		Module: domblock.IaCModule{
			Path: "modules/network",
			Source: datasource.GenericDataSource{
				ID:   2,
				Name: "modules",
			},
		},
	}
}

func metaBlockTemplate(tmpl domblock.BlockTemplate, now time.Time) meta.WithMeta[domblock.BlockTemplate] {
	item := meta.NewMeta(
		tmpl,
		now,
		now,
		meta.RelatedField{FieldName: "Infra", ID: 3, DisplayName: "core"},
		meta.Counter{Name: "FormFields", Count: len(tmpl.FormFields)},
	)
	return item
}

func newBlockTemplateService(
	uow fakeBlockTemplateUoW,
	authorizer infraOwnerAuthorizer,
) *BlockTemplateService {
	if authorizer == nil {
		authorizer = authz.NewAuthorizer(false)
	}
	if uow.permissionRepo == nil {
		uow.permissionRepo = sameTeamPermissionRepo()
	}
	return NewBlockTemplateService(
		fakeWithBlockTemplateUoW(uow, nil),
		fakeWithBlockTemplateUoW(uow, nil),
		authorizer,
	)
}

func sameTeamPermissionRepo() fakePermissionRepo {
	return fakePermissionRepo{
		getOwnerTeamIDFunc: func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error) {
			return 1, nil
		},
	}
}

func ownerTeamPermissionRepo(owners map[meta.EntityType]map[int64]int64) fakePermissionRepo {
	return fakePermissionRepo{
		getOwnerTeamIDFunc: func(ctx context.Context, entityType meta.EntityType, entityID int64) (int64, error) {
			if ownerByID, ok := owners[entityType]; ok {
				if ownerTeamID, ok := ownerByID[entityID]; ok {
					return ownerTeamID, nil
				}
			}
			return 1, nil
		},
	}
}

func assertHasFilter(
	t *testing.T,
	opts []repository.QueryOption,
	field string,
	value any,
) {
	t.Helper()
	spec := repository.NewQuerySpec(opts...)
	for _, filter := range spec.Filters {
		if filter.Field != field || filter.Op != repository.OpEq {
			continue
		}
		assert.Equal(t, value, filter.Value)
		return
	}
	assert.Failf(t, "filter not found", "expected %s = %v in %#v", field, value, spec.Filters)
}

func TestBlockTemplateService_ListUsesInfraFilterAndAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var anyConsumerCalled bool
	repo := fakeBlockTemplateRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			spec := repository.NewQuerySpec(opts...)
			require.NotEmpty(t, spec.Filters)
			assert.Equal(t, "infra_id", spec.Filters[0].Field)
			assert.Equal(t, int64(3), spec.Filters[0].Value)
			return 1, nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.BlockTemplate], error) {
			return []meta.WithMeta[domblock.BlockTemplate]{
				metaBlockTemplate(validDomainBlockTemplate(), now),
			}, nil
		},
	}
	authorizer := fakeBlockTemplateAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalled = true
			assert.Equal(t, int64(3), entity.GetID())
			assert.Equal(t, meta.EntityTypeInfra, entity.GetType())
			return nil
		},
		requireOwnerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			t.Fatal("RequireOwner should not be used for list")
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		authorizer,
	)

	qset := &queryparams.BlockTemplateQSet{}
	qset.Update(map[string]any{"page": 1, "size": 20})
	res, err := svc.List(ctx, blockTemplateCaller, 3, qset)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	require.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].ID)
	assert.Equal(t, int64(3), res.Items[0].Infra.ID)
	assert.Equal(t, 1, res.Items[0].FormFieldCount)
}

func TestBlockTemplateService_ListMapsMissingValidatorWarning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	validator, err := filevalidation.NewMissingFileValidator(
		filevalidation.ValidatorTypeJS,
		meta.Link{ID: 11, Name: "validators"},
		"validate.js",
		filevalidation.ValidationContext{},
	)
	require.NoError(t, err)
	tmpl := validDomainBlockTemplate()
	tmpl.FormFields = nil
	tmpl.Validator = validator
	repo := fakeBlockTemplateRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 1, nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.BlockTemplate], error) {
			return []meta.WithMeta[domblock.BlockTemplate]{metaBlockTemplate(tmpl, now)}, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		nil,
	)

	res, err := svc.List(ctx, blockTemplateCaller, 3, &queryparams.BlockTemplateQSet{})
	assert.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.NotNil(t, res.Items[0].Validator)
}

func TestBlockTemplateService_GetByIDMapsAndUsesAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	validator, err := filevalidation.NewFileValidator(
		filevalidation.ValidatorTypeJS,
		meta.Link{
			ID:   11,
			Name: "validators",
		},
		"validate.js",
		[]byte("function validate() { return true; }"),
		filevalidation.ValidationContext{UserContext: map[string]any{"env": "prod"}},
	)
	require.NoError(t, err)
	tmpl := validDomainBlockTemplate()
	tmpl.Validator = validator
	var anyConsumerCalled bool
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			assert.Equal(t, int64(10), id)
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	authorizer := fakeBlockTemplateAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalled = true
			assert.Equal(t, int64(10), entity.GetID())
			assert.Equal(t, meta.EntityTypeBlockTemplate, entity.GetType())
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		authorizer,
	)

	res, err := svc.GetByID(ctx, blockTemplateCaller, 10)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	assert.Equal(t, "network", res.Name)
	require.NotNil(t, res.Validator)
	assert.Equal(t, "javascript", res.Validator.Type)
	assert.Equal(t, int64(11), res.Validator.DataSource.ID)
	assert.Equal(t, "validate.js", res.Validator.Path)
	assert.Equal(t, "modules/network", res.IaC.Path)
	assert.Equal(t, map[string]any{"env": "prod"}, res.Validator.UserContext)
}

func TestBlockTemplateService_GetByIDMapsMissingValidatorWarning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	validator, err := filevalidation.NewMissingFileValidator(
		filevalidation.ValidatorTypeJS,
		meta.Link{ID: 11, Name: "validators"},
		"validate.js",
		filevalidation.ValidationContext{},
	)
	require.NoError(t, err)
	tmpl := validDomainBlockTemplate()
	tmpl.Validator = validator
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		nil,
	)

	res, err := svc.GetByID(ctx, blockTemplateCaller, 10)
	assert.NoError(t, err)
	require.NotNil(t, res.Validator)
	assert.Contains(t, res.Validator.Error, "does not have validator file")
}

func TestBlockTemplateService_CreateHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 4, 13, 12, 0, 0, 0, time.UTC)
	var created domblock.BlockTemplate
	var createdInfraID int64
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			createdInfraID = infraID
			created = tmpl
			tmpl.ID = 15
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(
						datasource.GenericDataSource{ID: id, Name: "modules"},
						now,
						now,
					), nil
				},
			},
		},
		nil,
	)

	res, err := svc.Create(ctx, blockTemplateCaller, 3, validBlockTemplateCreateRequest())
	assert.NoError(t, err)
	assert.Equal(t, int64(15), res.ID)
	assert.Equal(t, "network", res.Name)
	assert.Equal(t, int64(3), createdInfraID)
	assert.Equal(t, "network", created.Name)
	assert.Equal(t, int64(2), created.Module.Source.ID)
	assert.Equal(t, "modules", created.Module.Source.Name)
}

func TestBlockTemplateService_CreateRejectsIaCDataSourceFromAnotherTeam(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			t.Fatal("Create should not be called when data source ownership validation fails")
			return meta.WithMeta[domblock.BlockTemplate]{}, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "modules"}, now, now), nil
				},
			},
			permissionRepo: ownerTeamPermissionRepo(map[meta.EntityType]map[int64]int64{
				meta.EntityTypeInfra:      {3: 1},
				meta.EntityTypeDataSource: {2: 2},
			}),
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, validBlockTemplateCreateRequest())
	meta.AssertValidationErrorContains(
		t,
		err,
		"iac.data_source",
		"data source does not belong to infra owner team",
	)
}

func TestBlockTemplateService_CreateRejectsValidatorDataSourceFromAnotherTeam(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:         "javascript",
		DataSourceID: 11,
		Path:         "validate.js",
	}
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			t.Fatal("Create should not be called when data source ownership validation fails")
			return meta.WithMeta[domblock.BlockTemplate]{}, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "source"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					return meta.NewMeta(
						datasource.DataFile{
							ID:   12,
							Path: path,
							Data: []byte("function validate(values, context) { return null; }"),
						},
						now,
						now,
					), nil
				},
			},
			permissionRepo: ownerTeamPermissionRepo(map[meta.EntityType]map[int64]int64{
				meta.EntityTypeInfra: {3: 1},
				meta.EntityTypeDataSource: {
					2:  1,
					11: 2,
				},
			}),
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	meta.AssertValidationErrorContains(
		t,
		err,
		"validator.data_source",
		"data source does not belong to infra owner team",
	)
}

func TestBlockTemplateService_CreateValidatesMissingRelations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.FormFields = []domblock.Field{
		domblock.ProviderField{
			Name: "aws", Mode: domblock.FieldModeOptional,
			ProviderTypeID: 5,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			Name: "vpc", Mode: domblock.FieldModeOptional,
			BlockTemplateID: 6,
			BlockAccessor:   "outputs.id",
		},
	}
	repo := fakeBlockTemplateRepo{
		existWithOptsFunc: func(
			ctx context.Context,
			ids mapset.Set[int64],
			opts ...repository.QueryOption,
		) (mapset.Set[int64], error) {
			assert.True(t, ids.Equal(mapset.NewSet[int64](6)))
			assertHasFilter(t, opts, "infra_id", int64(3))
			return mapset.NewSet[int64](), nil
		},
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			t.Fatal("Create should not be called when validation fails")
			return meta.WithMeta[domblock.BlockTemplate]{}, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "modules"}, now, now), nil
				},
			},
			providerTypeRepo: fakeProviderTypeRepo{
				existWithOptsFunc: func(
					ctx context.Context,
					ids mapset.Set[int64],
					opts ...repository.QueryOption,
				) (mapset.Set[int64], error) {
					assert.True(t, ids.Equal(mapset.NewSet[int64](5)))
					assertHasFilter(t, opts, "infra_id", int64(3))
					return mapset.NewSet[int64](), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	meta.AssertValidationErrorContains(
		t,
		err,
		"form_fields: invalid schema",
		"provider types not found under the parent infra (3): [5]",
		"block templates not found under the parent infra (3): [6]",
	)
}

func TestBlockTemplateService_CreateValidatesValidatorCode(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:         "javascript",
		DataSourceID: 11,
		Path:         "validate.js",
	}
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			t.Fatal("Create should not be called when validator validation fails")
			return meta.WithMeta[domblock.BlockTemplate]{}, nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "source"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					assert.Equal(t, int64(11), dataSourceID)
					assert.Equal(t, "validate.js", path)
					return meta.NewMeta(
						datasource.DataFile{
							ID:   12,
							Path: "validate.js",
							Data: []byte("const validate = true;"),
						},
						now,
						now,
					), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	meta.AssertValidationErrorContains(t, err, "validator must define validate(block, context) function")
}

func TestBlockTemplateService_CreateWithValidator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:         "javascript",
		DataSourceID: 11,
		Path:         "validate.js",
		UserContext:  map[string]any{"env": "prod"},
	}
	var created domblock.BlockTemplate
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			created = tmpl
			tmpl.ID = 15
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					name := "modules"
					if id == 11 {
						name = "validators"
					}
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: name}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					assert.Equal(t, int64(11), dataSourceID)
					assert.Equal(t, "validate.js", path)
					return meta.NewMeta(
						datasource.DataFile{
							ID:   12,
							Path: "validate.js",
							Data: []byte("function validate(values, context) { return null; }"),
						},
						now,
						now,
					), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	assert.NoError(t, err)
	require.NotNil(t, created.Validator)
	assert.Equal(t, int64(11), created.Validator.GetDataSource().ID)
	assert.Equal(t, "validate.js", created.Validator.GetPath())
	assert.Equal(t, map[string]any{"env": "prod"}, created.Validator.GetContext().UserContext)
}

func TestBlockTemplateService_CreateRejectsMissingValidatorFile(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:         "javascript",
		DataSourceID: 11,
		Path:         "missing.js",
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: fakeBlockTemplateRepo{},
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "source"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					return meta.WithMeta[datasource.DataFile]{}, repository.ErrNotFound
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	meta.AssertValidationErrorContains(t, err, "validator.path: data file not found")
}

func TestBlockTemplateService_CreateRejectsPartialValidator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:         "javascript",
		DataSourceID: 11,
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: fakeBlockTemplateRepo{},
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "source"}, now, now), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	meta.AssertValidationErrorContains(t, err, "validator.path: field is required")
}

func TestBlockTemplateService_UpdateHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	name := "network_v2"
	path := "modules/network-v2"
	formFields := []domblock.Field{
		domblock.ProviderField{
			Name: "aws", Mode: domblock.FieldModeOptional,
			ProviderTypeID: 5,
			ProviderAlias:  "aws",
		},
	}
	request := BlockTemplateUpdateRequest{
		Name:       &name,
		FormFields: &formFields,
		IaC:        &IaCUpdateRequest{Path: &path},
	}
	var updated domblock.BlockTemplate
	var updateInfraID int64
	var updatedFields []repository.BlockTemplateField
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
			fields ...repository.BlockTemplateField,
		) error {
			updateInfraID = infraID
			updated = tmpl
			updatedFields = fields
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			providerTypeRepo: fakeProviderTypeRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), updateInfraID)
	assert.Equal(t, "network_v2", updated.Name)
	assert.Equal(t, "modules/network-v2", updated.Module.Path)
	require.Len(t, updated.FormFields, 1)
	assert.Equal(t, domblock.FieldTypeProvider, updated.FormFields[0].GetType())
	assert.Equal(
		t,
		[]repository.BlockTemplateField{
			repository.BlockTemplateFieldName,
			repository.BlockTemplateFieldFormFields,
			repository.BlockTemplateFieldIaCPath,
		},
		updatedFields,
	)
}

func TestBlockTemplateService_UpdateRejectsIaCDataSourceFromAnotherTeam(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	dataSourceID := int64(22)
	request := BlockTemplateUpdateRequest{
		IaC: &IaCUpdateRequest{DataSourceID: &dataSourceID},
	}
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate, fields ...repository.BlockTemplateField) error {
			t.Fatal("Update should not be called when data source ownership validation fails")
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "modules"}, now, now), nil
				},
			},
			permissionRepo: ownerTeamPermissionRepo(map[meta.EntityType]map[int64]int64{
				meta.EntityTypeInfra: {3: 1},
				meta.EntityTypeDataSource: {
					2:  1,
					22: 2,
				},
			}),
		},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	meta.AssertValidationErrorContains(
		t,
		err,
		"iac.data_source",
		"data source does not belong to infra owner team",
	)
}

func TestBlockTemplateService_UpdateRejectsValidatorDataSourceFromAnotherTeam(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := BlockTemplateUpdateRequest{
		Validator: &ValidatorUpdateRequest{
			Type:         "javascript",
			DataSourceID: 33,
			Path:         "validate.js",
		},
	}
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate, fields ...repository.BlockTemplateField) error {
			t.Fatal("Update should not be called when data source ownership validation fails")
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "source"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					return meta.NewMeta(
						datasource.DataFile{
							ID:   34,
							Path: path,
							Data: []byte("function validate(values, context) { return null; }"),
						},
						now,
						now,
					), nil
				},
			},
			permissionRepo: ownerTeamPermissionRepo(map[meta.EntityType]map[int64]int64{
				meta.EntityTypeInfra: {3: 1},
				meta.EntityTypeDataSource: {
					2:  1,
					33: 2,
				},
			}),
		},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	meta.AssertValidationErrorContains(
		t,
		err,
		"validator.data_source",
		"data source does not belong to infra owner team",
	)
}

func TestBlockTemplateService_UpdateRejectsCircularDependencies(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	formFields := []domblock.Field{
		domblock.BlockField{
			Name: "vpc", Mode: domblock.FieldModeOptional,
			BlockTemplateID: 20,
			BlockAccessor:   "outputs.id",
		},
	}
	request := BlockTemplateUpdateRequest{
		FormFields: &formFields,
	}
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
			assert.True(t, ids.Equal(mapset.NewSet[int64](20)))
			return ids.Clone(), nil
		},
		findCircularDependenciesFunc: func(
			ctx context.Context,
			infraID int64,
			sourceID int64,
			targetIDs mapset.Set[int64],
		) (mapset.Set[int64], error) {
			assert.Equal(t, int64(3), infraID)
			assert.Equal(t, int64(10), sourceID)
			assert.True(t, targetIDs.Equal(mapset.NewSet[int64](20)))
			return mapset.NewSet[int64](20), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate, fields ...repository.BlockTemplateField) error {
			t.Fatal("Update should not be called when relations are circular")
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	meta.AssertValidationErrorContains(
		t,
		err,
		"form_fields: invalid schema",
		"circular dependency detected through block templates: [20]",
	)
}

func TestBlockTemplateService_UpdateAllowsAcyclicDependencies(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	formFields := []domblock.Field{
		domblock.BlockField{
			Name: "vpc", Mode: domblock.FieldModeOptional,
			BlockTemplateID: 20,
			BlockAccessor:   "outputs.id",
		},
	}
	request := BlockTemplateUpdateRequest{
		FormFields: &formFields,
	}
	var updated bool
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
			return ids.Clone(), nil
		},
		findCircularDependenciesFunc: func(
			ctx context.Context,
			infraID int64,
			sourceID int64,
			targetIDs mapset.Set[int64],
		) (mapset.Set[int64], error) {
			assert.Equal(t, int64(3), infraID)
			assert.Equal(t, int64(10), sourceID)
			assert.True(t, targetIDs.Equal(mapset.NewSet[int64](20)))
			return mapset.NewSet[int64](), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate, fields ...repository.BlockTemplateField) error {
			updated = true
			assert.Equal(t, int64(3), infraID)
			assert.Equal(t, int64(10), tmpl.ID)
			assert.Equal(t, []repository.BlockTemplateField{repository.BlockTemplateFieldFormFields}, fields)
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	assert.NoError(t, err)
	assert.True(t, updated)
}

func TestBlockTemplateService_UpdateValidator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := BlockTemplateUpdateRequest{
		Validator: &ValidatorUpdateRequest{
			Type:         "javascript",
			DataSourceID: 11,
			Path:         "validate.js",
		},
	}
	var updated domblock.BlockTemplate
	var updatedFields []repository.BlockTemplateField
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
			fields ...repository.BlockTemplateField,
		) error {
			updated = tmpl
			updatedFields = fields
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "validators"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					return meta.NewMeta(
						datasource.DataFile{
							ID:   12,
							Path: "validate.js",
							Data: []byte("function validate(values, context) { return null; }"),
						},
						now,
						now,
					), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	assert.NoError(t, err)
	require.NotNil(t, updated.Validator)
	assert.Equal(t, int64(11), updated.Validator.GetDataSource().ID)
	assert.Equal(t, "validate.js", updated.Validator.GetPath())
	assert.Equal(t, validatorUpdateFields(), updatedFields)
}

func TestBlockTemplateService_UpdateRejectsMissingValidatorFile(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := BlockTemplateUpdateRequest{
		Validator: &ValidatorUpdateRequest{
			Type:         "javascript",
			DataSourceID: 11,
			Path:         "missing.js",
		},
	}
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate, fields ...repository.BlockTemplateField) error {
			t.Fatal("Update should not be called when validator file is missing")
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "validators"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByDataSourceAndPathFunc: func(
					ctx context.Context,
					dataSourceID int64,
					path string,
				) (meta.WithMeta[datasource.DataFile], error) {
					return meta.WithMeta[datasource.DataFile]{}, repository.ErrNotFound
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, request)
	meta.AssertValidationErrorContains(t, err, "validator.path: data file not found")
}

func TestBlockTemplateService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		nil,
	)

	err := svc.Update(ctx, blockTemplateCaller, 10, BlockTemplateUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestBlockTemplateService_DeleteHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var ownerCalled bool
	var deletedID int64
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.DeletePreviewImpact{}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	authorizer := fakeBlockTemplateAuthorizer{
		requireOwnerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			ownerCalled = true
			assert.Equal(t, int64(10), entity.GetID())
			assert.Equal(t, meta.EntityTypeBlockTemplate, entity.GetType())
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{blockTemplateRepo: repo},
		authorizer,
	)

	err := svc.Delete(ctx, blockTemplateCaller, 10)
	assert.NoError(t, err)
	assert.True(t, ownerCalled)
	assert.Equal(t, int64(10), deletedID)
}

func TestBlockTemplateService_CreateSyncsInfraDataSources(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var lockedInfraID int64
	var deltaOld, deltaNew []int64
	repo := fakeBlockTemplateRepo{
		createFunc: func(
			ctx context.Context,
			infraID int64,
			tmpl domblock.BlockTemplate,
		) (meta.WithMeta[domblock.BlockTemplate], error) {
			tmpl.ID = 15
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			dataSourceRepo: fakeDataSourceRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
					return meta.NewMeta(
						datasource.GenericDataSource{ID: id, Name: "modules"},
						now,
						now,
					), nil
				},
			},
			infraRepo: fakeBlockTemplateInfraRepo{
				lockForUpdateFunc: func(ctx context.Context, id int64) error {
					lockedInfraID = id
					return nil
				},
				applyDataSourceRefCountDeltaFunc: func(
					ctx context.Context,
					infraID int64,
					oldRefs, newRefs []int64,
				) error {
					deltaOld = oldRefs
					deltaNew = newRefs
					assert.Equal(t, int64(3), infraID)
					return nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, validBlockTemplateCreateRequest())
	assert.NoError(t, err)
	assert.Equal(t, int64(3), lockedInfraID)
	assert.Nil(t, deltaOld)
	assert.Equal(t, []int64{2}, deltaNew)
}

func TestBlockTemplateService_DeleteSyncsInfraDataSources(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var deltaOld, deltaNew []int64
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.DeletePreviewImpact{}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			return nil
		},
	}
	svc := newBlockTemplateService(
		fakeBlockTemplateUoW{
			blockTemplateRepo: repo,
			infraRepo: fakeBlockTemplateInfraRepo{
				applyDataSourceRefCountDeltaFunc: func(
					ctx context.Context,
					infraID int64,
					oldRefs, newRefs []int64,
				) error {
					deltaOld = oldRefs
					deltaNew = newRefs
					return nil
				},
			},
		},
		nil,
	)

	err := svc.Delete(ctx, blockTemplateCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, []int64{2}, deltaOld)
	assert.Nil(t, deltaNew)
}
