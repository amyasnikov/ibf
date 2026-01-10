package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type queryExecutor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (commandTag pgconn.CommandTag, err error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}


type connProxy struct {
	conn *pgxpool.Conn
	tx   pgx.Tx
}


func (u *connProxy) getExec() queryExecutor {
	if u.tx != nil {
		return u.tx
	}
	return u.conn
}

