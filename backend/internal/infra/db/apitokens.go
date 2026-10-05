package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type ApiTokenRepository struct {
	db *connProxy
}

func (r *ApiTokenRepository) Create(ctx context.Context, token user.ApiToken) error {
	_, err := r.db.getExec().Exec(ctx,
		`INSERT INTO api_tokens (id, user_id, name, token_hash, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		token.ID, token.UserID, token.Name, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	)
	return err
}

func (r *ApiTokenRepository) GetByID(ctx context.Context, id int64) (user.ApiToken, error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, user_id, name, token_hash, expires_at, created_at
		 FROM api_tokens WHERE id = $1`, id,
	)
	var t user.ApiToken
	if err := row.Scan(&t.ID, &t.UserID, &t.Name, &t.TokenHash, &t.ExpiresAt, &t.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.ApiToken{}, repository.ErrNotFound
		}
		return user.ApiToken{}, err
	}
	return t, nil
}

func (r *ApiTokenRepository) ListByUserID(ctx context.Context, userID int64) ([]user.ApiToken, error) {
	rows, err := r.db.getExec().Query(ctx,
		`SELECT id, user_id, name, token_hash, expires_at, created_at
		 FROM api_tokens WHERE user_id = $1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []user.ApiToken
	for rows.Next() {
		var t user.ApiToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.TokenHash, &t.ExpiresAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

func (r *ApiTokenRepository) ListAll(ctx context.Context) ([]user.ApiToken, error) {
	rows, err := r.db.getExec().Query(ctx,
		`SELECT id, user_id, name, token_hash, expires_at, created_at
		 FROM api_tokens ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []user.ApiToken
	for rows.Next() {
		var t user.ApiToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.TokenHash, &t.ExpiresAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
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
