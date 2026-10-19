package block

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

func blockSecretChanges(before, after domainblock.Block) []string {
	secretNames := map[string]bool{}
	for _, fields := range [][]domainblock.Field{before.Template.FormFields, after.Template.FormFields} {
		for _, field := range fields {
			if domainblock.IsSecretField(field) {
				secretNames[field.GetName()] = true
			}
		}
	}
	changes := []string{}
	for name := range secretNames {
		if !reflect.DeepEqual(before.Values[name], after.Values[name]) {
			changes = append(changes, "/values/"+name)
		}
	}
	slices.Sort(changes)
	return changes
}

func recordBlockAudit(
	ctx context.Context, uow BlockUoW, caller user.User, b domainblock.Block,
	action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	ownerTeams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), b.Scope.ID)
	if err != nil {
		return err
	}
	for i, path := range diff.SecretChanges {
		diff.SecretChanges[i] = fmt.Sprintf("/block/%d%s", b.ID, path)
	}
	return uow.AuditRepo().Create(ctx, domainaudit.Entry{
		Actor:      caller.AsLink(),
		Object:     meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: b.ID, Name: b.Name},
		Context:    meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: b.Scope.ID, Name: b.Scope.Name},
		Action:     action,
		Diff:       &diff,
		OwnerTeams: ownerTeams,
	})
}

func recordTemplateAudit(
	ctx context.Context, uow BlockTemplateUoW, caller user.User, infraID int64, t domainblock.BlockTemplate,
	action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	infra, err := uow.InfraRepo().GetByID(ctx, infraID)
	if err != nil {
		return err
	}
	// Template changes use the owning infra as context so they appear in the infra audit history.
	return uow.AuditRepo().Create(ctx, domainaudit.Entry{
		Actor:      caller.AsLink(),
		Object:     meta.EntityLink{EntityType: meta.EntityTypeBlockTemplate, ID: t.ID, Name: t.Name},
		Context:    infra.Obj.AsEntityLink(),
		Action:     action,
		Diff:       &diff,
		OwnerTeams: []int64{infra.Obj.Team.ID},
	})
}
