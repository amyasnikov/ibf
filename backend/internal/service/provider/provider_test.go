package provider

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

var providerCaller = user.User{ID: 1, IsSuperuser: true}

func testProviderType() domainprovider.ProviderType {
	return domainprovider.ProviderType{
		ID:   5,
		Name: "aws",
		Link: "hashicorp/aws",
	}
}

func newProviderService(
	providerRepo fakeProviderRepo,
	providerTypeRepo fakeProviderTypeRepo,
) *ProviderService {
	uow := fakeProviderUoW{
		providerRepo:     providerRepo,
		providerTypeRepo: providerTypeRepo,
	}
	return NewProviderService(
		fakeWithProviderUoW(uow, nil),
		fakeWithProviderUoW(uow, nil),
		authz.NewAuthorizer(false),
	)
}

func TestProviderService_CreateHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC)
	var created domainprovider.Provider
	svc := newProviderService(
		fakeProviderRepo{
			createFunc: func(
				ctx context.Context,
				infraID int64,
				p domainprovider.Provider,
			) (meta.WithMeta[domainprovider.Provider], error) {
				created = p
				p.ID = 10
				result := meta.NewMeta(p, now, now)
				result.SetLink("Infra", meta.Link{ID: infraID})
				return result, nil
			},
		},
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID:   id,
					Name: "aws",
					Link: "hashicorp/aws",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
	)

	res, err := svc.Create(ctx, providerCaller, 3, ProviderCreateRequest{
		Name:           "aws-main",
		ProviderTypeID: 5,
		Values:         json.RawMessage(`{"region":"us-east-1"}`),
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, int64(3), res.Infra.ID)
	assert.Equal(t, "aws-main", res.Name)
	assert.Equal(t, "aws-main", created.Name)
	assert.Equal(t, int64(5), created.Type.ID)
}

func TestProviderService_CreateRejectsProviderTypeFromDifferentInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	svc := newProviderService(
		fakeProviderRepo{},
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 99}), nil
			},
		},
	)

	_, err := svc.Create(ctx, providerCaller, 3, ProviderCreateRequest{
		Name:           "aws-main",
		ProviderTypeID: 5,
		Values:         json.RawMessage(`{}`),
	})
	meta.AssertValidationErrorContains(t, err, "provider type does not belong to this infra")
}

