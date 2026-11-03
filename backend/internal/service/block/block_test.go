package block

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/api/rest/queryparams"
	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

var blockCaller = user.User{ID: 1, IsSuperuser: true}

func validDomainBlock() domblock.Block {
	tmpl := validDomainBlockTemplate()
	tmpl.FormFields = []domblock.Field{
		domblock.StringField{
			Name: "region",
			Mode: domblock.FieldModeRequired,
		},
	}
	return domblock.Block{
		ID:       20,
		Name:     "prd_network",
		Template: tmpl,
		Scope: domblock.ScopeLink{
			ID:           4,
			Name:         "prod",
			Deduplicator: "prd_",
			Infra:        meta.Link{ID: 3, Name: "core"},
		},
		Values: map[string]any{"region": "eu-central-1"},
		Status: domblock.BlockStatusNew,
	}
}

func validDomainBlockWithParent(parentID int64) domblock.Block {
	blk := validDomainBlock()
	blk.Template.FormFields = []domblock.Field{
		domblock.BlockField{
			Name: "parent", Mode: domblock.FieldModeOptional,
			BlockTemplateID: 10,
			BlockAccessor:   "outputs.id",
		},
	}
	blk.Values = map[string]any{"parent": parentID}
	return blk
}

func metaBlock(blk domblock.Block, now time.Time) meta.WithMeta[domblock.Block] {
	return meta.NewMeta(blk, now, now)
}

func metaInfraScope(id, infraID int64) meta.WithMeta[domaininfra.InfraScope] {
	scope := domaininfra.InfraScope{
		ID:           id,
		Name:         "prod",
		Deduplicator: "prd_",
		Infra: domaininfra.Infra{
			ID:          infraID,
			Name:        "core",
			DedupLength: 4,
		},
	}
	return meta.NewMeta(scope, time.Now().UTC(), time.Now().UTC())
}

func newBlockService(uow fakeBlockUoW, authorizer blockAuthorizer) *BlockService {
	if authorizer == nil {
		authorizer = fakeBlockAuthorizer{}
	}
	return NewBlockService(
		fakeWithBlockUoW(uow, nil),
		fakeWithBlockUoW(uow, nil),
		authorizer,
		func(int64, int) api.APIClient { return fakeValidationAPIClient{} },
		10,
	)
}

func hasFilter(spec repository.QuerySpec, field string, value any) bool {
	for _, f := range spec.Filters {
		if f.Field == field && f.Op == repository.OpEq && f.Value == value {
			return true
		}
	}
	return false
}

func TestBlockService_ListUsesInfraPermissionAndInfraFilter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var infraAuthorized bool
	blockRepo := fakeBlockRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			assert.True(t, infraAuthorized)
			spec := repository.NewQuerySpec(opts...)
			assert.True(t, hasFilter(spec, "infra_id", int64(3)))
			assert.True(t, hasFilter(spec, "scope_id", int64(4)))
			assert.Equal(t, 2, spec.Page)
			assert.Equal(t, 10, spec.PageSize)
			return 1, nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domblock.Block], error) {
			return []meta.WithMeta[domblock.Block]{metaBlock(validDomainBlock(), now)}, nil
		},
	}
	unexpected := func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error {
		t.Fatal("only RequireAnyConsumer should be used for infra block list")
		return nil
	}
	authorizer := fakeBlockAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			infraAuthorized = true
			assert.Equal(t, int64(3), entity.GetID())
			assert.Equal(t, meta.EntityTypeInfra, entity.GetType())
			return nil
		},
		requireScopeConsumerFunc: unexpected,
		requireOwnerFunc:         unexpected,
	}
	svc := newBlockService(fakeBlockUoW{blockRepo: blockRepo}, authorizer)

	qset := &queryparams.BlockQSet{}
	qset.Update(map[string]any{"page": 2, "size": 10, "scope": 4})
	res, err := svc.List(ctx, blockCaller, 3, qset)

	require.NoError(t, err)
	assert.True(t, infraAuthorized)
	require.Len(t, res.Items, 1)
	assert.Equal(t, int64(20), res.Items[0].ID)
	assert.Equal(t, meta.Link{ID: 4, Name: "prod"}, res.Items[0].Scope)
	assert.Equal(t, meta.Link{ID: 3, Name: "core"}, res.Items[0].Infra)
	assert.Equal(t, int64(10), res.Items[0].BlockTemplate.ID)
}

