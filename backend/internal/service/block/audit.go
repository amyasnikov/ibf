package block

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/audit"
)

func blockAuditSnapshot(b domainblock.Block) (json.RawMessage, error) {
	return json.Marshal(struct {
		Name     string                  `json:"name"`
		Scope    meta.Link               `json:"scope"`
		Template meta.Link               `json:"block_template"`
		Status   domainblock.BlockStatus `json:"status"`
		Values   map[string]any          `json:"values"`
	}{b.Name, b.Scope.AsLink(), b.Template.AsLink(), b.Status, b.GetSafeValues()})
}

func blockSecretChanges(before, after domainblock.Block) []string {
	names := map[string]bool{}
	for _, fields := range [][]domainblock.Field{before.Template.FormFields, after.Template.FormFields} {
		for _, field := range fields {
			if field, ok := field.(domainblock.StringField); ok && field.Secret {
				names[field.Name] = true
			}
		}
	}
	changes := []string{}
	for name := range names {
		if !reflect.DeepEqual(before.Values[name], after.Values[name]) {
			path := strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
			changes = append(changes, "/values/"+path)
		}
	}
	slices.Sort(changes)
	return changes
}

func recordBlockAudit(
	ctx context.Context, uow BlockUoW, caller user.User, b domainblock.Block,
	action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	teamIDs, err := audit.ScopeReaderTeamIDs(ctx, uow.PermissionRepo(), b.Scope.ID)
	if err != nil {
		return err
	}
	for i, path := range diff.SecretChanges {
		diff.SecretChanges[i] = fmt.Sprintf("/block/%d%s", b.ID, path)
	}
	return uow.AuditRepo().Create(ctx, domainaudit.Entry{
		BriefEntry: domainaudit.BriefEntry{
			Actor:   caller.AsLink(),
			Object:  meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: b.ID, Name: b.Name},
			Context: meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: b.Scope.ID, Name: b.Scope.Name},
			Action:  action,
		},
		Diff: diff, ScopeID: b.Scope.ID, TeamIDs: teamIDs,
	})
}
