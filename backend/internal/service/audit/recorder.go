package audit

import (
	"context"
	"encoding/json"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
)

// Placement tells which audit history shows an entry and which teams may read it.
type Placement struct {
	Context    meta.EntityLink
	OwnerTeams []int64
}

// InfraPlacement shows entries in the infra audit history to the infra owner team.
func InfraPlacement(infra domaininfra.Infra) Placement {
	return Placement{Context: domainaudit.LinkOf(infra), OwnerTeams: []int64{infra.Team.ID}}
}

// DataSourcePlacement shows entries in the data source audit history to the data source owner team.
func DataSourcePlacement(ds domainaudit.Subject, team meta.Link) Placement {
	return Placement{Context: domainaudit.LinkOf(ds), OwnerTeams: []int64{team.ID}}
}

// Recorder writes audit entries made by one actor at one placement.
type Recorder struct {
	repo  repository.AuditRepository
	actor meta.Link
	at    Placement
}

func NewRecorder(repo repository.AuditRepository, actor user.User, at Placement) Recorder {
	return Recorder{repo: repo, actor: actor.AsLink(), at: at}
}

// NewInfraRecorder records in the infra audit history.
func NewInfraRecorder(ctx context.Context, uow infraAuditUoW, actor user.User, infraID int64) (Recorder, error) {
	infra, err := uow.InfraRepo().GetByID(ctx, infraID)
	if err != nil {
		return Recorder{}, err
	}
	return NewRecorder(uow.AuditRepo(), actor, InfraPlacement(infra.Obj)), nil
}

// NewScopeRecorder records in the scope audit history, readable by the scope owner and consumer teams.
func NewScopeRecorder(
	ctx context.Context, uow scopeAuditUoW, actor user.User, scope meta.EntityLink,
) (Recorder, error) {
	teams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), scope.ID)
	if err != nil {
		return Recorder{}, err
	}
	return NewRecorder(uow.AuditRepo(), actor, Placement{Context: scope, OwnerTeams: teams}), nil
}

func (r Recorder) Created(ctx context.Context, after domainaudit.Subject) error {
	diff, err := domainaudit.NewDiff(nil, after)
	if err != nil {
		return err
	}
	return r.recordDiff(ctx, domainaudit.ActionCreate, after, diff)
}

func (r Recorder) Updated(ctx context.Context, before, after domainaudit.Subject) error {
	diff, err := domainaudit.NewDiff(before, after)
	if err != nil {
		return err
	}
	return r.recordDiff(ctx, domainaudit.ActionUpdate, after, diff)
}

// Deleted also records the dependents removed in cascade according to the delete preview.
func (r Recorder) Deleted(ctx context.Context, before domainaudit.Subject, preview meta.DeletePreview) error {
	diff, err := domainaudit.NewDiff(before, nil)
	if err != nil {
		return err
	}
	diff.Changes = append(diff.Changes, domainaudit.ChangesFromDeletePreview(preview)...)
	return r.recordDiff(ctx, domainaudit.ActionDelete, before, diff)
}

// Executed records a scheduled job together with the arguments the actor gave it.
func (r Recorder) Executed(ctx context.Context, object domainaudit.Subject, jb domainjob.Job, arguments any) error {
	data, err := json.Marshal(arguments)
	if err != nil {
		return err
	}
	return r.record(ctx, domainaudit.Entry{BriefEntry: domainaudit.BriefEntry{
		Object: domainaudit.LinkOf(object),
		Action: domainaudit.ActionExecute,
		Job:    &domainaudit.Job{ID: jb.ID, Workflow: string(jb.Workflow), Arguments: data},
	}})
}

func (r Recorder) recordDiff(
	ctx context.Context, action domainaudit.AuditAction, object domainaudit.Subject, diff domainaudit.Diff,
) error {
	return r.record(ctx, domainaudit.Entry{
		BriefEntry: domainaudit.BriefEntry{Object: domainaudit.LinkOf(object), Action: action},
		Diff:       &diff,
	})
}

func (r Recorder) record(ctx context.Context, entry domainaudit.Entry) error {
	entry.Actor = r.actor
	entry.Context = r.at.Context
	entry.OwnerTeams = r.at.OwnerTeams
	return r.repo.Create(ctx, entry)
}
