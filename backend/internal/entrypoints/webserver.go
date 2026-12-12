package entrypoints

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/amyasnikov/ibf/internal/api/mcp"
	"github.com/amyasnikov/ibf/internal/api/rest"
	restclient "github.com/amyasnikov/ibf/internal/api/rest/client"
	infraauth "github.com/amyasnikov/ibf/internal/infra/auth"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/infra/worker"
	"github.com/amyasnikov/ibf/internal/ports/api"
	portsauth "github.com/amyasnikov/ibf/internal/ports/auth"
	"github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/auth"
	"github.com/amyasnikov/ibf/internal/service/authz"
	svcblock "github.com/amyasnikov/ibf/internal/service/block"
	"github.com/amyasnikov/ibf/internal/service/data"
	svcinfra "github.com/amyasnikov/ibf/internal/service/infra"
	"github.com/amyasnikov/ibf/internal/service/jobs"
	svcprovider "github.com/amyasnikov/ibf/internal/service/provider"
	svcsavedfilter "github.com/amyasnikov/ibf/internal/service/savedfilter"
	"github.com/amyasnikov/ibf/internal/service/settings"
	"github.com/amyasnikov/ibf/internal/webui"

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
	// PublicURL is the validated web UI base URL used in links; when nil, it is derived from request headers.
	PublicURL *url.URL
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

	services := mcp.Services{
		DataSources:    c.addDatasources(routes, pool, riverClient, authorizer),
		Jobs:           c.addJobs(routes, pool, riverClient, authorizer),
		DataFiles:      c.addDatafiles(routes, pool, authorizer),
		Users:          c.addUsers(routes, pool, authorizer),
		Teams:          c.addTeams(routes, pool, authorizer),
		Settings:       c.addSettings(routes, pool, authorizer),
		Infras:         c.addInfras(routes, pool, authorizer),
		Scopes:         c.addInfraScopes(routes, pool, riverClient, authorizer),
		SavedFilters:   c.addSavedFilters(routes, pool, authorizer),
		Audit:          c.addAuditEntries(routes, pool, authorizer),
		ProviderTypes:  c.addProviderTypes(routes, pool, riverClient, authorizer),
		ProviderSync:   c.addProviderSync(routes, pool, riverClient, authorizer),
		Providers:      c.addProviders(routes, pool, authorizer),
		BlockTemplates: c.addBlockTemplates(routes, pool, authorizer),
		Blocks:         c.addBlocks(routes, pool, authorizer),
	}
	c.addApiTokens(routes, pool)
	mcpHandler, err := mcp.NewHandler(services, c.PublicURL)
	if err != nil {
		return fmt.Errorf("failed to create MCP handler: %w", err)
	}
	mcpRoutes := r.Group("/mcp")
	if c.DisableAuth {
		mcpRoutes.Use(rest.MockAuthMiddleware())
	} else {
		mcpRoutes.Use(rest.BearerAuthMiddleware(authSvc))
	}
	mcpRoutes.Match([]string{http.MethodPost, http.MethodGet, http.MethodDelete}, "", gin.WrapH(mcpHandler))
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

func (c WebServerConfig) addSettings(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *settings.SettingsService {
	read := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) settings.SettingsUoW { return db.NewPgUoW(conn) })
	write := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) settings.SettingsUoW { return db.NewPgUoW(conn) })
	svc := settings.NewSettingsService(read, write, authorizer)
	rest.NewSettingsController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addDatasources(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *data.DataSourceService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataSourceUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	svc := data.NewDataSourceService(withReadUoW, withWriteUoW, authorizer)
	rest.NewDataSourceController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addJobs(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *jobs.JobService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) jobs.JobUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	svc := jobs.NewJobService(withReadUoW, withWriteUoW, authorizer)
	rest.NewJobController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addDatafiles(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *data.DataFileService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) data.DataFileUoW {
		return db.NewPgUoW(conn)
	})
	svc := data.NewDataFileService(withReadUoW, withWriteUoW, authorizer)
	rest.NewDataFileController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addUsers(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *auth.UserService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	svc := auth.NewUserService(withReadUoW, withWriteUoW, authorizer)
	rest.NewUserController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addTeams(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *auth.TeamService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.TeamUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.TeamUoW {
		return db.NewPgUoW(conn)
	})
	svc := auth.NewTeamService(withReadUoW, withWriteUoW, authorizer)
	rest.NewTeamController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addInfras(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcinfra.InfraService {
	svc := c.buildInfraService(pool, authorizer)
	rest.NewInfraController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addProviderSync(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *svcprovider.SyncService {
	withUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcprovider.SyncUoW {
		return db.NewPgUoW(conn)
	})
	withUoWTX := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcprovider.SyncUoW {
		return db.NewPgUoWWithJobRunner(conn, riverClient)
	})
	svc := svcprovider.NewSyncService(withUoW, withUoWTX, authorizer)
	rest.NewProviderSyncController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addInfraScopes(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *svcinfra.InfraScopeService {
	svc := c.buildInfraScopeService(pool, riverClient, authorizer)
	rest.NewInfraScopeController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addSavedFilters(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcsavedfilter.Service {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) svcsavedfilter.SavedFilterUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) svcsavedfilter.SavedFilterUoW {
		return db.NewPgUoW(conn)
	})
	svc := svcsavedfilter.NewService(withReadUoW, withWriteUoW, authorizer)
	rest.NewSavedFilterController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addAuditEntries(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *audit.Service {
	read := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) audit.UoW {
		return db.NewPgUoW(conn)
	})
	svc := audit.NewService(read, authorizer)
	rest.NewAuditController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addProviders(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcprovider.ProviderService {
	svc := c.buildProviderService(pool, authorizer)
	rest.NewProviderController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addProviderTypes(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	riverClient *river.Client[pgx.Tx],
	authorizer *authz.Authorizer,
) *svcprovider.ProviderTypeService {
	svc := c.buildProviderTypeService(pool, riverClient, authorizer)
	rest.NewProviderTypeController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addBlockTemplates(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcblock.BlockTemplateService {
	svc := c.buildBlockTemplateService(pool, authorizer)
	rest.NewBlockTemplateController(svc).Register(r)
	return svc
}

func (c WebServerConfig) addBlocks(
	r rest.ProtectedRoutes,
	pool *pgxpool.Pool,
	authorizer *authz.Authorizer,
) *svcblock.BlockService {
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
	rest.NewBlockController(blockSvc).Register(r)
	return blockSvc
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
