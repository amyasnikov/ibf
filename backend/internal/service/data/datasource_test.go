package data

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	domainaudit "github.com/amyasnikov/ibf/internal/domain/audit"
	"github.com/amyasnikov/ibf/internal/domain/datasource"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

func TestDataSourceService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	createdAt := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	items := []meta.WithMeta[datasource.GenericDataSource]{
		meta.NewMeta(
			datasource.GenericDataSource{
				ID:         1,
				Name:       "local-one",
				Type:       datasource.DataSourceTypeLocal,
				TypeValues: map[string]any{},
			},
			createdAt,
			updatedAt,
			meta.Counter{Name: "DataFile", Count: 2},
		),
		meta.NewMeta(
			datasource.GenericDataSource{
				ID:   2,
				Name: "git-one",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url":    "https://example.com/repo.git",
					"branch": "main",
				},
			},
			createdAt,
			updatedAt,
			meta.Counter{Name: "DataFile", Count: 5},
		),
	}

	repo := fakeDataSourceRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(items), nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.GenericDataSource], error) {
			return items, nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	qset := &queryparams.DataSourceQSet{}
	qset.Update(map[string]any{"page": 3, "size": 50})
	res, err := service.List(ctx, superuserCaller, qset)
	assert.NoError(t, err)
	assert.Equal(t, len(items), res.Total)
	assert.True(t, res.LastPage) // page 3 * size 50 >= total 2
	if assert.Len(t, res.Items, 2) {
		assert.Equal(t, int64(1), res.Items[0].ID)
		assert.Equal(t, "local-one", res.Items[0].Name)
		assert.Equal(t, "local", res.Items[0].Type)
		assert.Equal(t, 2, res.Items[0].DataFileCount)
		assert.Equal(t, createdAt, res.Items[0].CreatedAt)
		assert.Equal(t, updatedAt, res.Items[0].UpdatedAt)
		assert.Equal(t, int64(2), res.Items[1].ID)
		assert.Equal(t, "git", res.Items[1].Type)
		assert.Equal(t, 5, res.Items[1].DataFileCount)
	}
}

func TestDataSourceService_ListAppliesReadAccessUnlessBypass(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cases := []struct {
		name       string
		authorizer infraOwnerAuthorizer
		caller     user.User
		wantRead   bool
	}{
		{"regular user filtered", fakeDataAuthorizer{bypass: false}, user.User{ID: 7}, true},
		{"superuser bypasses", authz.NewAuthorizer(false), user.User{ID: 7, IsSuperuser: true}, false},
		{"disabled auth bypasses", authz.NewAuthorizer(true), user.User{ID: 7}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seenCountSpec, seenListSpec repository.QuerySpec
			repo := fakeDataSourceRepo{
				countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
					seenCountSpec = repository.NewQuerySpec(opts...)
					return 0, nil
				},
				getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[datasource.GenericDataSource], error) {
					seenListSpec = repository.NewQuerySpec(opts...)
					return nil, nil
				},
			}
			uow := fakeDataSourceUoW{dataSourceRepo: repo}
			svc := NewDataSourceService(
				fakeWithDataSourceUoW(uow, nil),
				fakeWithDataSourceUoW(uow, nil),
				tc.authorizer,
			)
			qset := &queryparams.DataSourceQSet{}
			qset.SetCaller(tc.caller)
			qset.Update(map[string]any{"page": 1, "size": 10})

			_, err := svc.List(ctx, tc.caller, qset)
			require.NoError(t, err)
			for _, spec := range []repository.QuerySpec{seenCountSpec, seenListSpec} {
				if tc.wantRead {
					require.NotNil(t, spec.ComplexFilters.DataSourceReadAccess)
					assert.Equal(t, tc.caller.ID, spec.ComplexFilters.DataSourceReadAccess.UserID)
				} else {
					assert.Nil(t, spec.ComplexFilters.DataSourceReadAccess)
				}
			}
		})
	}
}

func TestDataSourceService_ListPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeDataSourceRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, errors.New("count failed")
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	qset := &queryparams.DataSourceQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := service.List(ctx, superuserCaller, qset)
	assert.ErrorContains(t, err, "count failed")
}

