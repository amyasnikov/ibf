package data

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/datasource"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type snapshoter interface {
	Snapshot() (any, error)
}

// dataSourceAuditDiff takes a nil data source as absent.
func dataSourceAuditDiff(before, after *datasource.GenericDataSource) (domainaudit.Diff, error) {
	var id int64
	var beforeSnapshot, afterSnapshot snapshoter
	beforeSecrets, afterSecrets := map[string]any{}, map[string]any{}
	if before != nil {
		id, beforeSnapshot, beforeSecrets = before.ID, before, before.SecretTypeValues()
	}
	if after != nil {
		id, afterSnapshot, afterSecrets = after.ID, after, after.SecretTypeValues()
	}
	changes, err := domainaudit.BuildChanges(meta.EntityTypeDataSource, id, beforeSnapshot, afterSnapshot)
	if err != nil {
		return domainaudit.Diff{}, err
	}
	secretKeys := maps.Clone(beforeSecrets)
	maps.Copy(secretKeys, afterSecrets)
	secretChanges := []string{}
	for _, key := range slices.Sorted(maps.Keys(secretKeys)) {
		if !reflect.DeepEqual(beforeSecrets[key], afterSecrets[key]) {
			secretChanges = append(secretChanges, fmt.Sprintf("/data_source/%d/type_values/%s", id, key))
		}
	}
	return domainaudit.Diff{Changes: changes, SecretChanges: secretChanges}, nil
}

// dataFileAuditDiff takes a nil data file as absent and reports changed contents without their values.
func dataFileAuditDiff(before, after *datasource.DataFile) (domainaudit.Diff, error) {
	var id int64
	var beforeSnapshot, afterSnapshot snapshoter
	var beforeChecksum, afterChecksum string
	if before != nil {
		id, beforeSnapshot, beforeChecksum = before.ID, before, before.Checksum
	}
	if after != nil {
		id, afterSnapshot, afterChecksum = after.ID, after, after.Checksum
	}
	changes, err := domainaudit.BuildChanges(meta.EntityTypeDataFile, id, beforeSnapshot, afterSnapshot)
	if err != nil {
		return domainaudit.Diff{}, err
	}
	secretChanges := []string{}
	if before == nil || after == nil || beforeChecksum != afterChecksum {
		secretChanges = append(secretChanges, fmt.Sprintf("/data_file/%d/data", id))
	}
	return domainaudit.Diff{Changes: changes, SecretChanges: secretChanges}, nil
}

// recordTeamAudit uses the owning team as context so the entry appears in the team audit history.
func recordTeamAudit(
	ctx context.Context, auditRepo repository.AuditRepository, caller user.User, team meta.Link,
	object meta.EntityLink, action domainaudit.AuditAction, diff *domainaudit.Diff, jb *domainaudit.Job,
) error {
	return auditRepo.Create(ctx, domainaudit.Entry{
		BriefEntry: domainaudit.BriefEntry{
			Actor:   caller.AsLink(),
			Object:  object,
			Context: meta.EntityLink{EntityType: meta.EntityTypeTeam, ID: team.ID, Name: team.Name},
			Action:  action,
			Job:     jb,
		},
		Diff:       diff,
		OwnerTeams: []int64{team.ID},
	})
}

func recordDataSourceAudit(
	ctx context.Context, auditRepo repository.AuditRepository, caller user.User, team meta.Link,
	ds datasource.GenericDataSource, action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	object := meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: ds.ID, Name: ds.Name}
	return recordTeamAudit(ctx, auditRepo, caller, team, object, action, &diff, nil)
}

func recordDataFileAudit(
	ctx context.Context, auditRepo repository.AuditRepository, caller user.User, team meta.Link,
	df datasource.DataFile, action domainaudit.AuditAction, diff domainaudit.Diff,
) error {
	object := meta.EntityLink{EntityType: meta.EntityTypeDataFile, ID: df.ID, Name: df.Path}
	return recordTeamAudit(ctx, auditRepo, caller, team, object, action, &diff, nil)
}

func recordDataSourceSync(
	ctx context.Context, auditRepo repository.AuditRepository, caller user.User, team meta.Link,
	ds datasource.GenericDataSource, jb domainjob.Job,
) error {
	arguments, err := json.Marshal(SyncArgs{DataSourceID: ds.ID})
	if err != nil {
		return err
	}
	object := meta.EntityLink{EntityType: meta.EntityTypeDataSource, ID: ds.ID, Name: ds.Name}
	job := &domainaudit.Job{ID: jb.ID, Workflow: string(jb.Workflow), Arguments: arguments}
	return recordTeamAudit(ctx, auditRepo, caller, team, object, domainaudit.ActionExecute, nil, job)
}
