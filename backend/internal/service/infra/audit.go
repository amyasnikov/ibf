package infra

import (
	"context"
	"encoding/json"

	"github.com/amyasnikov/infrabuf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

func recordScopeExecution(
	ctx context.Context, uow InfraScopeUoW, caller user.User, scope domaininfra.InfraScope,
	jb job.Job, ownerTeams []int64, parameters any,
) error {
	params, err := json.Marshal(parameters)
	if err != nil {
		return err
	}
	return uow.AuditRepo().Create(ctx, audit.Entry{
		BriefEntry: audit.BriefEntry{
			Actor:   caller.AsLink(),
			Object:  meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: scope.ID, Name: scope.Name},
			Context: meta.EntityLink{EntityType: meta.EntityTypeInfra, ID: scope.Infra.ID, Name: scope.Infra.Name},
			Action:  audit.ActionExecute, Workflow: string(jb.Workflow), Job: jb.AsLink(),
		},
		Diff:    audit.Diff{Changes: []audit.Change{}, Parameters: params, SecretChanges: []string{}},
		ScopeID: scope.ID, ReadAccess: audit.ReadAccess{TeamIDs: ownerTeams},
	})
}
