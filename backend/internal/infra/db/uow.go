package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type uow struct {
	conn *pgxpool.Conn
	tx   pgx.Tx
}

func (u *uow) Begin(ctx context.Context) error {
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

func (u *uow) Commit(ctx context.Context) error {
	if u.tx == nil {
		return errors.New("no transaction to commit")
	}
	defer func() { u.tx = nil }()
	return u.tx.Commit(ctx)
}

func (u *uow) Rollback(ctx context.Context) error {
	if u.tx == nil {
		return errors.New("no transaction to rollback")
	}
	defer func() { u.tx = nil }()
	return u.tx.Rollback(ctx)
}
