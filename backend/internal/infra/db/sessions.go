package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type SessionRepository struct {
	db *connProxy
}

func (r *SessionRepository) GetByID(ctx context.Context, id string) (user.Session, error) {
	row := r.db.getExec().QueryRow(ctx,
		`SELECT id, user_id, expires_at, created_at
		 FROM sessions WHERE id = $1`, id,
	)
	var s user.Session
	if err := row.Scan(&s.ID, &s.UserID, &s.ExpiresAt, &s.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.Session{}, repository.ErrNotFound
		}
		return user.Session{}, err
	}
	return s, nil
}

func (r *SessionRepository) Create(ctx context.Context, session user.Session) error {
	_, err := r.db.getExec().Exec(ctx,
		`INSERT INTO sessions (id, user_id, expires_at, created_at)
		 VALUES ($1, $2, $3, $4)`,
		session.ID, session.UserID, session.ExpiresAt, session.CreatedAt,
	)
	return err
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM sessions WHERE id = $1", id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	_, err := r.db.getExec().Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID)
	return err
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	cmdTag, err := r.db.getExec().Exec(ctx, "DELETE FROM sessions WHERE expires_at < NOW()")
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}
