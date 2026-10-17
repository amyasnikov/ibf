package repository

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type AuditRepository interface {
	Create(ctx context.Context, entry audit.Entry) error
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[audit.BriefEntry], error)
	GetByID(ctx context.Context, id int64) (audit.Entry, error)
}

func WithAuditScope(scopeID int64) QueryOption {
	return func(qs *QuerySpec) {
		WithEqFilter("context_id", scopeID)(qs)
		WithEqFilter("context_type", meta.EntityTypeInfraScope)(qs)
	}
}