func TestBlockService_ListResolvesSavedFilterWithinInfra(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name         string
		scopeInfraID int64
		filterErr    error
		wantApplied  bool
	}{
		{name: "scope in infra", scopeInfraID: 3, wantApplied: true},
		{name: "scope in another infra", scopeInfraID: 8},
		{name: "missing filter", filterErr: repository.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			var spec repository.QuerySpec
			svc := newBlockService(fakeBlockUoW{
				blockRepo: fakeBlockRepo{
					countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
						spec = repository.NewQuerySpec(opts...)
						return 0, nil
					},
					getListFunc: func(
						ctx context.Context,
						opts ...repository.QueryOption,
					) ([]meta.WithMeta[domblock.Block], error) {
						return []meta.WithMeta[domblock.Block]{}, nil
					},
				},
				savedFilterRepo: fakeSavedFilterRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[savedfilter.SavedFilter], error) {
						assert.Equal(t, int64(12), id)
						filter := savedfilter.SavedFilter{
							ID:      12,
							Type:    savedfilter.BlockSavedFilterType,
							BoundTo: 4,
							Filters: map[string]any{"status": "applied"},
						}
						return meta.NewMeta(filter, time.Now().UTC(), time.Now().UTC()), tt.filterErr
					},
				},
				infraScopeRepo: fakeInfraScopeRepo{
					getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
						assert.Equal(t, int64(4), id)
						return metaInfraScope(4, tt.scopeInfraID), nil
					},
				},
			}, nil)

			qset := &queryparams.BlockQSet{}
			qset.Update(map[string]any{"saved_filter": 12})
			_, err := svc.List(ctx, blockCaller, 3, qset)

			require.NoError(t, err)
			assert.True(t, hasFilter(spec, "infra_id", int64(3)))
			assert.Equal(t, tt.wantApplied, hasFilter(spec, "status", "applied"))
			assert.Equal(t, tt.wantApplied, hasFilter(spec, "scope_id", int64(4)))
		})
	}
}

func TestBlockService_CreateRejectsTemplateFromDifferentInfra(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	templateItem := metaBlockTemplate(validDomainBlockTemplate(), time.Now().UTC())
	templateItem.SetLink("Infra", meta.Link{ID: 8, Name: "other"})
	blockRepo := fakeBlockRepo{
		createFunc: func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error) {
			t.Fatal("Create should not be called when template infra differs")
			return meta.WithMeta[domblock.Block]{}, nil
		},
	}
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: blockRepo,
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
			blockTemplateRepo: fakeBlockTemplateRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
					return templateItem, nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockCaller, BlockCreateRequest{
		ScopeID:         4,
		Name:            "network",
		BlockTemplateID: 10,
		Values:          map[string]any{"region": "eu-central-1"},
	})

	require.Error(t, err)
	meta.AssertValidationErrorContains(
		t,
		err,
		"block_template",
		"block template does not belong to scope infra",
	)
}

