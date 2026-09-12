package auth

import (
	"context"
	"time"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/utils"
)

// create new user and sync its groups from external IDP
func syncNewUser(ctx context.Context, identity portsauth.Identity, uow AuthUoW) (meta.WithMeta[user.User], error) {
	usr := user.User{
		Username:       identity.Username,
		Email:          identity.Email,
		IdentitySource: user.IdentitySourceLDAP,
	}
	if err := usr.Validate(); err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	metaUser, err := uow.UserRepo().Create(ctx, usr)
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	team_IDs, err := syncTeams(ctx, identity, uow.TeamRepo())
	if err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	if err := syncTeamMembership(ctx, metaUser.Obj.ID, team_IDs, uow.TeamRepo()); err != nil {
		return meta.WithMeta[user.User]{}, err
	}
	return metaUser, nil
}

// update existing user and sync its groups from external IDP
func syncExistinguser(
	ctx context.Context,
	metaUser *meta.WithMeta[user.User],
	identity portsauth.Identity,
	uow AuthUoW,
) error {
	metaUser.Obj.Email = identity.Email
	err := uow.UserRepo().Update(ctx, metaUser.Obj, repository.UserFieldEmail)
	if err != nil {
		return err
	}
	metaUser.UpdatedAt = time.Now()
	team_IDs, err := syncTeams(ctx, identity, uow.TeamRepo())
	if err != nil {
		return err
	}
	if err := syncTeamMembership(ctx, metaUser.Obj.ID, team_IDs, uow.TeamRepo()); err != nil {
		return err
	}
	return nil
}

func groupToTeam(group portsauth.ExternalGroup, idSource user.IdentitySource) team.Team {
	t := team.Team{
		FullName:       group.Name,
		ExternalID:     group.ID,
		IdentitySource: idSource,
	}
	t.ConvertToShortName(group.Name)
	return t
}

func syncTeams(ctx context.Context, identity portsauth.Identity, repo repository.TeamRepository) ([]int64, error) {
	existingTeams, err := repo.GetList(
		ctx,
		repository.WithIdentitySource(identity.Source),
		repository.WithExternalGroups(utils.ConvertSlice(
			identity.Groups, func(a portsauth.ExternalGroup) (string, bool) { return a.ID, true }),
		),
	)
	if err != nil {
		return nil, err
	}
	teamMap := make(map[string]team.Team, len(existingTeams.Items))
	for _, metateam := range existingTeams.Items {
		teamMap[metateam.Obj.ExternalID] = metateam.Obj
	}
	teamsToCreate := []team.Team{}
	for _, group := range identity.Groups {
		if _, ok := teamMap[group.ID]; !ok {
			t := groupToTeam(group, identity.Source)
			if err := t.Validate(); err != nil {
				return nil, err
			}
			teamsToCreate = append(teamsToCreate, t)
		}
	}
	userTeams := utils.ConvertSlice(
		existingTeams.Items,
		func(t meta.WithMeta[team.Team]) (int64, bool) { return t.Obj.ID, true },
	)
	if len(teamsToCreate) == 0 {
		return userTeams, nil
	}
	if err := repo.BulkCreate(ctx, teamsToCreate); err != nil {
		return nil, err
	}
	userTeams = append(
		userTeams,
		utils.ConvertSlice(teamsToCreate, func(t team.Team) (int64, bool) { return t.ID, t.ID != 0 })...)
	return userTeams, nil
}

func syncTeamMembership(ctx context.Context, userID int64, teamIDs []int64, repo repository.TeamRepository) error {
	userTeamMap, err := repo.GetTeamLinksByUserIDs(ctx, []int64{userID})
	if err != nil {
		return err
	}
	currentTeams := userTeamMap[userID]
	currentTeamIDs := mapset.NewSet(
		utils.ConvertSlice(currentTeams, func(a meta.Link) (int64, bool) { return a.ID, true })...)
	desiredTeamIDs := mapset.NewSet(teamIDs...)
	toRemove := currentTeamIDs.Difference(desiredTeamIDs)
	toAdd := desiredTeamIDs.Difference(currentTeamIDs)
	if err := repo.AddMembers(ctx, toTeamMembership(userID, toAdd.ToSlice())); err != nil {
		return err
	}
	if err := repo.RemoveMembers(ctx, toTeamMembership(userID, toRemove.ToSlice())); err != nil {
		return err
	}
	return nil
}

func toTeamMembership(userID int64, teamIDs []int64) []repository.TeamMembership {
	return utils.ConvertSlice(teamIDs, func(a int64) (repository.TeamMembership, bool) {
		return repository.TeamMembership{
			TeamID: a,
			UserID: userID,
		}, true
	})
}
