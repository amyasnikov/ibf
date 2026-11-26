package infra

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/ibf/internal/api/rest/queryparams"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/team"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

var infraSuperuserCaller = user.User{ID: 1, IsSuperuser: true}

func TestInfraService_CreateSuperuserWithTeamCreationDisabled(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()

	repo := fakeInfraRepo{
		createFunc: func(
			ctx context.Context,
			i domaininfra.Infra,
		) (meta.WithMeta[domaininfra.Infra], error) {
			assert.Equal(t, 3, i.DedupLength)
			i.ID = 10
			return meta.NewMeta(i, now, now), nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo, teamRepo: fakeScopeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{Obj: team.Team{ID: id, AllowCreateInfra: false}}, nil
		},
	}}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.Create(ctx, infraSuperuserCaller, InfraCreateRequest{
		TeamID:      1,
		Name:        "core-network",
		Description: "Core network infra",
		Executable:  "/usr/bin/terraform",
		Type:        "terraform",
		DedupLength: 3,
	})
	assert.NoError(t, err)
	assert.Equal(t, int64(10), res.ID)
	assert.Equal(t, "core-network", res.Name)
}

func TestInfraService_CreateValidationError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uow := fakeInfraUoW{infraRepo: fakeInfraRepo{}, teamRepo: fakeScopeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{Obj: team.Team{ID: id, AllowCreateInfra: true}}, nil
		},
	}}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	_, err := svc.Create(ctx, infraSuperuserCaller, InfraCreateRequest{
		TeamID:      1,
		Name:        "",
		Description: "desc",
		Executable:  "/usr/bin/terraform",
		Type:        "terraform",
		DedupLength: 3,
	})
	meta.AssertValidationErrorContains(t, err, "field is required")
}

func TestInfraService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	items := []meta.WithMeta[domaininfra.Infra]{
		meta.NewMeta(
			domaininfra.Infra{
				ID:          1,
				Name:        "core",
				Description: "Core infra",
				Executable:  "/usr/bin/terraform",
				Type:        domaininfra.InfraTypeTerraform,
				DedupLength: 3,
				Team:        meta.Link{ID: 10},
			},
			now,
			now,
			meta.Counter{Name: "InfraScope", Count: 1},
		),
		meta.NewMeta(
			domaininfra.Infra{
				ID:          2,
				Name:        "edge",
				Description: "Edge infra",
				Executable:  "/opt/bin/terraform",
				Type:        domaininfra.InfraTypeTerraform,
				DedupLength: 4,
				Team:        meta.Link{ID: 10},
			},
			now,
			now,
			meta.Counter{Name: "InfraScope", Count: 0},
		),
	}

	repo := fakeInfraRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return len(items), nil
		},
		getListFunc: func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domaininfra.Infra], error) {
			return items, nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.InfraQSet{}
	qset.Update(map[string]any{"page": 1, "size": 20})
	res, err := svc.List(ctx, qset)
	assert.NoError(t, err)
	assert.Equal(t, 2, res.Total)
	assert.Len(t, res.Items, 2)
	assert.Equal(t, "core", res.Items[0].Name)
	assert.Equal(t, 3, res.Items[0].DedupLength)
	assert.Equal(t, 1, res.Items[0].ScopeCount)
	assert.Equal(t, "/usr/bin/terraform", res.Items[0].Executable)
}

func TestInfraService_ListPropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeInfraRepo{
		countFunc: func(ctx context.Context, opts ...repository.QueryOption) (int, error) {
			return 0, errors.New("count failed")
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	qset := &queryparams.InfraQSet{}
	qset.Update(map[string]any{"page": 1, "size": 10})
	_, err := svc.List(ctx, qset)
	assert.ErrorContains(t, err, "count failed")
}

func TestInfraService_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	item := meta.NewMeta(
		domaininfra.Infra{
			ID:          5,
			Name:        "core",
			Description: "Core infra",
			Executable:  "/usr/bin/terraform",
			Type:        domaininfra.InfraTypeTerraform,
			DedupLength: 3,
			Team:        meta.Link{ID: 10},
		},
		now,
		now,
		meta.Counter{Name: "InfraScope", Count: 2},
	)

	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return item, nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	res, err := svc.GetByID(ctx, 5)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), res.ID)
	assert.Equal(t, int64(10), res.Team.ID)
	assert.Equal(t, "core", res.Name)
	assert.Equal(t, "/usr/bin/terraform", res.Executable)
	assert.Equal(t, 3, res.DedupLength)
	assert.Equal(t, 2, res.ScopeCount)
}

