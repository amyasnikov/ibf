package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type transactional interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

func WithPgUoW[U any](
	pool *pgxpool.Pool,
	createTX bool,
	build func(conn *pgxpool.Conn) U,
) func(ctx context.Context, fn func(U) error) error {
	return func(ctx context.Context, fn func(U) error) error {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		u := build(conn)
		if createTX {
			err := any(u).(transactional).Begin(ctx)
			if err != nil {
				return err
			}
			defer any(u).(transactional).Rollback(ctx)
		}
		if err := fn(u); err != nil {
			return err
		}
		if createTX {
			return any(u).(transactional).Commit(ctx)
		}
		return nil
	}
}