func TestBlockService_CreateValidatesAndPersistsMutatedBlock(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var gotInfraID int64
	var gotLimit int
	var created domblock.Block
	validator, err := filevalidation.NewFileValidator(
		filevalidation.ValidatorTypeJS,
		meta.Link{ID: 11, Name: "validators"},
		"validate.js",
		[]byte(`
				function validate(block) {
					block.name = "router";
					block.values.region = "eu-west-1";
				}
			`),
		filevalidation.ValidationContext{},
	)
	require.NoError(t, err)
	tmpl := validDomainBlockTemplate()
	tmpl.FormFields = []domblock.Field{
		domblock.StringField{
			Name: "region",
			Mode: domblock.FieldModeRequired,
		},
	}
	tmpl.Validator = validator
	svc := NewBlockService(
		fakeWithBlockUoW(fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return mapset.NewSet[int64](), nil
				},
				createFunc: func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error) {
					assert.Equal(t, int64(4), scopeID)
					created = b
					b.ID = 21
					return metaBlock(b, time.Now().UTC()), nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return mapset.NewSet[int64](), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
			blockTemplateRepo: fakeBlockTemplateRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
					return metaBlockTemplate(tmpl, time.Now().UTC()), nil
				},
			},
		}, nil),
		fakeWithBlockUoW(fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return mapset.NewSet[int64](), nil
				},
				createFunc: func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error) {
					assert.Equal(t, int64(4), scopeID)
					created = b
					b.ID = 21
					return metaBlock(b, time.Now().UTC()), nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return mapset.NewSet[int64](), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
			blockTemplateRepo: fakeBlockTemplateRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
					return metaBlockTemplate(tmpl, time.Now().UTC()), nil
				},
			},
		}, nil),
		fakeBlockAuthorizer{},
		func(infraID int64, queryLimit int) api.APIClient {
			gotInfraID = infraID
			gotLimit = queryLimit
			return fakeValidationAPIClient{}
		},
		7,
	)

	res, err := svc.Create(ctx, blockCaller, BlockCreateRequest{
		ScopeID:         4,
		Name:            "network",
		BlockTemplateID: 10,
		Values:          map[string]any{"region": "eu-central-1"},
	})

	require.NoError(t, err)
	assert.Equal(t, int64(21), res.ID)
	assert.Equal(t, "router", res.Name)
	assert.Equal(t, int64(3), gotInfraID)
	assert.Equal(t, 7, gotLimit)
	assert.Equal(t, "router", created.Name)
	assert.Equal(t, map[string]any{"region": "eu-west-1"}, created.Values)
	assert.Equal(t, domblock.BlockStatusNew, created.Status)
}

func TestBlockService_CreateValidatesMissingRelationsAndSkipsOptionalNil(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tmpl := validDomainBlockTemplate()
	tmpl.FormFields = []domblock.Field{
		domblock.ProviderField{
			Name:           "provider",
			Mode:           domblock.FieldModeRequired,
			ProviderTypeID: 2,
			ProviderAlias:  "aws",
		},
		domblock.BlockField{
			Name:            "parent",
			Mode:            domblock.FieldModeRequired,
			BlockTemplateID: 10,
			BlockAccessor:   "outputs.id",
		},
		domblock.BlockField{
			Name:            "optional_parent",
			Mode:            domblock.FieldModeOptional,
			BlockTemplateID: 10,
			BlockAccessor:   "outputs.id",
		},
	}
	var checkedBlockIDs, checkedProviderIDs mapset.Set[int64]
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				existWithOptsFunc: func(
					ctx context.Context,
					ids mapset.Set[int64],
					opts ...repository.QueryOption,
				) (mapset.Set[int64], error) {
					checkedBlockIDs = ids.Clone()
					assertHasFilter(t, opts, "scope_id", int64(4))
					return mapset.NewSet[int64](), nil
				},
				createFunc: func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error) {
					t.Fatal("Create should not be called when relations are missing")
					return meta.WithMeta[domblock.Block]{}, nil
				},
			},
			providerRepo: fakeProviderRepo{
				existWithOptsFunc: func(
					ctx context.Context,
					ids mapset.Set[int64],
					opts ...repository.QueryOption,
				) (mapset.Set[int64], error) {
					checkedProviderIDs = ids.Clone()
					assertHasFilter(t, opts, "infra_id", int64(3))
					return mapset.NewSet[int64](), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
			blockTemplateRepo: fakeBlockTemplateRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.BlockTemplate], error) {
					return metaBlockTemplate(tmpl, time.Now().UTC()), nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockCaller, BlockCreateRequest{
		ScopeID:         4,
		Name:            "network",
		BlockTemplateID: 10,
		Values: map[string]any{
			"provider": json.Number("88"),
			"parent":   json.Number("99"),
		},
	})

	require.Error(t, err)
	assert.True(t, checkedBlockIDs.Equal(mapset.NewSet[int64](99)))
	assert.True(t, checkedProviderIDs.Equal(mapset.NewSet[int64](88)))
	meta.AssertValidationErrorContains(
		t,
		err,
		"$.provider: provider 88 not found in infra 3",
		"$.parent: block 99 not found in scope 4",
	)
}

