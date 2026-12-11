package jobs

import (
	"context"
	"encoding/json"
	"errors"

	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
)

type JobService struct {
	withUoW    withJobUoW
	withUoWTX  withJobUoW
	authorizer jobAuthorizer
}

func NewJobService(
	withReadUoW, withWriteUoW withJobUoW,
	authorizer jobAuthorizer,
) *JobService {
	return &JobService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *JobService) GetByID(ctx context.Context, caller user.User, id int64) (res Job, e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, item.OwnerTeams...); err != nil {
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

func (s *JobService) List(
	ctx context.Context,
	qset repository.QueryOptionSet,
) (res service.ListContainer[JobBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow JobUoW) error {
		count, err := uow.JobRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.JobRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		mapped, err := mapJobBriefs(list.Items)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapped)
		return nil
	})
	return res, e
}

func (s *JobService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, item.OwnerTeams...); err != nil {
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
		if err := s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, item.OwnerTeams...); err != nil {
			return err
		}
		if item.Status != domainjob.JobStatusPending && item.Status != domainjob.JobStatusRunning {
			return meta.NewConflictError("job is not pending or running")
		}
		releaseTarget, err := entityReleaser(item)
		if err != nil {
			return err
		}
		awaitWorker, err := uow.JobCanceller().CancelJob(ctx, item.ID)
		if err != nil {
			return err
		}
		if awaitWorker {
			return nil
		}
		if err := releaseTarget(ctx, uow); err != nil {
			return err
		}
		return nil
	})
}

func (s *JobService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyTeam(ctx, uow.PermissionRepo(), caller, item.OwnerTeams...); err != nil {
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

func mapJobBriefs(items []domainjob.Job) ([]JobBrief, error) {
	res := make([]JobBrief, len(items))
	for i := range items {
		mapped, err := MapJobBrief(items[i])
		if err != nil {
			return nil, err
		}
		res[i] = mapped
	}
	return res, nil
}

// MapJobBrief converts a domain job to its list DTO.
func MapJobBrief(item domainjob.Job) (JobBrief, error) {
	args, err := unmarshalJobObject(item.Arguments, "arguments")
	if err != nil {
		return JobBrief{}, err
	}
	return JobBrief{
		ID:         item.ID,
		Workflow:   string(item.Workflow),
		Status:     string(item.Status),
		Arguments:  args,
		StartedBy:  item.StartedBy,
		StartedAt:  item.StartedAt,
		FinishedAt: item.FinishedAt,
	}, nil
}

// MapJob converts a domain job to a Job DTO.
// Exported for use by the data package (DataSourceService.ScheduleSync).
func MapJob(item domainjob.Job) (Job, error) {
	listItem, err := MapJobBrief(item)
	if err != nil {
		return Job{}, err
	}
	output, err := unmarshalJobObject(item.Output, "output")
	if err != nil {
		return Job{}, err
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
		JobBrief: listItem,
		Output:   output,
		Logs:     logs,
	}, nil
}

func unmarshalJobObject(raw []byte, field string) (map[string]any, error) {
	value := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, errors.New("failed to unmarshal job " + field)
		}
	}
	if value == nil {
		value = map[string]any{}
	}
	return value, nil
}
