package repository

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/audit"
)

type AuditRepository interface {
	Create(ctx context.Context, entry audit.Entry) error
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[audit.BriefEntry], error)
	GetByID(ctx context.Context, id int64) (audit.Entry, error)
}

func WithAuditScope(scopeID int64) QueryOption {
	return WithEqFilter("context_scope", scopeID)
}

func WithAuditTeam(teamID int64) QueryOption {
	return WithEqFilter("context_team", teamID)
}