func TestBlockService_CreateRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	checkedLock := false
	created := false
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				createFunc: func(ctx context.Context, scopeID int64, b domblock.Block) (meta.WithMeta[domblock.Block], error) {
					created = true
					return meta.WithMeta[domblock.Block]{}, nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					checkedLock = true
					assert.Equal(t, int64(4), id)
					scope := metaInfraScope(4, 3).Obj
					scope.LockedByJob = meta.Link{ID: 11}
					return meta.NewMeta(
						scope,
						time.Now().UTC(),
						time.Now().UTC(),
					), nil
				},
			},
			jobRepo: fakeBlockJobRepo{
				getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
					return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
				},
			},
		},
		nil,
	)

	_, err := svc.Create(ctx, blockCaller, BlockCreateRequest{
		ScopeID:         4,
		Name:            "network",
		BlockTemplateID: 10,
		Values:          map[string]any{"region": "eu-central-1"},
	})

	assertEntityLockedError(t, err)
	assert.True(t, checkedLock)
	assert.False(t, created)
}

func TestBlockService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlock()
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
					t.Fatal("Update should not be called for no-op request")
					return nil
				},
			},
		},
		nil,
	)
	name := blk.Name
	values := jsonValues(blk.Values)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{
		Name:   &name,
		Values: &values,
	})

	require.Error(t, err)
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestBlockService_UpdateValuesPreservesSecret(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlock()
	blk.Template.FormFields = append(blk.Template.FormFields, domblock.StringField{
		Name: "token", Mode: domblock.FieldModeRequired,
		Secret: true,
	})
	blk.Values["token"] = "secret"
	values := map[string]any{"region": "eu-west-1"}
	var updated domblock.Block
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(context.Context, int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				existFunc: func(_ context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
				updateFunc: func(_ context.Context, _ int64, block domblock.Block, _ ...repository.BlockField) error {
					updated = block
					return nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(_ context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(context.Context, int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{Values: &values})

	require.NoError(t, err)
	assert.Equal(t, map[string]any{"region": "eu-west-1", "token": "secret"}, updated.Values)
}

func TestBlockService_UpdateRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	updated := false
	blk := validDomainBlock()
	name := "prd_router"
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
					updated = true
					return nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					assert.Equal(t, int64(4), id)
					scope := metaInfraScope(4, 3).Obj
					scope.LockedByJob = meta.Link{ID: 11}
					return meta.NewMeta(
						scope,
						time.Now().UTC(),
						time.Now().UTC(),
					), nil
				},
			},
			jobRepo: fakeBlockJobRepo{
				getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
					return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{Name: &name})

	assertEntityLockedError(t, err)
	assert.False(t, updated)
}

func TestBlockService_UpdateRejectsCircularDependencies(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlockWithParent(25)
	values := map[string]any{"parent": int64(30)}
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					assert.True(t, ids.Equal(mapset.NewSet[int64](30)))
					return ids.Clone(), nil
				},
				findCircularDependenciesFunc: func(
					ctx context.Context,
					scopeID int64,
					sourceID int64,
					targetIDs mapset.Set[int64],
				) (mapset.Set[int64], error) {
					assert.Equal(t, int64(4), scopeID)
					assert.Equal(t, int64(20), sourceID)
					assert.True(t, targetIDs.Equal(mapset.NewSet[int64](30)))
					return mapset.NewSet[int64](30), nil
				},
				updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
					t.Fatal("Update should not be called when relations are circular")
					return nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{
		Values: &values,
	})

	meta.AssertValidationErrorContains(
		t,
		err,
		"values: invalid schema",
		"$.parent: circular dependency: block 30 already depends on this block",
	)
}

