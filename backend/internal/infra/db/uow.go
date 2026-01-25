package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)



type PgUoW struct {
	proxy *connProxy
}

func NewPgUoW(conn *pgxpool.Conn) *PgUoW {
	return &PgUoW{
		proxy: &connProxy{
			conn: conn,
		},
	}
}

func (u *PgUoW) Begin(ctx context.Context) error {
	return u.proxy.Begin(ctx)
}

func (u *PgUoW) Commit(ctx context.Context) error {
	return u.proxy.Commit(ctx)
}

func (u *PgUoW) Rollback(ctx context.Context) error {
	return u.proxy.Rollback(ctx)
}


func (u *PgUoW) Release() {
	u.proxy.Release()
}



func (u *PgUoW) DataFileRepo() DataFileRepository {
	return DataFileRepository{
		db: u.proxy,
	}
}

func (u *PgUoW) DataSourceRepo() DataSourceRepository {
	return DataSourceRepository{
		db: u.proxy,
	}
}
