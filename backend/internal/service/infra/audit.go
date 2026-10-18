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
	arguments, err := json.Marshal(parameters)
	if err != nil {
		return err
	}
	// Execution entries use the scope as context so they appear in the scope audit history.
	scopeLink := meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: scope.ID, Name: scope.Name}
	return uow.AuditRepo().Create(ctx, audit.Entry{
		Actor:   caller.AsLink(),
		Object:  scopeLink,
		Context: scopeLink,
		Action:  audit.ActionExecute,
		Job: &audit.Job{
			ID:        jb.ID,
			Workflow:  string(jb.Workflow),
			Arguments: arguments,
		},
		OwnerTeams: ownerTeams,
	})
}