func TestBlockService_UpdateRejectsRelatedBlockWithDifferentTemplate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlockWithParent(25)
	values := map[string]any{"parent": int64(30)}
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				existWithOptsFunc: func(
					ctx context.Context,
					ids mapset.Set[int64],
					opts ...repository.QueryOption,
				) (mapset.Set[int64], error) {
					assertHasFilter(t, opts, "scope_id", int64(4))
					if hasFilter(repository.NewQuerySpec(opts...), "block_template_id", int64(10)) {
						return mapset.NewSet[int64](), nil
					}
					return ids.Clone(), nil
				},
				updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
					t.Fatal("Update should not be called when a related block uses a different template")
					return nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{
		Values: &values,
	})

	meta.AssertValidationErrorContains(t, err, "block must use block template 10")
}

func TestBlockService_ValidateRejectsProviderWithDifferentType(t *testing.T) {
	t.Parallel()

	blk := validDomainBlock()
	blk.Template.FormFields = []domblock.Field{
		domblock.ProviderField{
			Name:           "provider",
			Mode:           domblock.FieldModeRequired,
			ProviderTypeID: 2,
		},
	}
	blk.Values = map[string]any{"provider": int64(88)}
	uow := fakeBlockUoW{
		blockRepo: fakeBlockRepo{
			existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
				return ids.Clone(), nil
			},
		},
		providerRepo: fakeProviderRepo{
			existWithOptsFunc: func(
				ctx context.Context,
				ids mapset.Set[int64],
				opts ...repository.QueryOption,
			) (mapset.Set[int64], error) {
				assertHasFilter(t, opts, "infra_id", int64(3))
				if hasFilter(repository.NewQuerySpec(opts...), "provider_type_id", int64(2)) {
					return mapset.NewSet[int64](), nil
				}
				return ids.Clone(), nil
			},
		},
	}

	err := newBlockService(uow, nil).validate(context.Background(), uow, 3, &blk)

	meta.AssertValidationErrorContains(t, err, "$.provider: provider must have provider type 2")
}

func TestBlockService_UpdateAllowsAcyclicDependencies(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlockWithParent(25)
	values := map[string]any{"parent": int64(30)}
	var updated bool
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
				findCircularDependenciesFunc: func(
					ctx context.Context,
					scopeID int64,
					sourceID int64,
					targetIDs mapset.Set[int64],
				) (mapset.Set[int64], error) {
					assert.Equal(t, int64(4), scopeID)
					assert.Equal(t, int64(20), sourceID)
					assert.True(t, targetIDs.Equal(mapset.NewSet[int64](30)))
					return mapset.NewSet[int64](), nil
				},
				updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
					updated = true
					assert.Equal(t, int64(4), scopeID)
					assert.Equal(t, map[string]any{"parent": int64(30)}, b.Values)
					assert.Equal(t, []repository.BlockField{repository.BlockFieldValues}, fields)
					return nil
				},
			},
			providerRepo: fakeProviderRepo{
				existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
					return ids.Clone(), nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					return metaInfraScope(4, 3), nil
				},
			},
		},
		nil,
	)

	err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{
		Values: &values,
	})

	assert.NoError(t, err)
	assert.True(t, updated)
}

func TestBlockService_UpdateMarksOnlyAppliedBlockChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     domblock.BlockStatus
		wantStatus domblock.BlockStatus
		wantFields []repository.BlockField
	}{
		{
			name:       "new stays new",
			status:     domblock.BlockStatusNew,
			wantStatus: domblock.BlockStatusNew,
			wantFields: []repository.BlockField{repository.BlockFieldName},
		},
		{
			name:       "applied becomes changed",
			status:     domblock.BlockStatusApplied,
			wantStatus: domblock.BlockStatusChanged,
			wantFields: []repository.BlockField{repository.BlockFieldName, repository.BlockFieldStatus},
		},
		{
			name:       "changed stays changed",
			status:     domblock.BlockStatusChanged,
			wantStatus: domblock.BlockStatusChanged,
			wantFields: []repository.BlockField{repository.BlockFieldName},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			blk := validDomainBlock()
			blk.Status = tt.status
			name := "router"
			var gotStatus domblock.BlockStatus
			var gotFields []repository.BlockField
			svc := newBlockService(
				fakeBlockUoW{
					blockRepo: fakeBlockRepo{
						getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
							return metaBlock(blk, time.Now().UTC()), nil
						},
						existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
							return ids.Clone(), nil
						},
						updateFunc: func(ctx context.Context, scopeID int64, b domblock.Block, fields ...repository.BlockField) error {
							gotStatus = b.Status
							gotFields = fields
							return nil
						},
					},
					providerRepo: fakeProviderRepo{
						existFunc: func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error) {
							return ids.Clone(), nil
						},
					},
					infraScopeRepo: fakeInfraScopeRepo{
						getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
							return metaInfraScope(4, 3), nil
						},
					},
				},
				nil,
			)

			err := svc.Update(ctx, blockCaller, 20, BlockUpdateRequest{Name: &name})

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, gotStatus)
			assert.Equal(t, tt.wantFields, gotFields)
		})
	}
}

