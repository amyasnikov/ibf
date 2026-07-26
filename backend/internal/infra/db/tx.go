package db

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

func (u *PgUoW) PgxTx() (pgx.Tx, error) {
	if u.proxy.tx == nil {
		return nil, errors.New("unit of work is not in a transaction")
	}
	return u.proxy.tx, nil
}
