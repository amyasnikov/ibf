package provider

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

var providerCaller = user.User{ID: 1, IsSuperuser: true}

func testServiceProviderValues(raw string) map[string]any {
	var values map[string]any
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		panic(err)
	}
	return values
}

func serviceProviderValuesJSON(values map[string]any) string {
	encoded, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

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
		Values:         testServiceProviderValues(`{"region":"us-east-1"}`),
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
		Values:         testServiceProviderValues(`{}`),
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
		Values:         testServiceProviderValues(`{}`),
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
		Values:         testServiceProviderValues(`{}`),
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
					Values: testServiceProviderValues(`{}`), Type: pt,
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
				Values: testServiceProviderValues(`{"region":"eu-central-1","token":"secret"}`), Type: pt,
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
	assert.JSONEq(t, `{"region":"eu-central-1"}`, serviceProviderValuesJSON(res.EffectiveValues))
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
					Values: testServiceProviderValues(`{"region":"old","token":"secret"}`),
				}, time.Now(), time.Now(), meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(_ context.Context, p domainprovider.Provider, _ ...repository.ProviderField) error {
				updated = p
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	values := testServiceProviderValues(`{"region":"new"}`)
	assert.NoError(t, svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values}))
	assert.JSONEq(t, `{"region":"new","token":"secret"}`, serviceProviderValuesJSON(updated.Values))
}

func TestProviderService_UpdateChangesValuesOnly(t *testing.T) {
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
					Values: testServiceProviderValues(`{"region":"us-west-2"}`), Type: pt,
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

	values := testServiceProviderValues(`{"region":"eu-west-1"}`)
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values})
	assert.NoError(t, err)
	assert.Equal(t, "aws-old", updated.Name)
	assert.JSONEq(t, `{"region":"eu-west-1"}`, serviceProviderValuesJSON(updated.Values))
	assert.Equal(t, []repository.ProviderField{repository.ProviderFieldValues}, updatedFields)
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
					Values: testServiceProviderValues(`{}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
		fakeProviderTypeRepo{},
	)

	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func secretsProviderType() domainprovider.ProviderType {
	pt := testProviderType()
	pt.Schema = domainprovider.ProviderSchema{Provider: json.RawMessage(`{
		"type":"object",
		"properties":{
			"region":{"type":"string"},
			"token":{"type":"string","x-secret":true},
			"credentials":{"type":"object","properties":{
				"username":{"type":"string"},
				"password":{"type":"string","x-secret":true}
			}}
		}
	}`)}
	return pt
}

const storedProviderValues = `{
	"region":"eu",
	"token":"secret",
	"credentials":{"username":"alice","password":"old-password"}
}`

func TestProviderService_UpdateRejectsUnchangedValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	updateCalled := false
	svc := newProviderService(
		fakeProviderRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
				return meta.NewMeta(domainprovider.Provider{
					ID: id, Name: "aws-main", Type: secretsProviderType(),
					Values: testServiceProviderValues(storedProviderValues),
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
			updateFunc: func(context.Context, domainprovider.Provider, ...repository.ProviderField) error {
				updateCalled = true
				return nil
			},
		},
		fakeProviderTypeRepo{},
	)

	// stored secrets are omitted and every other value equals the stored one
	values := testServiceProviderValues(`{"region":"eu","credentials":{"username":"alice"}}`)
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
	assert.False(t, updateCalled)
}

func TestProviderService_UpdateTreatsSecretsAsChange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:    "top-level secret with the stored value",
			request: `{"region":"eu","token":"secret","credentials":{"username":"alice"}}`,
			expected: `{
				"region":"eu","token":"secret","credentials":{"username":"alice","password":"old-password"}
			}`,
		},
		{
			name:    "nested secret rotated",
			request: `{"region":"eu","credentials":{"username":"alice","password":"new-password"}}`,
			expected: `{
				"region":"eu","token":"secret","credentials":{"username":"alice","password":"new-password"}
			}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			now := time.Now().UTC()
			var updated domainprovider.Provider
			var updatedFields []repository.ProviderField
			svc := newProviderService(
				fakeProviderRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
						return meta.NewMeta(domainprovider.Provider{
							ID: id, Name: "aws-main", Type: secretsProviderType(),
							Values: testServiceProviderValues(storedProviderValues),
						}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
					},
					updateFunc: func(
						_ context.Context, p domainprovider.Provider, fields ...repository.ProviderField,
					) error {
						updated = p
						updatedFields = fields
						return nil
					},
				},
				fakeProviderTypeRepo{},
			)

			values := testServiceProviderValues(tt.request)
			err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values})
			assert.NoError(t, err)
			assert.Equal(t, []repository.ProviderField{repository.ProviderFieldValues}, updatedFields)
			assert.JSONEq(t, tt.expected, serviceProviderValuesJSON(updated.Values))
		})
	}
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
					Values: testServiceProviderValues(`{"region":"us-east-1"}`), Type: pt,
				}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
			},
		},
		fakeProviderTypeRepo{},
	)

	values := testServiceProviderValues(`{"wrong":"field"}`)
	err := svc.Update(ctx, providerCaller, 10, ProviderUpdateRequest{Values: &values})
	meta.AssertValidationErrorContains(t, err, "invalid schema")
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
					Values: testServiceProviderValues(`{}`), Type: pt,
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

