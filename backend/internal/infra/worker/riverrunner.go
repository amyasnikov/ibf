package worker

import (
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

type RiverRunner struct {
	pool   *pgxpool.Pool
	client *river.Client[pgx.Tx]
}

func NewRiverRunner(pool *pgxpool.Pool, workers *river.Workers) (*RiverRunner, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Workers: workers,
	})
	if err != nil {
		return nil, err
	}
	return &RiverRunner{
		client: client,
		pool:   pool,
	}, nil
}