func TestDataSourceService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	item := meta.NewMeta(
		datasource.GenericDataSource{
			ID:   9,
			Name: "source",
			Type: datasource.DataSourceTypeGit,
			TypeValues: map[string]any{
				"url":      "https://example.com/repo.git",
				"branch":   "main",
				"password": "secret",
			},
		},
		now,
		now,
		meta.Counter{Name: "DataFile", Count: 4},
	)

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			return item, nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		fakeDataAuthorizer{
			requireAnyConsumerFunc: func(
				ctx context.Context,
				repo repository.PermissionRepository,
				caller user.User,
				entity authz.Entity,
				opts ...authz.AuthorizerOption,
			) error {
				assert.Equal(t, meta.EntityTypeDataSource, entity.GetType())
				assert.Equal(t, int64(9), entity.GetID())
				return nil
			},
		},
	)

	res, err := service.GetByID(ctx, superuserCaller, 9)
	assert.NoError(t, err)
	assert.Equal(t, int64(9), res.ID)
	assert.Equal(t, "source", res.Name)
	assert.Equal(t, "git", res.Type)
	assert.Equal(t, "https://example.com/repo.git", res.TypeValues["url"])
	assert.NotContains(t, res.TypeValues, "password")
	assert.Equal(t, 4, res.DataFileCount)
	assert.Equal(t, now, res.CreatedAt)
	assert.Equal(t, now, res.UpdatedAt)
}

func TestDataSourceService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	var created datasource.GenericDataSource

	var capturedTeamID int64
	repo := fakeDataSourceRepo{
		createFunc: func(ctx context.Context, teamID int64, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error) {
			created = ds
			capturedTeamID = teamID
			ds.ID = 21
			return meta.NewMeta(ds, now, now, meta.RelatedField{FieldName: "Team", ID: teamID}), nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	res, err := service.Create(ctx, superuserCaller, DataSourceCreateRequest{
		TeamID: 10,
		Name:   "local-source",
		Type:   "local",
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(21), res.ID)
	assert.Equal(t, int64(10), res.Team.ID)
	assert.Equal(t, "local-source", res.Name)
	assert.Equal(t, "local-source", created.Name)
	assert.Equal(t, int64(10), capturedTeamID)
	assert.Equal(t, datasource.DataSourceTypeLocal, created.Type)
}

func TestDataSourceService_CreateRecordsAuditWithoutPassword(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	repo := fakeDataSourceRepo{
		createFunc: func(ctx context.Context, teamID int64, ds datasource.GenericDataSource) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds.ID = 21
			return meta.NewMeta(ds, now, now, testTeamField), nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeDataSourceUoW{dataSourceRepo: repo, auditRepo: recordingAuditRepo(&entries)}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(context.Background(), superuserCaller, DataSourceCreateRequest{
		TeamID: testTeamID,
		Name:   "git-one",
		Type:   "git",
		TypeValues: map[string]any{
			"url": "https://example.com/repo.git", "branch": "main", "username": "bot", "password": "hunter2",
		},
	})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	entry := entries[0]
	assert.Equal(t, domainaudit.ActionCreate, entry.Action)
	assert.Equal(t, meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: 21, Name: "git-one"}, entry.Object)
	assert.Equal(t, meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: 21, Name: "git-one"}, entry.Context)
	assert.Equal(t, []int64{testTeamID}, entry.OwnerTeams)
	assert.Equal(t, []string{"/data_source/21/type_values/password"}, entry.Diff.SecretChanges)
	data, err := json.Marshal(entry.Diff.Changes)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "hunter2")
	assert.NotContains(t, string(data), "password")
}

func TestDataSourceService_UpdateRecordsPasswordAsSecretChange(t *testing.T) {
	t.Parallel()

	now := time.Now()
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "git-one",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url": "https://example.com/repo.git", "branch": "main", "username": "bot", "password": "old",
					"include_patterns": []any{"**"},
				},
			}
			return meta.NewMeta(ds, now, now, testTeamField), nil
		},
		updateFunc: func(context.Context, datasource.GenericDataSource, ...repository.DataSourceField) error {
			return nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeDataSourceUoW{dataSourceRepo: repo, auditRepo: recordingAuditRepo(&entries)}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(context.Background(), superuserCaller, 5, DataSourceUpdateRequest{
		TypeValues: map[string]any{"branch": "develop", "password": "new"},
	})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, domainaudit.ActionUpdate, entries[0].Action)
	assert.Equal(t, []domainaudit.Change{{
		Op: "replace", Path: "/data_source/5/type_values/branch", Old: "main", Value: "develop",
	}}, entries[0].Diff.Changes)
	assert.Equal(t, []string{"/data_source/5/type_values/password"}, entries[0].Diff.SecretChanges)
}

