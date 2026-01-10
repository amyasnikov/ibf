package db

import (
	"context"
	"errors"

)



type UoW struct {
	proxy *connProxy
}

func (u *UoW) Begin(ctx context.Context) error {
	if u.proxy.tx != nil {
		return errors.New("transaction already started")
	}
	tx, err := u.proxy.conn.Begin(ctx)
	if err != nil {
		return err
	}
	u.proxy.tx = tx
	return nil
}

func (u *UoW) Commit(ctx context.Context) error {
	if u.proxy.tx == nil {
		return errors.New("no transaction to commit")
	}
	defer func() { u.proxy.tx = nil }()
	return u.proxy.tx.Commit(ctx)
}

func (u *UoW) Rollback(ctx context.Context) error {
	if u.proxy.tx == nil {
		return errors.New("no transaction to rollback")
	}
	defer func() { u.proxy.tx = nil }()
	return u.proxy.tx.Rollback(ctx)
}

// Release the connection back to the pool. UoW can't be used after this.
func (u *UoW) Release() {
	u.proxy.conn.Release()
}

func (u *UoW) DataFileRepo() DataFileRepository {
	return DataFileRepository{
		db: u.proxy,	
	}
}

