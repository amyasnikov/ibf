package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

// providerSecretChanges takes the secret values of an absent provider as an empty map.
func providerSecretChanges(providerID int64, before, after map[string]any) []string {
	pointers := map[string]bool{}
	for _, values := range []map[string]any{before, after} {
		for pointer := range values {
			pointers[pointer] = true
		}
	}
	changes := []string{}
	for pointer := range pointers {
		oldValue, oldExists := before[pointer]
		newValue, newExists := after[pointer]
		if oldExists != newExists || !reflect.DeepEqual(oldValue, newValue) {
			changes = append(changes, fmt.Sprintf("/provider/%d/values%s", providerID, pointer))
		}
	}
	slices.Sort(changes)
	return changes
}

func providerAuditDiff(before, after *domainprovider.Provider) (domainaudit.Diff, error) {
	var id int64
	var beforeSnapshot, afterSnapshot interface{ Snapshot() (any, error) }
	beforeSecrets, afterSecrets := map[string]any{}, map[string]any{}
	var err error
	if before != nil {
		id, beforeSnapshot = before.ID, before
		if beforeSecrets, err = before.GetSecretValues(); err != nil {
			return domainaudit.Diff{}, err
		}
	}
	if after != nil {
		id, afterSnapshot = after.ID, after
		if afterSecrets, err = after.GetSecretValues(); err != nil {
			return domainaudit.Diff{}, err
		}
	}
	changes, err := domainaudit.BuildChanges(meta.EntityTypeProvider, id, beforeSnapshot, afterSnapshot)
	if err != nil {
		return domainaudit.Diff{}, err
	}
	return domainaudit.Diff{
		Changes:       changes,
		SecretChanges: providerSecretChanges(id, beforeSecrets, afterSecrets),
	}, nil
}

// recordInfraChildAudit uses the owning infra as context so the entry appears in the infra audit history.
// An execute entry carries a job and no diff.
func recordInfraChildAudit(
	ctx context.Context, infraRepo repository.InfraRepository, auditRepo repository.AuditRepository,
	caller user.User, infraID int64, object meta.EntityLink, action domainaudit.AuditAction,
	diff *domainaudit.Diff, jb *domainaudit.Job,
) error {
	infra, err := infraRepo.GetByID(ctx, infraID)
	if err != nil {
		return err
	}
	return auditRepo.Create(ctx, domainaudit.Entry{
		BriefEntry: domainaudit.BriefEntry{
			Actor:   caller.AsLink(),
			Object:  object,
			Context: infra.Obj.AsEntityLink(),
			Action:  action,
			Job:     jb,
		},
		Diff:       diff,
		OwnerTeams: []int64{infra.Obj.Team.ID},
	})
}

func recordProviderAudit(
	ctx context.Context, uow ProviderUoW, caller user.User, infraID int64, p domainprovider.Provider,
	action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	object := meta.EntityLink{EntityType: meta.EntityTypeProvider, ID: p.ID, Name: p.Name}
	return recordInfraChildAudit(ctx, uow.InfraRepo(), uow.AuditRepo(), caller, infraID, object, action, &diff, nil)
}

func recordProviderTypeAudit(
	ctx context.Context, uow ProviderTypeUoW, caller user.User, infraID int64, pt domainprovider.ProviderType,
	action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	object := meta.EntityLink{EntityType: meta.EntityTypeProviderType, ID: pt.ID, Name: pt.Name}
	return recordInfraChildAudit(ctx, uow.InfraRepo(), uow.AuditRepo(), caller, infraID, object, action, &diff, nil)
}

func recordProviderTypeSchemaSync(
	ctx context.Context, uow ProviderTypeUoW, caller user.User, infraID int64, pt domainprovider.ProviderType,
	jb domainjob.Job,
) error {
	arguments, err := json.Marshal(ProviderTypeSchemaSyncArgs{ProviderTypeID: pt.ID})
	if err != nil {
		return err
	}
	object := meta.EntityLink{EntityType: meta.EntityTypeProviderType, ID: pt.ID, Name: pt.Name}
	job := &domainaudit.Job{ID: jb.ID, Workflow: string(jb.Workflow), Arguments: arguments}
	return recordInfraChildAudit(
		ctx, uow.InfraRepo(), uow.AuditRepo(), caller, infraID, object, domainaudit.ActionExecute, nil, job,
	)
}