func TestDataSourceService_CreateRejectsInvalidType(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeDataSourceUoW{dataSourceRepo: fakeDataSourceRepo{}}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(ctx, superuserCaller, DataSourceCreateRequest{
		TeamID: 10,
		Name:   "bad",
		Type:   "unknown",
	})
	meta.AssertValidationErrorContains(t, err, "invalid datasource type")
}

func TestDataSourceService_CreateRejectsUnknownTypeValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeDataSourceUoW{dataSourceRepo: fakeDataSourceRepo{}}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(ctx, superuserCaller, DataSourceCreateRequest{
		TeamID: 10,
		Name:   "git-source",
		Type:   "git",
		TypeValues: map[string]any{
			"url":     "https://example.com/repo.git",
			"branch":  "main",
			"unknown": "value",
		},
	})
	meta.AssertValidationErrorContains(t, err, "type_values.unknown")
}

func TestDataSourceService_CreateRejectsInvalidTypeValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeDataSourceUoW{dataSourceRepo: fakeDataSourceRepo{}}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.Create(ctx, superuserCaller, DataSourceCreateRequest{
		TeamID: 10,
		Name:   "git-source",
		Type:   "git",
		TypeValues: map[string]any{
			"url":    123,
			"branch": "main",
		},
	})
	meta.AssertValidationErrorContains(t, err, "type_values.url")
}

func TestDataSourceService_UpdateLocalName(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	var updated datasource.GenericDataSource
	var updatedFields []repository.DataSourceField

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:         id,
				Name:       "old",
				Type:       datasource.DataSourceTypeLocal,
				TypeValues: map[string]any{},
			}
			return meta.NewMeta(ds, now, now), nil
		},
		updateFunc: func(ctx context.Context, ds datasource.GenericDataSource, fields ...repository.DataSourceField) error {
			updated = ds
			updatedFields = fields
			return nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	name := "new-name"
	err := service.Update(ctx, superuserCaller, 2, DataSourceUpdateRequest{Name: &name})
	assert.NoError(t, err)
	assert.Equal(t, "new-name", updated.Name)
	assert.Equal(t, []repository.DataSourceField{repository.DataSourceFieldName}, updatedFields)
}

func TestDataSourceService_UpdateGitTypeValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	var updated datasource.GenericDataSource
	var updatedFields []repository.DataSourceField

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "git-one",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url":    "https://example.com/repo.git",
					"branch": "main",
				},
			}
			return meta.NewMeta(ds, now, now), nil
		},
		updateFunc: func(ctx context.Context, ds datasource.GenericDataSource, fields ...repository.DataSourceField) error {
			updated = ds
			updatedFields = fields
			return nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 5, DataSourceUpdateRequest{
		TypeValues: map[string]any{
			"branch": "develop",
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, "develop", updated.TypeValues["branch"])
	assert.Equal(t, []repository.DataSourceField{repository.DataSourceFieldTypeValues}, updatedFields)
}

func TestDataSourceService_UpdateRejectsNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:         id,
				Name:       "local",
				Type:       datasource.DataSourceTypeLocal,
				TypeValues: map[string]any{},
			}
			return meta.NewMeta(ds, now, now), nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataSourceUpdateRequest{})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestDataSourceService_UpdateRejectsUnchangedTypeValues(t *testing.T) {
	t.Parallel()

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "git",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url":    "https://example.com/repo.git",
					"branch": "main",
				},
			}
			return meta.NewMeta(ds, time.Now(), time.Now()), nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(context.Background(), superuserCaller, 1, DataSourceUpdateRequest{
		TypeValues: map[string]any{"branch": "main"},
	})
	meta.AssertValidationErrorContains(t, err, "no changes to update")
}

