package jobs

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type JobUoW interface {
	service.BaseUoW
	JobRepo() repository.JobRepository
	PermissionRepo() repository.PermissionRepository
	DataSourceRepo() repository.DataSourceRepository
	ProviderTypeRepo() repository.ProviderTypeRepository
	InfraTenantRepo() repository.InfraTenantRepository
	JobCanceller() jobrunner.JobCanceller
}

type withJobUoW func(context.Context, func(JobUoW) error) error

type jobAuthorizer interface {
	RequireAnyTeam(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		teamIDs ...int64,
	) error
}
