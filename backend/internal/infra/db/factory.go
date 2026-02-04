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

func WithPgUoW[U transactional](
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
			err := u.Begin(ctx)
			if err != nil {
				return err
			}
			defer u.Rollback(ctx)
		}
		if err := fn(u); err != nil {
			return err
		}
		if createTX {
			return u.Commit(ctx)
		}
		return nil
	}
}
