package audit

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

type UoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
	BlockRepo() repository.BlockRepository
	InfraScopeRepo() repository.InfraScopeRepository
	PermissionRepo() repository.PermissionRepository
}

type withUoW func(context.Context, func(UoW) error) error