func TestBlockService_GetByIDAuthorizesAnyConsumerAndDeleteScopeConsumer(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	blk := validDomainBlock()
	blk.Template.FormFields = append(blk.Template.FormFields, domblock.StringField{
		Name: "token", Mode: domblock.FieldModeOptional,
		Secret: true,
	})
	blk.Values["token"] = "secret"
	anyConsumerCalls, scopeConsumerCalls := 0, 0
	blockRepo := fakeBlockRepo{
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.NewDeletePreviewImpact(nil, nil), nil
		},
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
			assert.Equal(t, int64(20), id)
			return metaBlock(blk, time.Now().UTC()), nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			assert.Equal(t, int64(20), id)
			return nil
		},
	}
	authorizer := fakeBlockAuthorizer{
		requireAnyConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			anyConsumerCalls++
			assert.Equal(t, int64(20), entity.GetID())
			assert.Equal(t, meta.EntityTypeBlock, entity.GetType())
			return nil
		},
		requireScopeConsumerFunc: func(
			ctx context.Context,
			repo repository.PermissionRepository,
			caller user.User,
			entity authz.Entity,
			opts ...authz.AuthorizerOption,
		) error {
			scopeConsumerCalls++
			assert.Equal(t, int64(20), entity.GetID())
			assert.Equal(t, meta.EntityTypeBlock, entity.GetType())
			return nil
		},
	}
	svc := newBlockService(fakeBlockUoW{
		blockRepo: blockRepo,
		infraScopeRepo: fakeInfraScopeRepo{
			getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
				return metaInfraScope(4, 3), nil
			},
		},
	}, authorizer)

	item, err := svc.GetByID(ctx, blockCaller, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(20), item.ID)
	assert.Equal(t, domblock.BlockStatusNew, item.Status)
	assert.Equal(t, map[string]any{"region": "eu-central-1"}, item.Values)

	err = svc.Delete(ctx, blockCaller, 20)
	require.NoError(t, err)
	assert.Equal(t, 1, anyConsumerCalls)
	assert.Equal(t, 1, scopeConsumerCalls)
}

func TestBlockService_DeleteRejectsLockedScope(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	deleted := false
	blk := validDomainBlock()
	svc := newBlockService(
		fakeBlockUoW{
			blockRepo: fakeBlockRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domblock.Block], error) {
					return metaBlock(blk, time.Now().UTC()), nil
				},
				deleteFunc: func(ctx context.Context, id int64) error {
					deleted = true
					return nil
				},
			},
			infraScopeRepo: fakeInfraScopeRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.InfraScope], error) {
					assert.Equal(t, int64(4), id)
					scope := metaInfraScope(4, 3).Obj
					scope.LockedByJob = meta.Link{ID: 11}
					return meta.NewMeta(
						scope,
						time.Now().UTC(),
						time.Now().UTC(),
					), nil
				},
			},
			jobRepo: fakeBlockJobRepo{
				getByIDFunc: func(ctx context.Context, id int64) (domainjob.Job, error) {
					return domainjob.Job{ID: id, Workflow: domainjob.WorkflowApplyPlanned}, nil
				},
			},
		},
		nil,
	)

	err := svc.Delete(ctx, blockCaller, 20)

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
