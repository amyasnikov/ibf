package jobs

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type JobUoW interface {
	service.BaseUoW
	JobRepo() repository.JobRepository
}

type WithJobUoW func(context.Context, func(JobUoW) error) error
