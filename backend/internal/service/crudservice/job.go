package crudservice

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobService struct {
	uow JobUoW
}

func (s *JobService) GetByID(ctx context.Context, id int64) (Job, error) {
	item, err := s.uow.JobRepo().GetByID(ctx, id)
	if err != nil {
		return Job{}, err
	}
	return mapJob(item)
}

func (s *JobService) GetAllPage(ctx context.Context, page int, pageSize int) (ListContainer[Job], error) {
	items, err := s.uow.JobRepo().GetAllPage(ctx, page, pageSize)
	if err != nil {
		return ListContainer[Job]{}, err
	}
	mapped, err := mapJobs(items)
	if err != nil {
		return ListContainer[Job]{}, err
	}
	return ListContainer[Job]{
		Total: len(items),
		Page: page,
		PageSize: pageSize,
		Items: mapped,
	}, nil
}

func (s *JobService) Delete(ctx context.Context, id int64) error {
	return s.uow.JobRepo().Delete(ctx, id)
}

func mapJobs(items []job.Job) ([]Job, error) {
	res := make([]Job, len(items))
	for i, item := range items {
		mapped, err := mapJob(item)
		if err != nil {
			return nil, err
		}
		res[i] = mapped
	}
	return res, nil
}

func mapJob(item job.Job) (Job, error) {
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
			Message: log.Message,
			Level: string(log.Level),
			Extra: log.Extra,
		}
	}
	return Job{
		ID: item.ID,
		Workflow: string(item.Workflow),
		Status: string(item.Status),
		Arguments: args,
		Logs: logs,
		StartedAt: item.StartedAt,
		CompletedAt: item.CompletedAt,
	}, nil
}