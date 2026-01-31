package entrypoints

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amyasnikov/iacinator/internal/api/rest"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/service/crudservice"

	"log/slog"
)

type WebServerConfig struct {
	Host     string
	Port     int
	DBString string
	Debug    bool
}

func (c WebServerConfig) StartServer(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, c.DBString)
	if err != nil {
		return err
	}
	defer pool.Close()
	runner, err := worker.NewRiverRunner(pool, nil)
	if err != nil {
		return fmt.Errorf("failed to create river runner: %w", err)
	}
	mode := gin.ReleaseMode
	if c.Debug {
		mode = gin.DebugMode
	}
	gin.SetMode(mode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"healthy": true})
	})
	api := r.Group("/api/v1")
	c.addDatasources(api, pool, runner)
	c.addJobs(api, pool)
	c.addDatafiles(api, pool)
	slog.Info("Web server started", "host", c.Host, "port", c.Port)
	return r.Run(fmt.Sprintf("%s:%d", c.Host, c.Port))
}

func (c WebServerConfig) addDatasources(
	r gin.IRouter,
	pool *pgxpool.Pool,
	runner jobrunner.JobRunner,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) crudservice.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) crudservice.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	svc := crudservice.NewDataSourceService(withReadUoW, withWriteUoW, runner)
	ctrl := rest.NewDataSourceController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addJobs(r gin.IRouter, pool *pgxpool.Pool) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) crudservice.JobUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) crudservice.JobUoW {
		return db.NewPgUoW(conn)
	})
	svc := crudservice.NewJobService(withReadUoW, withWriteUoW)
	ctrl := rest.NewJobController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addDatafiles(r gin.IRouter, pool *pgxpool.Pool) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) crudservice.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) crudservice.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	svc := crudservice.NewDataFileService(withReadUoW, withWriteUoW)
	ctrl := rest.NewDataFileController(svc)
	ctrl.Register(r)
}
