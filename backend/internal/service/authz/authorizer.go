package authz

import (
	"context"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type Authorizer struct {
	disabled bool
}

func NewAuthorizer(disabled bool) *Authorizer {
	return &Authorizer{disabled: disabled}
}

func (a *Authorizer) RequireSuperuser(ctx context.Context, caller user.User) error {
	if a.disabled {
		return nil
	}
	if !caller.IsSuperuser {
		return meta.NewAuthorizationError("only superusers can perform this action")
	}
	return nil
}

func (a *Authorizer) RequireAnyTeam(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	teamIDs ...int64,
) error {
	if a.disabled || caller.IsSuperuser {
		return nil
	}
	member, err := repo.IsUserInTeams(ctx, caller.ID, teamIDs...)
	if err != nil {
		return err
	}
	if !member {
		return meta.NewAuthorizationError("user is not in a team that owns the job")
	}
	return nil
}

// user must be in a team that owns the entity
func (a *Authorizer) RequireOwner(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity Entity,
	opts ...AuthorizerOption,
) (err error) {
	o := getOptions(opts...)
	if a.disabled {
		return nil
	}
	if caller.IsSuperuser {
		return nil
	}
	var ownerTeamID int64
	if o.owningTeamID == 0 {
		ownerTeamID, err = repo.GetOwnerTeamID(ctx, entity.GetType(), entity.GetID())
		if err != nil {
			return
		}
	} else {
		ownerTeamID = o.owningTeamID
	}
	isUserInTeam, err := repo.IsUserInTeams(ctx, caller.ID, ownerTeamID)
	if err != nil {
		return err
	}
	if !isUserInTeam {
		return meta.NewAuthorizationError("user is not in the team that owns the infra")
	}
	return nil
}

// user must be in a team that is granted access to the tenant the entity belongs to
func (a *Authorizer) RequireTenantGrantee(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity Entity,
	opts ...AuthorizerOption,
) (err error) {
	o := getOptions(opts...)
	if a.disabled {
		return
	}
	if caller.IsSuperuser {
		return
	}
	err = a.RequireOwner(ctx, repo, caller, entity, opts...)
	if err == nil {
		return
	}
	if e, ok := errors.AsType[meta.SimpleError](err); !ok || e.Kind != meta.ErrorKindAuthorization {
		return
	}
	var granteeTeamID int64
	if o.granteeTeamID == 0 {
		granteeTeamID, err = repo.GetGranteeTeamID(ctx, entity.GetType(), entity.GetID())
		if err != nil {
			return
		}
	} else {
		granteeTeamID = o.granteeTeamID
	}
	isUserInTeam, err := repo.IsUserInTeams(ctx, caller.ID, granteeTeamID)
	if err != nil {
		return err
	}
	if !isUserInTeam {
		return meta.NewAuthorizationError("user is not in the team that is granted access to the tenant")
	}
	return nil
}

// user must be in a team that is granted access to any of the tenants within the infra the entity belongs to
func (a *Authorizer) RequireAnyGrantee(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity Entity,
	opts ...AuthorizerOption,
) (err error) {
	if a.disabled {
		return
	}
	if caller.IsSuperuser {
		return
	}
	err = a.RequireOwner(ctx, repo, caller, entity, opts...)
	if err == nil {
		return
	}
	if e, ok := errors.AsType[meta.SimpleError](err); !ok || e.Kind != meta.ErrorKindAuthorization {
		return
	}
	granteeTeamIDs, err := repo.GetAllGranteeTeamIDs(ctx, entity.GetType(), entity.GetID())
	if err != nil {
		return err
	}
	isUserInTeams, err := repo.IsUserInTeams(ctx, caller.ID, granteeTeamIDs...)
	if err != nil {
		return err
	}
	if !isUserInTeams {
		return meta.NewAuthorizationError(
			"user is not in any of the teams that are granted access to the tenants within the infra",
		)
	}
	return nil
}
