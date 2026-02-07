package crudservice

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/amyasnikov/iacinator/internal/domain/job"
)

type JobService struct {
	withUoW   WithJobUoW
	withUoWTX WithJobUoW
}

func NewJobService(withReadUoW, withWriteUoW WithJobUoW) *JobService {
	return &JobService{
		withUoW:   withReadUoW,
		withUoWTX: withWriteUoW,
	}
}

func (s *JobService) GetByID(ctx context.Context, id int64) (res Job, e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		item, err := uow.JobRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		mapped, err := mapJob(item)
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
	page int,
	pageSize int,
) (res ListContainer[Job], e error) {
	e = s.withUoW(ctx, func(uow JobUoW) error {
		count, err := uow.JobRepo().Count(ctx)
		if err != nil {
			return err
		}
		items, err := uow.JobRepo().GetAllPage(ctx, page, pageSize)
		if err != nil {
			return err
		}
		mapped, err := mapJobs(items)
		if err != nil {
			return err
		}
		res = ListContainer[Job]{
			Total:    count,
			Page:     page,
			PageSize: pageSize,
			Items:    mapped,
		}
		return nil
	})
	return res, e
}

func (s *JobService) Delete(ctx context.Context, id int64) error {
	return s.withUoWTX(ctx, func(uow JobUoW) error {
		return uow.JobRepo().Delete(ctx, id)
	})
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
		StartedAt:  item.StartedAt,
		FinishedAt: item.FinishedAt,
	}, nil
}