func TestInfraService_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	var updated domaininfra.Infra
	var updatedFields []repository.InfraField
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(
				domaininfra.Infra{
					ID:          id,
					Name:        "core",
					Description: "Core infra",
					Executable:  "/usr/bin/terraform",
					Type:        domaininfra.InfraTypeTerraform,
					DedupLength: 3,
					Team:        meta.Link{ID: 1},
				},
				now,
				now,
			), nil
		},
		updateFunc: func(ctx context.Context, i domaininfra.Infra, fields ...repository.InfraField) error {
			assert.Equal(t, meta.Link{ID: 2, Name: "APP"}, i.Team)
			updated = i
			updatedFields = fields
			return nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo, teamRepo: fakeScopeTeamRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
			return meta.WithMeta[team.Team]{Obj: team.Team{ID: id, ShortName: "APP"}}, nil
		},
	}}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	newName := "core-updated"
	newDedupLength := 4
	newTeamID := int64(2)
	err := svc.Update(ctx, infraSuperuserCaller, 1, InfraUpdateRequest{
		TeamID:      &newTeamID,
		Name:        &newName,
		DedupLength: &newDedupLength,
	})
	assert.NoError(t, err)
	assert.Equal(t, "core-updated", updated.Name)
	assert.Equal(t, 4, updated.DedupLength)
	assert.Equal(
		t,
		[]repository.InfraField{
			repository.InfraFieldTeamID,
			repository.InfraFieldName,
			repository.InfraFieldDedupLength,
		},
		updatedFields,
	)
}

func TestInfraService_UpdateNoChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(
				domaininfra.Infra{
					ID:          id,
					Name:        "core",
					Description: "Core infra",
					Executable:  "/usr/bin/terraform",
					Type:        domaininfra.InfraTypeTerraform,
					DedupLength: 3,
					Team:        meta.Link{ID: 1},
				},
				now,
				now,
			), nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	teamID := int64(1)
	err := svc.Update(ctx, infraSuperuserCaller, 1, InfraUpdateRequest{TeamID: &teamID})
	meta.AssertValidationErrorContains(t, err, "no changes")
}

func TestInfraService_UpdateKeepsCurrentTeamWhenOmitted(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(
				domaininfra.Infra{
					ID:          id,
					Name:        "core",
					Description: "Core infra",
					Executable:  "/usr/bin/terraform",
					Type:        domaininfra.InfraTypeTerraform,
					DedupLength: 3,
					Team:        meta.Link{ID: 1},
				},
				now,
				now,
			), nil
		},
		updateFunc: func(ctx context.Context, i domaininfra.Infra, fields ...repository.InfraField) error {
			assert.Equal(t, int64(1), i.Team.ID)
			assert.Equal(t, "core-updated", i.Name)
			assert.Equal(t, []repository.InfraField{repository.InfraFieldName}, fields)
			return nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	name := "core-updated"
	err := svc.Update(ctx, infraSuperuserCaller, 1, InfraUpdateRequest{Name: &name})
	assert.NoError(t, err)
}

func TestInfraService_UpdateOpenTofuExecutable(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Now().UTC()
	sameType := string(domaininfra.InfraTypeOpenTofu)
	newExecutable := "/opt/bin/tofu"
	var updated domaininfra.Infra
	var updatedFields []repository.InfraField
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(domaininfra.Infra{
				ID: id, Name: "core", Executable: "/usr/bin/tofu",
				Type: domaininfra.InfraTypeOpenTofu, DedupLength: 3, Team: meta.Link{ID: 1},
			}, now, now), nil
		},
		updateFunc: func(ctx context.Context, i domaininfra.Infra, fields ...repository.InfraField) error {
			updated = i
			updatedFields = fields
			return nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Update(ctx, infraSuperuserCaller, 1, InfraUpdateRequest{
		Type: &sameType, Executable: &newExecutable,
	})
	assert.NoError(t, err)
	assert.Equal(t, domaininfra.InfraTypeOpenTofu, updated.Type)
	assert.Equal(t, newExecutable, updated.Executable)
	assert.Equal(t, []repository.InfraField{repository.InfraFieldExecutable}, updatedFields)
}

