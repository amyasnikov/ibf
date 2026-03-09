package entrypoints

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/infra/db"
	"github.com/amyasnikov/iacinator/internal/service/auth"
	"github.com/amyasnikov/iacinator/internal/service/authz"
)

type AddSuperuserConfig struct {
	DBString string
	Username string
	Email    string
	Password string
}

func (c AddSuperuserConfig) Run(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, c.DBString)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer pool.Close()

	svc := c.buildUserService(pool)
	caller := user.User{IsSuperuser: true}
	request := auth.UserCreateRequest{
		Username:    c.Username,
		Email:       c.Email,
		Password:    c.Password,
		IsSuperuser: true,
	}
	res, err := svc.Create(ctx, caller, request)
	if err != nil {
		return fmt.Errorf("failed to create superuser. %w", err)
	}
	slog.Info("Superuser created successfully", "id", res.ID, "username", res.Username)
	return nil
}

func (c AddSuperuserConfig) buildUserService(pool *pgxpool.Pool) *auth.UserService {
	withReadUoW := db.WithPgUoW(pool, false, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	withWriteUoW := db.WithPgUoW(pool, true, func(conn *pgxpool.Conn) auth.UserUoW {
		return db.NewPgUoW(conn)
	})
	return auth.NewUserService(withReadUoW, withWriteUoW, authz.NewAuthorizer(false))
}
