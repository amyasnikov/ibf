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

func recordInfraAudit(
	ctx context.Context, uow InfraUoW, caller user.User, infra domaininfra.Infra,
	action audit.AuditAction, diff audit.Diff, ownerTeams ...int64,
) error {
	return uow.AuditRepo().Create(ctx, audit.Entry{
		Actor:      caller.AsLink(),
		Object:     infra.AsEntityLink(),
		Context:    infra.AsEntityLink(),
		Action:     action,
		Diff:       &diff,
		OwnerTeams: ownerTeams,
	})
}

func recordScopeAudit(
	ctx context.Context, uow InfraScopeUoW, caller user.User, scope domaininfra.InfraScope,
	action audit.AuditAction, diff audit.Diff,
) error {
	ownerTeamID, err := uow.PermissionRepo().GetOwnerTeamID(ctx, meta.EntityTypeInfraScope, scope.ID)
	if err != nil {
		return err
	}
	// Scope changes use the owning infra as context so they appear in the infra audit history.
	return uow.AuditRepo().Create(ctx, audit.Entry{
		Actor:  caller.AsLink(),
		Object: meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: scope.ID, Name: scope.Name},
		Context: meta.EntityLink{
			EntityType: meta.EntityTypeInfra,
			ID:         scope.Infra.ID,
			Name:       scope.Infra.Name,
		},
		Action:     action,
		Diff:       &diff,
		OwnerTeams: []int64{ownerTeamID},
	})
}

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
