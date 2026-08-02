package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

type JobService struct {
	withUoW    withJobUoW
	withUoWTX  withJobUoW
	authorizer superuserAuthorizer
}

func NewJobService(
	withReadUoW, withWriteUoW withJobUoW,
	authorizer superuserAuthorizer,
) *JobService {
	return &JobService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *JobService) GetByID(ctx context.Context, id int64) (res Job, e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		mapped, err := MapJob(item)
		if err != nil {
			return err
		}
		res = mapped
		return nil
	})
	return res, e
}

func (s *JobService) GetAllPage(
	ctx context.Context,
	opts ...repository.QueryOption,
) (res service.ListContainer[Job], e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		count, err := uow.JobRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.JobRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped, err := mapJobs(list.Items)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *JobService) Delete(ctx context.Context, caller user.User, id int64) error {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if !item.Terminated() {
			return meta.NewDeletionBlockedError("job cannot be deleted until it is terminated")
		}
		return uow.JobRepo().Delete(ctx, id)
	})
}

func (s *JobService) Cancel(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if caller.ID != item.StartedBy.ID && !caller.IsSuperuser {
			return meta.NewAuthorizationError("only the job author or a superuser can cancel this job")
		}
		if item.Status != domainjob.JobStatusPending && item.Status != domainjob.JobStatusRunning {
			return meta.NewConflictError("job is not pending or running")
		}
		target, err := jobLockTargetFor(item)
		if err != nil {
			return err
		}
		if err := uow.JobCanceller().CancelJob(ctx, item.ID); err != nil {
			return err
		}
		cancelled, err := uow.JobRepo().Cancel(ctx, item.ID)
		if err != nil {
			return err
		}
		if !cancelled {
			item, err = uow.JobRepo().GetByID(ctx, item.ID)
			if err != nil {
				return err
			}
			if item.Status != domainjob.JobStatusCancelled {
				return meta.NewConflictError("job is no longer pending or running")
			}
		}
		if err := target.release(ctx, uow, item.ID); err != nil {
			return err
		}
		return nil
	})
}

type jobLockTarget struct {
	workflow domainjob.Workflow
	entityID int64
}

func jobLockTargetFor(item domainjob.Job) (jobLockTarget, error) {
	var args struct {
		DataSourceID   int64 `json:"data_source_id"`
		ProviderTypeID int64 `json:"provider_type_id"`
		TenantID       int64 `json:"tenant_id"`
	}
	if err := item.UnmarshalArgs(&args); err != nil {
		return jobLockTarget{}, fmt.Errorf("unmarshal job arguments: %w", err)
	}
	switch item.Workflow {
	case domainjob.WorkflowDSSync:
		return jobLockTarget{workflow: item.Workflow, entityID: args.DataSourceID}, nil
	case domainjob.WorkflowProviderTypeSchemaSync:
		return jobLockTarget{workflow: item.Workflow, entityID: args.ProviderTypeID}, nil
	case domainjob.WorkflowCalcDiff, domainjob.WorkflowApply:
		return jobLockTarget{workflow: item.Workflow, entityID: args.TenantID}, nil
	default:
		return jobLockTarget{}, nil
	}
}

func (t jobLockTarget) release(ctx context.Context, uow JobUoW, jobID int64) error {
	if t.entityID == 0 {
		return nil
	}
	switch t.workflow {
	case domainjob.WorkflowDSSync:
		return joblock.Release(ctx, joblock.DataSourceLocker(uow.DataSourceRepo()), t.entityID, jobID)
	case domainjob.WorkflowProviderTypeSchemaSync:
		return joblock.Release(ctx, joblock.ProviderTypeLocker(uow.ProviderTypeRepo()), t.entityID, jobID)
	case domainjob.WorkflowCalcDiff, domainjob.WorkflowApply:
		return joblock.Release(ctx, joblock.InfraTenantLocker(uow.InfraTenantRepo()), t.entityID, jobID)
	default:
		return nil
	}
}

func (s *JobService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	if err := s.authorizer.RequireSuperuser(ctx, caller); err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		impact, err := uow.JobRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		if !item.Terminated() {
			impact.PreventingDeletion.Entities = append(impact.PreventingDeletion.Entities, meta.DeletePreviewEntity{
				Entity: meta.EntityTypeJob,
				Items:  []meta.Link{item.AsLink()},
			})
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeJob,
				ID:     item.ID,
				Name:   string(item.Workflow),
			},
			impact,
		)
		return nil
	})
	return res, e
}

func mapJobs(items []domainjob.Job) ([]Job, error) {
	res := make([]Job, len(items))
	for i := range items {
		mapped, err := MapJob(items[i])
		if err != nil {
			return nil, err
		}
		res[i] = mapped
	}
	return res, nil
}

// MapJob converts a domain job to a Job DTO.
// Exported for use by the data package (DataSourceService.ScheduleSync).
func MapJob(item domainjob.Job) (Job, error) {
	args := map[string]any{}
	if len(item.Arguments) > 0 {
		if err := json.Unmarshal(item.Arguments, &args); err != nil {
			return Job{}, errors.New("failed to unmarshal job arguments")
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	logs := make([]LogMessage, len(item.Logs))
	for i, log := range item.Logs {
		logs[i] = LogMessage{
			Timestamp: log.Timestamp,
			Message:   log.Message,
			Level:     string(log.Level),
			Extra:     log.Extra,
		}
	}
	return Job{
		ID:         item.ID,
		Workflow:   string(item.Workflow),
		Status:     string(item.Status),
		Arguments:  args,
		Logs:       logs,
		StartedBy:  item.StartedBy,
		StartedAt:  item.StartedAt,
		FinishedAt: item.FinishedAt,
	}, nil
}
