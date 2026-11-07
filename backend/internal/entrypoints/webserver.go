package entrypoints

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	restclient "github.com/amyasnikov/infrabuf/internal/api/rest/client"
	infraauth "github.com/amyasnikov/infrabuf/internal/infra/auth"
	"github.com/amyasnikov/infrabuf/internal/infra/db"
	"github.com/amyasnikov/infrabuf/internal/infra/worker"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
	portsauth "github.com/amyasnikov/infrabuf/internal/ports/auth"
	"github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
	svcblock "github.com/amyasnikov/infrabuf/internal/service/block"
	"github.com/amyasnikov/infrabuf/internal/service/data"
	svcinfra "github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
	svcprovider "github.com/amyasnikov/infrabuf/internal/service/provider"
	svcsavedfilter "github.com/amyasnikov/infrabuf/internal/service/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/service/settings"
	"github.com/amyasnikov/infrabuf/internal/webui"

	"log/slog"
)

const validationAPIClientQueryLimit = 20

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
	return c.startServer(ctx, pool)
}

func (c WebServerConfig) startServer(ctx context.Context, pool *pgxpool.Pool) error {
	riverClient, err := worker.NewRiverClient(pool, nil)
	if err != nil {
		return fmt.Errorf("failed to create river client: %w", err)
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

	c.addPublicRoutes(r)

	// Auth service (needed for middleware and login/logout routes)
	authSvc := c.buildAuthService(pool)
	authorizer := authz.NewAuthorizer(c.DisableAuth)

	// Public routes (no auth required)
	publicAPI := r.Group("/api")
	authCtrl := rest.NewAuthController(authSvc)
	authCtrl.Register(publicAPI)

	// Protected routes (auth required unless disabled)
	protected := r.Group("/api")
	if !c.DisableAuth {
		protected.Use(rest.AuthMiddleware(authSvc))
	} else {
		protected.Use(rest.MockAuthMiddleware())
	}
	routes := rest.NewProtectedRoutes(protected)

	c.addDatasources(routes, pool, riverClient, authorizer)
	c.addJobs(routes, pool, riverClient, authorizer)
	c.addDatafiles(routes, pool, authorizer)
	c.addUsers(routes, pool, authorizer)
	c.addTeams(routes, pool, authorizer)
	c.addSettings(routes, pool, authorizer)
	c.addInfras(routes, pool, authorizer)
	c.addInfraScopes(routes, pool, riverClient, authorizer)
	c.addSavedFilters(routes, pool, authorizer)
	c.addAuditEntries(routes, pool, authorizer)
	c.addProviderTypes(routes, pool, riverClient, authorizer)
	c.addProviders(routes, pool, authorizer)
	c.addBlockTemplates(routes, pool, authorizer)
	c.addBlocks(routes, pool, authorizer)
	c.addApiTokens(routes, pool)
	webui.Register(r)
	return c.run(ctx, r)
}

func (c WebServerConfig) run(ctx context.Context, r *gin.Engine) error {
	slog.Info("Web server started", "host", c.Host, "port", c.Port)
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler: r,
	}
	go func() {
		<-ctx.Done()
		slog.Warn("shutting down the server")
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()
	err := srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (c WebServerConfig) addPublicRoutes(r gin.IRouter) {
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"healthy": true})
	})
	swaggerHandler := ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/api/swagger/openapi.json"))
	serveSwagger := func(c *gin.Context) {
		switch c.Param("any") {
		case "", "/":
			c.Request.URL.Path = "/api/swagger/index.html"
			c.Request.RequestURI = "/api/swagger/index.html"
		case "/openapi.json":
			c.Data(http.StatusOK, "application/json; charset=utf-8", rest.OpenAPISpec)
			return
		}
		swaggerHandler(c)
	}
	r.GET("/api/swagger", serveSwagger)
	r.GET("/api/swagger/*any", serveSwagger)
}

