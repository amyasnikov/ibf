package entrypoints

import (
	"context"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/amyasnikov/iacinator/migrations"
)

type MigrationCommand string

// goose commands
const (
	CommandUp      MigrationCommand = "up"
	CommandDown    MigrationCommand = "down"
	CommandStatus  MigrationCommand = "status"
	CommandUpTo    MigrationCommand = "up-to"
	CommandUpByOne MigrationCommand = "up-by-one"
	CommandDownTo  MigrationCommand = "down-to"
	CommandRedo    MigrationCommand = "redo"
	CommandReset   MigrationCommand = "reset"
)

func ParseCommand(command string) (MigrationCommand, error) {
	switch command {
	case "up":
		return CommandUp, nil
	case "down":
		return CommandDown, nil
	case "status":
		return CommandStatus, nil
	case "up-to":
		return CommandUpTo, nil
	case "up-by-one":
		return CommandUpByOne, nil
	case "down-to":
		return CommandDownTo, nil
	case "redo":
		return CommandRedo, nil
	case "reset":
		return CommandReset, nil
	}
	return "", fmt.Errorf("invalid command: %s", command)
}

type MigrationConfig struct {
	Command  MigrationCommand
	Args     []string
	DbString string
}

func (c MigrationConfig) Migrate(ctx context.Context) (err error) {
	goose.SetBaseFS(migrations.FS)
	db, err := goose.OpenDBWithDriver("pgx", c.DbString)
	if err != nil {
		return fmt.Errorf("failed to open DB: %w", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("failed to close DB: %w", closeErr)
		}
	}()

	dir := "."
	if err = goose.RunContext(ctx, string(c.Command), db, dir, c.Args...); err != nil {
		return fmt.Errorf("%s: %w", c.Command, err)
	}
	return nil
}
