package block

import (
	"context"
	"testing"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

var blockTemplateCaller = user.User{ID: 1, IsSuperuser: true}

func validBlockTemplateCreateRequest() BlockTemplateCreateRequest {
	return BlockTemplateCreateRequest{
		Name: "network",
		FormFields: []domblock.Field{
			domblock.StringField{BaseField: domblock.BaseField{Name: "region"}},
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
			domblock.StringField{BaseField: domblock.BaseField{Name: "region"}},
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
		meta.RelatedField{FieldName: "DataSource", ID: tmpl.Module.Source.ID, DisplayName: tmpl.Module.Source.Name},
	)
	if tmpl.Validator != nil {
		item.SetLink(
			"ValidatorFile",
			meta.Link{ID: tmpl.Validator.File.ID, Name: tmpl.Validator.File.Path},
		)
	}
	return item
}

func newBlockTemplateService(
	uow fakeBlockTemplateUoW,
	authorizer InfraOwnerAuthorizer,
) *BlockTemplateService {
	if authorizer == nil {
		authorizer = authz.NewAuthorizer(false)
	}
	return NewBlockTemplateService(
		withBlockTemplateUoW(uow, nil),
		withBlockTemplateUoW(uow, nil),
		authorizer,
	)
}

func TestBlockTemplateService_ListUsesInfraFilterAndAnyGranteeAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var anyGranteeCalled bool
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
		requireAnyGranteeFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyGranteeCalled = true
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

	res, err := svc.List(ctx, blockTemplateCaller, 3, repository.WithPage(1), repository.WithPageSize(20))
	assert.NoError(t, err)
	assert.True(t, anyGranteeCalled)
	require.Len(t, res.Items, 1)
	assert.Equal(t, int64(10), res.Items[0].ID)
	assert.Equal(t, int64(3), res.Items[0].Infra.ID)
}

func TestBlockTemplateService_GetByIDMapsAndUsesAnyGranteeAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	validator := domblock.NewJSValidator(
		datasource.DataFile{
			ID:   12,
			Path: "validate.js",
			Data: []byte("function validate() { return true; }"),
		},
		domblock.ValidationContext{UserContext: map[string]any{"env": "prod"}},
		0,
	)
	tmpl := validDomainBlockTemplate()
	tmpl.Validator = validator
	var anyGranteeCalled bool
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			assert.Equal(t, int64(10), id)
			return metaBlockTemplate(tmpl, now), nil
		},
	}
	authorizer := fakeBlockTemplateAuthorizer{
		requireAnyGranteeFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyGranteeCalled = true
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
	assert.True(t, anyGranteeCalled)
	assert.Equal(t, "network", res.Name)
	assert.Equal(t, "javascript", res.Validator.Type)
	assert.Equal(t, int64(12), res.Validator.File.ID)
	assert.Equal(t, "modules/network", res.IaC.Path)
	assert.Equal(t, map[string]any{"env": "prod"}, res.Validator.Context)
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

func TestBlockTemplateService_CreateValidatesMissingRelations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.FormFields = []domblock.Field{
		domblock.ProviderField{
			BaseField:      domblock.BaseField{Name: "aws"},
			ProviderTypeID: 5,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "vpc"},
			BlockTemplateID: 6,
			BlockAccessor:   "outputs.id",
		},
	}
	repo := fakeBlockTemplateRepo{
		existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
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
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return mapset.NewSet[int64](), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	assert.ErrorContains(t, err, "form_fields: invalid schema")
	assert.ErrorContains(t, err, "provider types do not exist: [5]")
	assert.ErrorContains(t, err, "block templates do not exist: [6]")
}

func TestBlockTemplateService_CreateValidatesValidatorCode(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	request := validBlockTemplateCreateRequest()
	request.Validator = &ValidatorCreateRequest{
		Type:   "javascript",
		FileID: 12,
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
					return meta.NewMeta(datasource.GenericDataSource{ID: id, Name: "modules"}, now, now), nil
				},
			},
			dataFileRepo: fakeDataFileRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.DataFile], error) {
					return meta.NewMeta(datasource.DataFile{ID: id, Path: "validate.js"}, now, now), nil
				},
				fillContentsFunc: func(ctx context.Context, df *datasource.DataFile) error {
					df.Data = []byte("const validate = true;")
					return nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockTemplateCaller, 3, request)
	assert.ErrorContains(t, err, "validator must define validate(values, context) function")
}

func TestBlockTemplateService_UpdateHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	name := "network_v2"
	path := "modules/network-v2"
	request := BlockTemplateUpdateRequest{
		Name: &name,
		FormFields: []domblock.Field{
			domblock.ProviderField{
				BaseField:      domblock.BaseField{Name: "aws"},
				ProviderTypeID: 5,
				ProviderAlias:  "aws",
			},
		},
		IaC: &IaCUpdateRequest{Path: &path},
	}
	var updated domblock.BlockTemplate
	var updateInfraID int64
	repo := fakeBlockTemplateRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
			return metaBlockTemplate(validDomainBlockTemplate(), now), nil
		},
		updateFunc: func(ctx context.Context, infraID int64, tmpl domblock.BlockTemplate) error {
			updateInfraID = infraID
			updated = tmpl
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
	assert.ErrorContains(t, err, "no changes to update")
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