func TestInfraService_UpdateRejectsTypeChange(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		from domaininfra.InfraType
		to   domaininfra.InfraType
	}{
		{name: "terraform to opentofu", from: domaininfra.InfraTypeTerraform, to: domaininfra.InfraTypeOpenTofu},
		{name: "opentofu to terraform", from: domaininfra.InfraTypeOpenTofu, to: domaininfra.InfraTypeTerraform},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			newName := "must-not-persist"
			newType := string(tc.to)
			updateCalled := false
			repo := fakeInfraRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
					return meta.NewMeta(domaininfra.Infra{
						ID: id, Name: "core", Executable: "/usr/bin/terraform",
						Type: tc.from, DedupLength: 3, Team: meta.Link{ID: 1},
					}, now, now), nil
				},
				updateFunc: func(context.Context, domaininfra.Infra, ...repository.InfraField) error {
					updateCalled = true
					return nil
				},
			}
			uow := fakeInfraUoW{infraRepo: repo}
			svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

			err := svc.Update(context.Background(), infraSuperuserCaller, 1, InfraUpdateRequest{
				Name: &newName, Type: &newType,
			})
			meta.AssertValidationErrorContains(t, err, "type", "cannot be changed after creation")
			assert.IsType(t, meta.EntityValidationError{}, err)
			assert.False(t, updateCalled)
		})
	}
}

func TestInfraService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var deletedID int64
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(
				domaininfra.Infra{
					ID:          id,
					Name:        "core",
					Description: "Core infra",
					Executable:  "/usr/bin/terraform",
					Type:        domaininfra.InfraTypeTerraform,
				},
				time.Now(),
				time.Now(),
			), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.DeletePreviewImpact{}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			deletedID = id
			return nil
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Delete(ctx, infraSuperuserCaller, 42)
	assert.NoError(t, err)
	assert.Equal(t, int64(42), deletedID)
}

func TestInfraService_DeletePropagatesError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := fakeInfraRepo{
		getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error) {
			return meta.NewMeta(
				domaininfra.Infra{
					ID:          id,
					Name:        "core",
					Description: "Core infra",
					Executable:  "/usr/bin/terraform",
					Type:        domaininfra.InfraTypeTerraform,
				},
				time.Now(),
				time.Now(),
			), nil
		},
		getDeletePreviewFunc: func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
			return meta.DeletePreviewImpact{}, nil
		},
		deleteFunc: func(ctx context.Context, id int64) error {
			return errors.New("delete failed")
		},
	}
	uow := fakeInfraUoW{infraRepo: repo}
	svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))

	err := svc.Delete(ctx, infraSuperuserCaller, 1)
	assert.ErrorContains(t, err, "delete failed")
}

func TestInfraService_CreateTeamRestrictions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		repoErr error
	}{
		{name: "disabled"},
		{name: "missing", repoErr: repository.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uow := fakeInfraUoW{infraRepo: fakeInfraRepo{}, teamRepo: fakeScopeTeamRepo{
				getByIDFunc: func(ctx context.Context, id int64) (meta.WithMeta[team.Team], error) {
					assert.Equal(t, int64(42), id)
					return meta.WithMeta[team.Team]{Obj: team.Team{ID: id, ShortName: "PLAT"}}, tc.repoErr
				},
			}}
			svc := NewInfraService(fakeWithInfraUoW(uow, nil), fakeWithInfraUoW(uow, nil), authz.NewAuthorizer(false))
			_, err := svc.Create(context.Background(), user.User{ID: 2}, InfraCreateRequest{TeamID: 42})
			if tc.repoErr != nil {
				assert.ErrorIs(t, err, tc.repoErr)
			} else {
				assert.IsType(t, meta.NewAuthorizationError(""), err)
				assert.ErrorContains(t, err, "members of PLAT are not allowed to create infra")
			}
		})
	}
}
