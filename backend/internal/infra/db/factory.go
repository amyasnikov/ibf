package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type pgUoWFactory struct {
	pool *pgxpool.Pool
}

func NewPgUoWFactory(pool *pgxpool.Pool) *pgUoWFactory {
	return &pgUoWFactory{
		pool: pool,
	}
}

func (f *pgUoWFactory) GetUoW(ctx context.Context) (*PgUoW, error) {
	conn, err := f.pool.Acquire(ctx)
	if err != nil {
		return &PgUoW{}, err
	}
	return &PgUoW{
		proxy: &connProxy{
			conn: conn,
		},
	}, nil
}