func TestProviderService_CreateValidatesName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	svc := newProviderService(
		fakeProviderRepo{},
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws",
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
	)

	_, err := svc.Create(ctx, providerCaller, 3, ProviderCreateRequest{
		Name:           "Invalid-Name",
		ProviderTypeID: 5,
		Values:         json.RawMessage(`{}`),
	})
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderService_CreateValidatesValuesAgainstSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	schema := domainprovider.ProviderSchema{
		Provider: json.RawMessage(`{
			"type": "object",
			"properties": {"region": {"type": "string"}},
			"required": ["region"]
		}`),
	}
	svc := newProviderService(
		fakeProviderRepo{},
		fakeProviderTypeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error) {
				return meta.NewMeta(domainprovider.ProviderType{
					ID: id, Name: "aws", Link: "hashicorp/aws", Schema: schema,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
	)

	_, err := svc.Create(ctx, providerCaller, 3, ProviderCreateRequest{
		Name:           "aws-main",
		ProviderTypeID: 5,
		Values:         json.RawMessage(`{}`),
	})
	meta.AssertValidationErrorContains(t, err, "invalid schema")
}

func TestProviderService_ListUsesAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var anyConsumerCalled bool
	pt := testProviderType()
	providerRepo := fakeProviderRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 1, nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domainprovider.Provider], error) {
			return []meta.WithMeta[domainprovider.Provider]{
				meta.NewMeta(domainprovider.Provider{
					ID: 10, Name: "aws-main",
					Values: json.RawMessage(`{}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}),
			}, nil
		},
	}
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
	}
	uow := fakeProviderUoW{providerRepo: providerRepo}
	svc := NewProviderService(
		fakeWithProviderUoW(uow, nil),
		fakeWithProviderUoW(uow, nil),
		authorizer,
	)

	qset := &queryparams.ProviderQSet{}
	qset.Update(map[string]any{"page": 1, "size": 20})
	res, err := svc.List(ctx, providerCaller, 3, qset)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	assert.Len(t, res.Items, 1)
	assert.Equal(t, int64(5), res.Items[0].ProviderType.ID)
	assert.Equal(t, "aws", res.Items[0].ProviderType.Name)
}

func TestProviderService_GetByIDUsesAnyConsumerAuthorization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var anyConsumerCalled bool
	pt := testProviderType()
	pt.Schema = domainprovider.ProviderSchema{Provider: json.RawMessage(`{
		"type":"object",
		"properties":{
			"region":{"type":"string"},
			"token":{"type":"string","x-secret":true}
		}
	}`)}
	providerRepo := fakeProviderRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
			return meta.NewMeta(domainprovider.Provider{
				ID: id, Name: "aws-main",
				Values: json.RawMessage(`{"region":"eu-central-1","token":"secret"}`), Type: pt,
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	authorizer := fakeAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalled = true
			assert.Equal(t, int64(10), entity.GetID())
			return nil
		},
	}
	uow := fakeProviderUoW{providerRepo: providerRepo}
	svc := NewProviderService(
		fakeWithProviderUoW(uow, nil),
		fakeWithProviderUoW(uow, nil),
		authorizer,
	)

	res, err := svc.GetByID(ctx, providerCaller, 10)
	assert.NoError(t, err)
	assert.True(t, anyConsumerCalled)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, int64(5), res.ProviderType.ID)
	assert.Equal(t, "aws", res.ProviderType.Name)
	assert.JSONEq(t, `{"region":"eu-central-1"}`, string(res.Values))
}

func TestProviderServiceUpdateValuesPreservesSecrets(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pt := testProviderType()
	pt.Schema = domainprovider.ProviderSchema{Provider: json.RawMessage(`{
		"type":"object",
		"properties":{
			"region":{"type":"string"},
			"token":{"type":"string","x-secret":true}
		}
	}`)}
	var updated domainprovider.Provider
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(context.Context, int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: 10, Name: "aws-main", Type: pt,
					Values: json.RawMessage(`{"region":"old","token":"secret"}`),
				}, time.Now(), time.Now(), meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(_ context.Context, p domainprovider.Provider, _ ...repository.ProviderField) error {
				updated = p
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	values := json.RawMessage(`{"region":"new"}`)
	assert.NoError(t, svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values}))
	assert.JSONEq(t, `{"region":"new","token":"secret"}`, string(updated.Values))
}

func TestProviderService_UpdateNameAndValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	pt := testProviderType()
	var updated domainprovider.Provider
	var updatedFields []repository.ProviderField
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-old",
					Values: json.RawMessage(`{"region":"us-west-2"}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(ctx context.Context, p domainprovider.Provider, fields ...repository.ProviderField) error {
				updated = p
				updatedFields = fields
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	name := "aws-new"
	values := json.RawMessage(`{"region":"eu-west-1"}`)
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Name: &name, Values: &values})
	assert.NoError(t, err)
	assert.Equal(t, "aws-new", updated.Name)
	assert.JSONEq(t, `{"region":"eu-west-1"}`, string(updated.Values))
	assert.Equal(
		t,
		[]repository.ProviderField{repository.ProviderFieldName, repository.ProviderFieldValues},
		updatedFields,
	)
}

func TestProviderService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	pt := testProviderType()
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-main",
					Values: json.RawMessage(`{}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
		fakeProviderTypeRepo{},
	)

	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestProviderService_UpdateValidatesValuesAgainstSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	pt := testProviderType()
	pt.Schema = domainprovider.ProviderSchema{
		Provider: json.RawMessage(`{
			"type": "object",
			"properties": {"region": {"type": "string"}},
			"required": ["region"]
		}`),
	}
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-main",
					Values: json.RawMessage(`{"region":"us-east-1"}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
		fakeProviderTypeRepo{},
	)

	values := json.RawMessage(`{"wrong":"field"}`)
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values})
	meta.AssertValidationErrorContains(t, err, "invalid schema")
}

func TestProviderService_UpdateNameOnly(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	pt := testProviderType()
	var updated domainprovider.Provider
	var updatedFields []repository.ProviderField
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-old",
					Values: json.RawMessage(`{"region":"us-east-1"}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(ctx context.Context, p domainprovider.Provider, fields ...repository.ProviderField) error {
				updated = p
				updatedFields = fields
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	name := "aws-renamed"
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Name: &name})
	assert.NoError(t, err)
	assert.Equal(t, "aws-renamed", updated.Name)
	assert.Equal(t, []repository.ProviderField{repository.ProviderFieldName}, updatedFields)
}

func TestProviderService_DeleteHappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	pt := testProviderType()
	var deletedID int64
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-main",
					Values: json.RawMessage(`{}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
				return meta.DeletePreviewImpact{}, nil
			},
			deleteFunc: func(ctx context.Context, id int64) error {
				deletedID = id
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	err := svc.Delete(ctx, providerCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(10), deletedID)
}

func TestProviderSecretChanges(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []string{"/provider/1/values/a", "/provider/1/values/b", "/provider/1/values/c"},
		providerSecretChanges(1,
			map[string]any{"/a": "x", "/b": nil, "/same": "s"},
			map[string]any{"/a": "y", "/c": "z", "/same": "s"},
		))
	assert.Equal(t, []string{}, providerSecretChanges(1, map[string]any{}, map[string]any{}))
}