func (c WebServerConfig) buildAuthService(pool *pgxpool.Pool) *auth.AuthService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.AuthUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.AuthUoW {
		return db.NewPgUoW(conn)
	})
	providers := func(ctx context.Context, fn func(portsauth.IdentityProvider) error) error {
		return withReadUoW(ctx, func(uow auth.AuthUoW) error {
			value, err := uow.SettingsRepo().Get(ctx)
			if err != nil {
				return err
			}
			return fn(infraauth.NewLDAPProvider(value.LDAP))
		})
	}
	return auth.NewAuthService(withReadUoW, withWriteUoW, providers)
}

func (c WebServerConfig) addApiTokens(r rest.ProtectedRoutes, pool *pgxpool.Pool) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.TokenUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.TokenUoW {
		return db.NewPgUoW(conn)
	})
	svc := auth.NewTokenService(withReadUoW, withWriteUoW)
	ctrl := rest.NewApiTokenController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addSettings(r rest.ProtectedRoutes, pool *pgxpool.Pool, authorizer *authz.Authorizer) {
	read := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) settings.SettingsUoW { return db.NewPgUoW(conn) })
	write := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) settings.SettingsUoW { return db.NewPgUoW(conn) })
	rest.NewSettingsController(settings.NewSettingsService(read, write, authorizer)).Register(r)
}

func (c WebServerConfig) addDatasources(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	svc := data.NewDataSourceService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewDataSourceController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addJobs(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	svc := jobs.NewJobService(withReadUoW, withWriteUoW, authorizer)
	ctrl := rest.NewJobController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addDatafiles(
	r rest.ProtectedRoutes,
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
	r rest.ProtectedRoutes,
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
	r rest.ProtectedRoutes,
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
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	svc := c.buildInfraService(pool, authorizer)
	ctrl := rest.NewInfraController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addInfraScopes(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) {
	svc := c.buildInfraScopeService(pool, riverClient, authorizer)
	ctrl := rest.NewInfraScopeController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addSavedFilters(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcsavedfilter.SavedFilterUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcsavedfilter.SavedFilterUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcsavedfilter.NewService(withReadUoW, withWriteUoW, authorizer)
	rest.NewSavedFilterController(svc).Register(r)
}

func (c WebServerConfig) addAuditEntries(r rest.ProtectedRoutes, pool *pgxpool.Pool, authorizer *authz.Authorizer) {
	read := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) audit.UoW {
		return db.NewPgUoW(conn)
	})
	rest.NewAuditController(audit.NewService(read, authorizer)).Register(r)
}

func (c WebServerConfig) addProviders(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	svc := c.buildProviderService(pool, authorizer)
	ctrl := rest.NewProviderController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addProviderTypes(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) {
	svc := c.buildProviderTypeService(pool, riverClient, authorizer)
	ctrl := rest.NewProviderTypeController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addBlockTemplates(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) {
	svc := c.buildBlockTemplateService(pool, authorizer)
	ctrl := rest.NewBlockTemplateController(svc)
	ctrl.Register(r)
}

func (c WebServerConfig) addBlocks(
	r rest.ProtectedRoutes,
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
	clientFactory := func(infraID int64, queryLimit int) api.APIClient {
		return restclient.New(restclient.Config{
			CurrentInfraID:       infraID,
			QueryLimit:           uint(queryLimit),
			BlockService:         blockSvc,
			BlockTemplateService: c.buildBlockTemplateService(pool, authorizer),
			ScopeService:         c.buildInfraScopeService(pool, nil, authorizer),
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

func (c WebServerConfig) buildInfraScopeService(
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *svcinfra.InfraScopeService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcinfra.InfraScopeUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcinfra.InfraScopeUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	return svcinfra.NewInfraScopeService(withReadUoW, withWriteUoW, authorizer)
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
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *svcprovider.ProviderTypeService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.ProviderTypeUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	return svcprovider.NewProviderTypeService(withReadUoW, withWriteUoW, authorizer)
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
