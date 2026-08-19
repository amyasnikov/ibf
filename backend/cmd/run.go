package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

func newRunCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run web server and job worker",
		RunE: func(cmd *cobra.Command, _ []string) error {
			viper.BindEnv("cors_origins", "ICN_CORS_ORIGINS")
			dbURL, err := requireDBURL()
			if err != nil {
				return err
			}
			bind, err := cmd.Flags().GetString("bind")
			if err != nil {
				return err
			}
			host, port, err := parseBind(bind)
			if err != nil {
				return err
			}
			maxParallel, err := cmd.Flags().GetInt("maxparallel")
			if err != nil {
				return err
			}
			if maxParallel <= 0 {
				return fmt.Errorf("maxparallel must be greater than zero")
			}
			noMigrate, err := cmd.Flags().GetBool("no-migrate")
			if err != nil {
				return err
			}

			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.RunAllConfig{
				WebServer: entrypoints.WebServerConfig{
					Host:               host,
					Port:               port,
					DBString:           dbURL,
					Debug:              viper.GetBool("mode"),
					CORSAllowedOrigins: parseCORSOrigins(viper.GetString("cors_origins")),
				},
				Worker: entrypoints.WorkerConfig{
					DBString:    dbURL,
					MaxParallel: maxParallel,
					SyncConfig: entrypoints.SyncConfig{
						FileBatchSize: defaultBatchSize,
						TmpDir:        os.TempDir(),
					},
				},
				SkipMigration: noMigrate,
			}
			return cfg.Run(ctx)
		},
	}

	cmd.Flags().String("bind", defaultBind, "Host and port to bind to")
	cmd.Flags().Int("maxparallel", defaultMaxParallel, "Max concurrent jobs")
	cmd.Flags().Bool("no-migrate", false, "Skip pending database migrations")
	return cmd
}
