package repository

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
)

type TeamMembership struct {
	UserID int64
	TeamID int64
}

type UserRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[user.User]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[user.User], error)
	GetByUsername(ctx context.Context, username string) (meta.WithMeta[user.User], error)
	Create(ctx context.Context, u user.User) (meta.WithMeta[user.User], error)
	Update(ctx context.Context, u user.User, fields ...UserField) error
	Delete(ctx context.Context, id int64) error
}

type SessionRepository interface {
	GetByID(ctx context.Context, id string) (user.Session, error)
	Create(ctx context.Context, session user.Session) error
	Delete(ctx context.Context, id string) error
	DeleteByUserID(ctx context.Context, userID int64) error
	DeleteExpired(ctx context.Context) (int64, error)
}

type ApiTokenRepository interface {
	Create(ctx context.Context, token user.ApiToken) error
	GetByID(ctx context.Context, id int64) (user.ApiToken, error)
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[user.ApiToken], error)
	Delete(ctx context.Context, id int64) error
}

type TeamRepository interface {
	Count(ctx context.Context, opts ...QueryOption) (int, error)
	GetList(ctx context.Context, opts ...QueryOption) (PaginatedList[meta.WithMeta[team.Team]], error)
	GetByID(ctx context.Context, id int64) (meta.WithMeta[team.Team], error)
	Create(ctx context.Context, t team.Team) (meta.WithMeta[team.Team], error)
	Update(ctx context.Context, t team.Team, fields ...TeamField) error
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	Delete(ctx context.Context, id int64) error
	GetMembers(ctx context.Context, teamID int64) ([]meta.WithMeta[user.User], error)
	AddMembers(ctx context.Context, memberships []TeamMembership) error
	RemoveMembers(ctx context.Context, memberships []TeamMembership) error
	GetTeamLinksByUserIDs(ctx context.Context, userIDs []int64) (map[int64][]meta.Link, error)
	// BulkCreate fills IDs for created or existing external identities; skipped name conflicts get ID zero.
	BulkCreate(ctx context.Context, teams []team.Team) error
}

func WithIdentitySource(source user.IdentitySource) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "identity_source",
			Op:    OpEq,
			Value: string(source),
		})
	}
}

func WithExternalGroups(groupIDs []string) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: "external_id",
			Op:    OpIn,
			Value: groupIDs,
		})
	}
}
