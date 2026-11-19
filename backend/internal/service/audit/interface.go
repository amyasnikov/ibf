package audit

import (
	"context"

	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
)

type UoW interface {
	service.BaseUoW
	AuditRepo() repository.AuditRepository
	PermissionRepo() repository.PermissionRepository
}

type infraAuditUoW interface {
	AuditRepo() repository.AuditRepository
	InfraRepo() repository.InfraRepository
}

type scopeAuditUoW interface {
	AuditRepo() repository.AuditRepository
	PermissionRepo() repository.PermissionRepository
}

type withUoW func(context.Context, func(UoW) error) error
