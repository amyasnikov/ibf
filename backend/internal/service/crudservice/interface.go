package crudservice

import (
	"context"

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

type JobUoW interface {
	BaseUoW
	JobRepo() repository.JobRepository
}

type WithJobUoW func(context.Context, func(JobUoW) error) error

type AuthUoW interface {
	BaseUoW
	UserRepo() repository.UserRepository
	SessionRepo() repository.SessionRepository
}

type WithAuthUoW func(context.Context, func(AuthUoW) error) error

type UserUoW interface {
	BaseUoW
	UserRepo() repository.UserRepository
}

type WithUserUoW func(context.Context, func(UserUoW) error) error
