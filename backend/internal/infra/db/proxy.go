package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type queryExecutor interface {
	Exec(
		ctx context.Context,
		sql string,
		arguments ...any,
	) (commandTag pgconn.CommandTag, err error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	CopyFrom(
		ctx context.Context,
		tableName pgx.Identifier,
		columnNames []string,
		rowSrc pgx.CopyFromSource,
	) (int64, error)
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

func (u *connProxy) currentTx() (pgx.Tx, error) {
	if u.tx == nil {
		return nil, errors.New("no active transaction")
	}
	return u.tx, nil
}

func (u *connProxy) Begin(ctx context.Context) error {
	if u.tx != nil {
		return errors.New("transaction already started")
	}
	tx, err := u.conn.Begin(ctx)
	if err != nil {
		return err
	}
	u.tx = tx
	return nil
}

func (u *connProxy) Commit(ctx context.Context) error {
	if u.tx == nil {
		return errors.New("no transaction to commit")
	}
	defer func() { u.tx = nil }()
	return u.tx.Commit(ctx)

}

func (u *connProxy) Rollback(ctx context.Context) error {
	if u.tx == nil {
		return errors.New("no transaction to rollback")
	}
	defer func() { u.tx = nil }()
	return u.tx.Rollback(ctx)
}

func (u *connProxy) Release() {
	u.conn.Release()
}
