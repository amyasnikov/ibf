package entrypoints

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amyasnikov/iacinator/internal/api/rest"
	restclient "github.com/amyasnikov/iacinator/internal/api/rest/client"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/infra/worker"
	"github.com/amyasnikov/iacinator/internal/ports/api"
	"github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/service/auth"
	"github.com/amyasnikov/iacinator/internal/service/authz"
	svcblock "github.com/amyasnikov/iacinator/internal/service/block"
	"github.com/amyasnikov/iacinator/internal/service/data"
	svcinfra "github.com/amyasnikov/iacinator/internal/service/infra"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
	svcprovider "github.com/amyasnikov/iacinator/internal/service/provider"

	"log/slog"
)

const validationAPIClientQueryLimit = 10

type WebServerConfig struct {
	Host               string
	Port               int
	DBString           string
	Debug              bool
	DisableAuth        bool
	CORSAllowedOrigins []string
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

	if len(c.CORSAllowedOrigins) > 0 {
		r.Use(rest.CORSMiddleware(c.CORSAllowedOrigins))
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"healthy": true})
	})

	// Auth service (needed for middleware and login/logout routes)
	authSvc := c.buildAuthService(pool)
	authorizer := authz.NewAuthorizer(c.DisableAuth)

	// Public routes (no auth required)
	publicAPI := r.Group("/api/v1")
	authCtrl := rest.NewAuthController(authSvc)
	authCtrl.Register(publicAPI)

	// Protected routes (auth required unless disabled)
	protected := r.Group("/api/v1")
	if !c.DisableAuth {
		protected.Use(rest.AuthMiddleware(authSvc))
	} else {
		protected.Use(rest.MockAuthMiddleware())
	}

	c.addDatasources(protected, pool, runner, authorizer)
	c.addJobs(protected, pool, authorizer)
	c.addDatafiles(protected, pool, authorizer)
	c.addUsers(protected, pool, authorizer)
	c.addTeams(protected, pool, authorizer)
	c.addInfras(protected, pool, authorizer)
	c.addInfraTenants(protected, pool, authorizer)
	c.addProviderTypes(protected, pool, runner, authorizer)
	c.addProviders(protected, pool, authorizer)
	c.addBlockTemplates(protected, pool, authorizer)
	c.addBlocks(protected, pool, authorizer)

	slog.Info("Web server started", "host", c.Host, "port", c.Port)
	return r.Run(fmt.Sprintf("%s:%d", c.Host, c.Port))
}

func (c WebServerConfig) buildAuthService(pool *pgxpool.Pool) *auth.AuthService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.AuthUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.AuthUoW {
		return db.NewPgUoW(conn)
	})
	return auth.NewAuthService(withReadUoW, withWriteUoW)
}

func (c WebServerConfig) addDatasources(
	r gin.IRouter,
	pool *pgxpool.Pool,
	runner jobrunner.JobRunner,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	svc := data.NewDataSourceService(withReadUoW, withWriteUoW, runner, authorizer)
	ctrl := rest.NewDataSourceController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addJobs(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoW(conn)
	})
	svc := jobs.NewJobService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewJobController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addDatafiles(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	svc := data.NewDataFileService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewDataFileController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addUsers(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	svc := auth.NewUserService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewUserController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addTeams(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.TeamUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.TeamUoW {
		return db.NewPgUoW(conn)
	})
	svc := auth.NewTeamService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewTeamController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addInfras(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcinfra.NewInfraService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewInfraController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addInfraTenants(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraTenantUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraTenantUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcinfra.NewInfraTenantService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewInfraTenantController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addProviders(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.ProviderUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcprovider.NewProviderService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewProviderController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addProviderTypes(
	r gin.IRouter,
	pool *pgxpool.Pool,
	runner jobrunner.JobRunner,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcprovider.NewProviderTypeService(withReadUoW, withWriteUoW, runner, authorizer)
	ctrl := rest.NewProviderTypeController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addBlockTemplates(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcblock.BlockTemplateUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcblock.BlockTemplateUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcblock.NewBlockTemplateService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewBlockTemplateController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addBlocks(
	r gin.IRouter,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcblock.BlockUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcblock.BlockUoW {
		return db.NewPgUoW(conn)
	})

	var blockSvc *svcblock.BlockService
	clientFactory := func(infraID, tenantID int64, queryLimit int) api.APIClient {
		return restclient.New(restclient.Config{
			CurrentInfraID:       infraID,
			CurrentTenantID:      tenantID,
			QueryLimit:           uint(queryLimit),
			BlockService:         blockSvc,
			BlockTemplateService: c.buildBlockTemplateService(pool, authorizer),
			TenantService:        c.buildInfraTenantService(pool, authorizer),
			InfraService:         c.buildInfraService(pool, authorizer),
			ProviderService:      c.buildProviderService(pool, authorizer),
			ProviderTypeService:  c.buildProviderTypeService(pool, nil, authorizer),
		})
	}
	blockSvc = svcblock.NewBlockService(
		withReadUoW,
		withWriteUoW,
		authorizer,
		clientFactory,
		validationAPIClientQueryLimit,
	)
	ctrl := rest.NewBlockController(blockSvc)
	ctrl.Register(r)
}

func (c WebServerConfig) buildInfraService(
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcinfra.InfraService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraUoW {
		return db.NewPgUoW(conn)
	})
	return svcinfra.NewInfraService(withReadUoW, withWriteUoW, authorizer)
}

func (c WebServerConfig) buildInfraTenantService(
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcinfra.InfraTenantService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraTenantUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraTenantUoW {
		return db.NewPgUoW(conn)
	})
	return svcinfra.NewInfraTenantService(withReadUoW, withWriteUoW, authorizer)
}

func (c WebServerConfig) buildProviderService(
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcprovider.ProviderService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.ProviderUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderUoW {
		return db.NewPgUoW(conn)
	})
	return svcprovider.NewProviderService(withReadUoW, withWriteUoW, authorizer)
}

func (c WebServerConfig) buildProviderTypeService(
	pool *pgxpool.Pool,
	runner jobrunner.JobRunner,
	authorizer *authz.Authorizer,
) *svcprovider.ProviderTypeService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	return svcprovider.NewProviderTypeService(withReadUoW, withWriteUoW, runner, authorizer)
}

func (c WebServerConfig) buildBlockTemplateService(
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcblock.BlockTemplateService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcblock.BlockTemplateUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcblock.BlockTemplateUoW {
		return db.NewPgUoW(conn)
	})
	return svcblock.NewBlockTemplateService(withReadUoW, withWriteUoW, authorizer)
}
