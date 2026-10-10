package entrypoints

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RunAllConfig struct {
	WebServer WebServerConfig
	Worker    WorkerConfig
}

func (c RunAllConfig) Run(ctx context.Context) error {
	if c.WebServer.DBString != c.Worker.DBString {
		return errors.New("web server and worker database URLs must match")
	}
	pool, err := pgxpool.New(ctx, c.WebServer.DBString)
	if err != nil {
		return err
	}
	defer pool.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make(chan error, 2)
	go func() { errs <- c.WebServer.startServer(ctx, pool) }()
	go func() { errs <- c.Worker.run(ctx, pool) }()

	firstErr := <-errs
	cancel()
	return errors.Join(firstErr, <-errs)
}
