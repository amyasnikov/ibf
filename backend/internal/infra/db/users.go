package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type UserRepository struct {
	db *connProxy
}

func (r *UserRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.F("count", psql.Raw("*"))),
		sm.From("users"),
	)
	applyFiltersAndSearch(q, spec, "")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	row := r.db.getExec().QueryRow(ctx, query, args...)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *UserRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[user.User]], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"id",
			"username",
			"email",
			"password_hash",
			"is_superuser",
			"identity_source",
			"created_at",
			"updated_at",
		),
		sm.From("users"),
	)
	applyFiltersAndSearch(q, spec, "")
	applyOrder(q, spec.OrderBy, "username", "")
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[user.User]]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[meta.WithMeta[user.User]]{}, err
	}
	defer rows.Close()

	var users []meta.WithMeta[user.User]
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[user.User]]{}, err
		}
		users = append(users, u)
	}
	if users == nil {
		users = []meta.WithMeta[user.User]{}
	}
	return repository.PaginatedList[meta.WithMeta[user.User]]{
		Page:     spec.Page,
		PageSize: spec.PageSize,
		Items:    users,
	}, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (meta.WithMeta[user.User], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, username, email, password_hash, is_superuser, identity_source, created_at, updated_at
		 FROM users WHERE id = $1`, id,
	)
	return scanUser(row)
}

func (r *UserRepository) GetByUsername(
	ctx context.Context,
	username string,
) (meta.WithMeta[user.User], error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, username, email, password_hash, is_superuser, identity_source, created_at, updated_at
		 FROM users WHERE username = $1`, username,
	)
	return scanUser(row)
}

func (r *UserRepository) Create(
	ctx context.Context,
	u user.User,
) (meta.WithMeta[user.User], error) {
	if u.IdentitySource == "" {
		u.IdentitySource = user.IdentitySourceLocal
	}
	row := r.db.getExec().QueryRow(ctx,
		`INSERT INTO users (username, email, password_hash, is_superuser, identity_source)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		u.Username, u.Email, u.PasswordHash, u.IsSuperuser, u.IdentitySource,
	)
	var metaUser meta.WithMeta[user.User]
	if err := row.Scan(&u.ID, &metaUser.CreatedAt, &metaUser.UpdatedAt); err != nil {
		if dupErr := mapUserDuplicate(err, u); dupErr != nil {
			return metaUser, dupErr
		}
		return metaUser, err
	}
	return metaUser.WithObj(u), nil
}

func (r *UserRepository) Update(ctx context.Context, u user.User, fields ...repository.UserField) error {
	if len(fields) == 0 {
		fields = repository.AllUserUpdateFields
	}
	setSQL, values, err := userFieldResolver.getSQL(u, fields)
	if err != nil {
		return err
	}
	values = append([]any{u.ID}, values...)
	cmdTag, err := r.db.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE users SET %s, updated_at = DEFAULT WHERE id = $1", setSQL),
		values...,
	)
	if err != nil {
		if dupErr := mapUserDuplicate(err, u); dupErr != nil {
			return dupErr
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func scanUser(row scannable) (meta.WithMeta[user.User], error) {
	var u user.User
	var createdAt, updatedAt time.Time
	if err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.IsSuperuser, &u.IdentitySource,
		&createdAt, &updatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return meta.WithMeta[user.User]{}, repository.ErrNotFound
		}
		return meta.WithMeta[user.User]{}, err
	}
	return meta.NewMeta(u, createdAt, updatedAt), nil
}

func mapUserDuplicate(err error, u user.User) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_username_uniq":
			return meta.NewDuplicateFieldError("User", map[string]string{"Username": u.Username})
		case "users_email_uniq":
			return meta.NewDuplicateFieldError("User", map[string]string{"Email": u.Email})
		}
	}
	return nil
}
