package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type uoWFactory struct {
	Pool *pgxpool.Pool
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
		Pool: pool,
	}, nil
}

func (f *uoWFactory) GetUoW(ctx context.Context) (*uow, error) {
	conn, err := f.Pool.Acquire(ctx)
	if err != nil {
		return &uow{}, err
	}
	return &uow{
		conn: conn,
	}, nil
}
