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

type withJobUoWFunc func(context.Context, func(JobUoW) error) error

type superuserAuthorizer interface {
	RequireSuperuser(ctx context.Context, caller user.User) error
}