func TestDataSourceService_UpdateIgnoresUnknownTypeValues(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	var updated datasource.GenericDataSource
	var updatedFields []repository.DataSourceField

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "git",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url":    "https://example.com/repo.git",
					"branch": "main",
				},
			}
			return meta.NewMeta(ds, now, now), nil
		},
		updateFunc: func(ctx context.Context, ds datasource.GenericDataSource, fields ...repository.DataSourceField) error {
			updated = ds
			updatedFields = fields
			return nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataSourceUpdateRequest{
		TypeValues: map[string]any{
			"branch":  "dev",
			"unknown": "value",
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, "dev", updated.TypeValues["branch"])
	_, exists := updated.TypeValues["unknown"]
	assert.False(t, exists)
	assert.Equal(t, []repository.DataSourceField{repository.DataSourceFieldTypeValues}, updatedFields)
}

func TestDataSourceService_UpdateRejectsInvalidTypeValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "git",
				Type: datasource.DataSourceTypeGit,
				TypeValues: map[string]any{
					"url":    "https://example.com/repo.git",
					"branch": "main",
				},
			}
			return meta.NewMeta(ds, now, now), nil
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Update(ctx, superuserCaller, 1, DataSourceUpdateRequest{
		TypeValues: map[string]any{
			"url": 123,
		},
	})
	meta.AssertValidationErrorContains(t, err, "type_values.url")
}

func TestDataSourceService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	deletedID := int64(0)

	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:         id,
				Name:       "local-source",
				Type:       datasource.DataSourceTypeLocal,
				TypeValues: map[string]any{},
			}
			return meta.NewMeta(ds, time.Now(), time.Now()), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.NewDeletePreviewImpact(nil, []meta.DeletePreviewEntity{{
				Entity: meta.EntityTypeDataFile,
				Items:  []meta.Link{{ID: 8, Name: "a.txt"}},
			}}), nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeDataSourceUoW{dataSourceRepo: repo, auditRepo: recordingAuditRepo(&entries)}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	err := service.Delete(ctx, superuserCaller, 13)
	assert.NoError(t, err)
	assert.Equal(t, int64(13), deletedID)
	if assert.Len(t, entries, 1) {
		assert.Equal(t, domainaudit.ActionDelete, entries[0].Action)
		changes := entries[0].Diff.Changes
		if assert.Len(t, changes, 2) {
			assert.Equal(t, "/data_source/13", changes[0].Path)
			assert.Equal(t, domainaudit.Change{
				Op:   "remove",
				Path: "/data_file/8",
				Old:  meta.EntityLink{EntityType: meta.EntityTypeDataFile, ID: 8, Name: "a.txt"},
			}, changes[1])
		}
	}
}

func TestDataSourceService_ScheduleSync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC)
	argsJSON, err := json.Marshal(map[string]any{"data_source_id": 44})
	assert.NoError(t, err)

	var lockedEntityID, lockedJobID int64
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:         id,
				Name:       "git-one",
				Type:       datasource.DataSourceTypeGit,
				TypeValues: map[string]any{"url": "https://example.com/repo.git", "branch": "main"},
			}
			return meta.NewMeta(
				ds, now, now,
				meta.RelatedField{FieldName: "Team", ID: 7, DisplayName: "owners"},
			), nil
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
		) (job.Job, error) {
			capturedStarter = starter
			capturedOwnerTeams = ownerTeams
			capturedArgs = args
			return job.Job{
				ID:        99,
				Workflow:  job.WorkflowDSSync,
				Status:    job.JobStatusPending,
				Arguments: argsJSON,
			}, nil
		},
	}
	var entries []domainaudit.Entry
	uow := fakeDataSourceUoW{dataSourceRepo: repo, jobRunner: jobRunner, auditRepo: recordingAuditRepo(&entries)}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	res, err := service.ScheduleSync(ctx, superuserCaller, 44)
	assert.NoError(t, err)
	assert.Equal(t, int64(99), res.ID)
	assert.Equal(t, "datasource_sync", res.Workflow)
	assert.Equal(t, "pending", res.Status)
	assert.Equal(t, meta.Link{ID: 1, Name: "admin"}, capturedStarter)
	assert.Equal(t, []int64{7}, capturedOwnerTeams)
	if syncArgs, ok := capturedArgs.(*SyncArgs); assert.True(t, ok) {
		assert.Equal(t, int64(44), syncArgs.DataSourceID)
	}
	assert.Equal(t, int64(44), lockedEntityID)
	assert.Equal(t, int64(99), lockedJobID)
	if assert.Len(t, entries, 1) {
		assert.Equal(t, domainaudit.ActionExecute, entries[0].Action)
		assert.Equal(
			t,
			meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: 44, Name: "git-one"},
			entries[0].Object,
		)
		assert.Equal(
			t,
			meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: 44, Name: "git-one"},
			entries[0].Context,
		)
		assert.Equal(t, []int64{7}, entries[0].OwnerTeams)
		assert.Nil(t, entries[0].Diff)
		if assert.NotNil(t, entries[0].Job) {
			assert.Equal(t, int64(99), entries[0].Job.ID)
			assert.Equal(t, "datasource_sync", entries[0].Job.Workflow)
			assert.JSONEq(t, `{"data_source_id":44}`, string(entries[0].Job.Arguments))
		}
	}
}

