package repository

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/audit"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type AuditRepository interface {
	Create(ctx context.Context, entry audit.Entry) error
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[audit.Entry], error)
	GetByID(ctx context.Context, id int64) (audit.Entry, error)
}

func WithAuditDetails() QueryOption {
	return func(qs *QuerySpec) {
		qs.AuditDetails = true
	}
}

func WithAuditScope(scopeID int64) QueryOption {
	return WithEqFilter("context_scope", scopeID)
}

func WithAuditTeam(teamID int64) QueryOption {
	return WithEqFilter("context_team", teamID)
}

func WithAuditActor(actorID int64) QueryOption {
	return WithEqFilter("actor_id", actorID)
}

// AuditObject identifies an audited object by its entity type and ID.
type AuditObject struct {
	EntityType meta.EntityType
	ID         int64
}

// WithAuditObjects matches entries whose object is any of the given objects.
func WithAuditObjects(objects []AuditObject) QueryOption {
	return func(qs *QuerySpec) {
		qs.ComplexFilters.AuditObjects = objects
	}
}
