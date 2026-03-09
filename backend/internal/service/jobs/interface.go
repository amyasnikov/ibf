package jobs

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type JobUoW interface {
	service.BaseUoW
	JobRepo() repository.JobRepository
}

type WithJobUoW func(context.Context, func(JobUoW) error) error

type SuperuserAuthorizer interface {
	RequireSuperuser(ctx context.Context, caller user.User) error
}
