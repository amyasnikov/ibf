package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type ApiTokenRepository struct {
	db *connProxy
}

func (r *ApiTokenRepository) Create(ctx context.Context, token user.ApiToken) error {
	cmdTag, err := r.db.getExec().Exec(ctx,
		`INSERT INTO api_tokens (
			id, user_id, name, token_hash, allow_write, allow_workflows, allow_apply, expires_at, created_at
		 ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (id) DO NOTHING`,
		token.ID, token.User.ID, token.Name, token.TokenHash,
		token.Grants.Write, token.Grants.Workflows, token.Grants.Apply, token.ExpiresAt, token.CreatedAt,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrIDCollision
	}
	return nil
}

func (r *ApiTokenRepository) GetByID(ctx context.Context, id int64) (user.ApiToken, error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT t.id, t.user_id, u.username, t.name, t.token_hash,
			t.allow_write, t.allow_workflows, t.allow_apply, t.expires_at, t.created_at
		 FROM api_tokens t JOIN users u ON u.id = t.user_id WHERE t.id = $1`, id,
	)
	return scanApiToken(row)
}

func (r *ApiTokenRepository) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(sm.Columns(psql.F("count", psql.Raw("*"))), sm.From("api_tokens").As("t"))
	applyFiltersAndSearch(q, spec, "t")
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, err
	}
	var count int
	err = r.db.getExec().QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *ApiTokenRepository) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[user.ApiToken], error) {
	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(
			"t.id",
			"t.user_id",
			"u.username",
			"t.name",
			"t.token_hash",
			"t.allow_write",
			"t.allow_workflows",
			"t.allow_apply",
			"t.expires_at",
			"t.created_at",
		),
		sm.From("api_tokens").As("t"),
		sm.InnerJoin("users").As("u").OnEQ(psql.Quote("u", "id"), psql.Quote("t", "user_id")),
	)
	applyFiltersAndSearch(q, spec, "t")
	applyOrder(q, spec.OrderBy, "-created_at", "t")
	q.Apply(sm.OrderBy("t.id"))
	applyPagination(q, spec.Page, spec.PageSize)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return repository.PaginatedList[user.ApiToken]{}, err
	}
	rows, err := r.db.getExec().Query(ctx, query, args...)
	if err != nil {
		return repository.PaginatedList[user.ApiToken]{}, err
	}
	defer rows.Close()
	tokens := []user.ApiToken{}
	for rows.Next() {
		token, err := scanApiToken(rows)
		if err != nil {
			return repository.PaginatedList[user.ApiToken]{}, err
		}
		tokens = append(tokens, token)
	}
	return repository.PaginatedList[user.ApiToken]{Page: spec.Page, PageSize: spec.PageSize, Items: tokens}, rows.Err()
}

func (r *ApiTokenRepository) Delete(ctx context.Context, id int64) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM api_tokens WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func scanApiToken(row scannable) (user.ApiToken, error) {
	var token user.ApiToken
	if err := row.Scan(&token.ID, &token.User.ID, &token.User.Name, &token.Name,
		&token.TokenHash, &token.Grants.Write, &token.Grants.Workflows, &token.Grants.Apply,
		&token.ExpiresAt, &token.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.ApiToken{}, repository.ErrNotFound
		}
		return user.ApiToken{}, err
	}
	return token, nil
}