func TestProviderServiceGetByIDReturnsEffectiveValuesAndMetadata(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	pt := testProviderType()
	pt.Schema = domainprovider.ProviderSchema{Provider: json.RawMessage(`{
		"type":"object",
		"properties":{"region":{"type":"string"},"token":{"type":"string","x-secret":true}}
	}`)}
	pt.DefaultValues = map[string]any{"region": "eu-central-1", "token": "default"}
	repo := fakeProviderRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.Provider], error) {
			return meta.NewMeta(domainprovider.Provider{
				ID: id, Name: "aws-main", Type: pt, Values: map[string]any{},
			}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
		},
	}
	svc := newProviderService(repo, fakeProviderTypeRepo{})
	result, err := svc.GetByID(context.Background(), providerCaller, 10)
	assert.NoError(t, err)
	assert.Equal(t, map[string]any{"region": "eu-central-1"}, result.EffectiveValues)
	assert.Equal(t, map[string]domainprovider.ValueMeta{
		"/region": {Source: domainprovider.ProviderTypeValueSource},
		"/token":  {Secret: true, Source: domainprovider.ProviderTypeValueSource},
	}, result.ValueMeta)
}

func TestProviderServiceCreateDefaultsSatisfyRequiredValues(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	var created domainprovider.Provider
	providerRepo := fakeProviderRepo{createFunc: func(
		ctx context.Context, infraID int64, p domainprovider.Provider,
	) (meta.WithMeta[domainprovider.Provider], error) {
		created = p
		return meta.NewMeta(p, now, now), nil
	}}
	typeRepo := fakeProviderTypeRepo{getByIDFunc: func(
		ctx context.Context, id int64,
	) (meta.WithMeta[domainprovider.ProviderType], error) {
		return meta.NewMeta(domainprovider.ProviderType{
			ID: id, Name: "aws", Link: "hashicorp/aws",
			Schema: domainprovider.ProviderSchema{Provider: json.RawMessage(`{
				"type":"object","properties":{"region":{"type":"string"}},"required":["region"]
			}`)},
			DefaultValues: map[string]any{"region": "eu-central-1"},
		}, now, now, meta.RelatedField{FieldName: "Infra", ID: 3}), nil
	}}
	svc := newProviderService(providerRepo, typeRepo)
	_, err := svc.Create(context.Background(), providerCaller, 3, ProviderCreateRequest{
		Name: "aws-main", ProviderTypeID: 5, Values: map[string]any{},
	})
	assert.NoError(t, err)
	assert.Equal(t, map[string]any{}, created.Values)
}

func TestUpdateProviderKeepsSyncOwnedValues(t *testing.T) {
	t.Parallel()

	managed := domainprovider.Provider{
		ID: 1, Name: "switch", ManagedBySync: true, Values: map[string]any{"host": "a"},
		Type: domainprovider.ProviderType{ID: 2, SyncRule: &domainprovider.SyncRule{}},
	}
	values := map[string]any{"host": "b"}
	no, yes := false, true

	_, _, err := updateProvider(managed, ProviderUpdateRequest{Values: &values})
	assert.ErrorContains(t, err, "cannot change while managed by sync")

	p, changes, err := updateProvider(managed, ProviderUpdateRequest{Values: &values, ManagedBySync: &no})
	assert.NoError(t, err)
	assert.False(t, p.ManagedBySync)
	assert.Equal(t, "b", p.Values["host"])
	assert.Equal(t, []repository.ProviderField{
		repository.ProviderFieldManagedBySync, repository.ProviderFieldValues,
	}, changes)

	manual := managed
	manual.ManagedBySync = false
	_, _, err = updateProvider(manual, ProviderUpdateRequest{Values: &values, ManagedBySync: &yes})
	assert.ErrorContains(t, err, "cannot change while managed by sync")

	manual.Type.SyncRule = nil
	_, _, err = updateProvider(manual, ProviderUpdateRequest{ManagedBySync: &yes})
	assert.ErrorContains(t, err, "no sync rule")
}

func TestUpdateProviderSkipsUnchangedValues(t *testing.T) {
	t.Parallel()

	managed := domainprovider.Provider{
		ID: 1, Name: "switch", ManagedBySync: true, Values: map[string]any{"host": "a"},
		Type: domainprovider.ProviderType{ID: 2, SyncRule: &domainprovider.SyncRule{}},
	}
	same := map[string]any{"host": "a"}
	no := false

	p, changes, err := updateProvider(managed, ProviderUpdateRequest{Values: &same, ManagedBySync: &no})
	assert.NoError(t, err)
	assert.False(t, p.ManagedBySync)
	assert.Equal(t, []repository.ProviderField{repository.ProviderFieldManagedBySync}, changes)

	manual := managed
	manual.ManagedBySync = false
	_, _, err = updateProvider(manual, ProviderUpdateRequest{Values: &same})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}
