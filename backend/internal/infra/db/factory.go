package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type uoWFactory struct {
	pool *pgxpool.Pool
}

func NewUoWFactory(connString string) (*uoWFactory, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}
	return &uoWFactory{
		pool: pool,
	}, nil
}

func (f *uoWFactory) GetUoW(ctx context.Context) (*UoW, error) {
	conn, err := f.pool.Acquire(ctx)
	if err != nil {
		return &UoW{}, err
	}
	return &UoW{
		proxy: &connProxy{
			conn: conn,
		},
	}, nil
}
