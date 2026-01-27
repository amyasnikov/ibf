package crudservice

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type BaseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type DataSourceUoW interface {
	BaseUoW
	DataSourceRepo() repository.DataSourceRepository
}

type WithDataSourceUoW func(context.Context, func(DataSourceUoW) error) error

type DataFileUoW interface {
	BaseUoW
	DataFileRepo() repository.DataFileRepository
	DataSourceRepo() repository.DataSourceRepository
}

type WithDataFileUoW func(context.Context, func(DataFileUoW) error) error

type JobArgs interface {
	Kind() string
	SetJobID(id int64)
}

type JobRunner interface {
	RunJob(ctx context.Context, args JobArgs) (job.Job, error)
}

type JobUoW interface {
	BaseUoW
	JobRepo() repository.JobRepository
}

type WithJobUoW func(context.Context, func(JobUoW) error) error