func TestDataSourceService_ScheduleSyncRejectsWhenAlreadySyncing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	lockingJobID := int64(11)
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:          id,
				Name:        "git-syncing",
				Type:        datasource.DataSourceTypeGit,
				TypeValues:  map[string]any{"url": "https://example.com/repo.git", "branch": "main"},
				LockedByJob: meta.Link{ID: lockingJobID},
			}
			return meta.NewMeta(ds, now, now), nil
		},
	}
	var scheduled bool
	uow := fakeDataSourceUoW{
		dataSourceRepo: repo,
		jobRunner: fakeJobRunner{
			runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (job.Job, error) {
				scheduled = true
				return job.Job{}, nil
			},
		},
	}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.ScheduleSync(ctx, superuserCaller, 1)
	var locked meta.EntityLockedError
	require.ErrorAs(t, err, &locked)
	assert.Equal(t, meta.ErrorKindEntityLocked, locked.ErrorKind())
	assert.Equal(t, meta.EntityTypeDataSource, locked.Entity)
	assert.Equal(t, int64(1), locked.EntityID)
	assert.Equal(t, lockingJobID, locked.JobID)
	assert.False(t, scheduled)
}

func TestDataSourceService_ScheduleSyncRejectsLocal(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	var scheduled bool
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:   id,
				Name: "local-one",
				Type: datasource.DataSourceTypeLocal,
			}
			return meta.NewMeta(ds, now, now), nil
		},
	}
	uow := fakeDataSourceUoW{
		dataSourceRepo: repo,
		jobRunner: fakeJobRunner{
			runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (job.Job, error) {
				scheduled = true
				return job.Job{}, nil
			},
		},
	}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.ScheduleSync(ctx, superuserCaller, 1)
	var validation meta.EntityValidationError
	require.ErrorAs(t, err, &validation)
	assert.Equal(t, meta.ErrorKindValidation, validation.ErrorKind())
	assert.Equal(t, []string{"local data sources cannot be synced"}, validation.GeneralErrors)
	assert.False(t, scheduled)
}

func TestDataSourceService_ScheduleSyncPropagatesJobRunnerError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now()
	repo := fakeDataSourceRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[datasource.GenericDataSource], error) {
			ds := datasource.GenericDataSource{
				ID:         id,
				Name:       "git",
				Type:       datasource.DataSourceTypeGit,
				TypeValues: map[string]any{"url": "https://example.com/repo.git", "branch": "main"},
			}
			return meta.NewMeta(ds, now, now), nil
		},
		updateFieldsFunc: func(ctx context.Context, id int64, fields ...repository.Field) error {
			return nil
		},
	}
	jobRunner := fakeJobRunner{
		runJobFunc: func(ctx context.Context, _ int64, args portsjobrunner.JobArgs) (job.Job, error) {
			return job.Job{}, errors.New("job runner failed")
		},
	}
	uow := fakeDataSourceUoW{dataSourceRepo: repo, jobRunner: jobRunner}
	service := NewDataSourceService(
		fakeWithDataSourceUoW(uow, nil),
		fakeWithDataSourceUoW(uow, nil),
		authz.NewAuthorizer(false),
	)

	_, err := service.ScheduleSync(ctx, superuserCaller, 1)
	assert.ErrorContains(t, err, "job runner failed")
}
