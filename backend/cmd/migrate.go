package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

func newMigrateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Database migrations",
	}

	for _, def := range migrationCommandDefs() {
		sub := &cobra.Command{
			Use:   fmt.Sprintf("%s [args...]", def.use),
			Short: def.short,
			Args:  cobra.ArbitraryArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				dbURL, err := requireDBURL()
				if err != nil {
					return err
				}
				ctx, cancel := signalContext()
				defer cancel()
				cfg := entrypoints.MigrationConfig{
					Command:  def.command,
					Args:     args,
					DbString: dbURL,
				}
				return cfg.Migrate(ctx)
			},
		}
		cmd.AddCommand(sub)
	}

	return cmd
}

type migrationCommandDef struct {
	use     string
	short   string
	command entrypoints.MigrationCommand
}

func migrationCommandDefs() []migrationCommandDef {
	return []migrationCommandDef{
		{use: "up", short: "Apply all pending migrations", command: entrypoints.CommandUp},
		{use: "down", short: "Rollback a single migration", command: entrypoints.CommandDown},
		{use: "status", short: "Show migration status", command: entrypoints.CommandStatus},
		{
			use:     "up-to",
			short:   "Apply migrations up to a target version",
			command: entrypoints.CommandUpTo,
		},
		{use: "up-by-one", short: "Apply a single migration", command: entrypoints.CommandUpByOne},
		{
			use:     "down-to",
			short:   "Rollback migrations down to a target version",
			command: entrypoints.CommandDownTo,
		},
		{
			use:     "redo",
			short:   "Rollback and re-apply the latest migration",
			command: entrypoints.CommandRedo,
		},
		{use: "reset", short: "Rollback all migrations", command: entrypoints.CommandReset},
	}
}
