package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
)

func newRunCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run web server and job worker",
		RunE: func(cmd *cobra.Command, _ []string) error {
			viper.BindEnv("cors_origins", "IBF_CORS_ORIGINS")
			viper.BindEnv("public_url", "IBF_PUBLIC_URL")
			publicURL, err := requirePublicURL()
			if err != nil {
				return err
			}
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

			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.RunAllConfig{
				WebServer: entrypoints.WebServerConfig{
					Host:               host,
					Port:               port,
					DBString:           dbURL,
					Debug:              viper.GetBool("mode"),
					CORSAllowedOrigins: parseCORSOrigins(viper.GetString("cors_origins")),
					PublicURL:          publicURL,
				},
				Worker: entrypoints.WorkerConfig{
					DBString:    dbURL,
					MaxParallel: maxParallel,
					SyncConfig: entrypoints.SyncConfig{
						FileBatchSize: defaultBatchSize,
						TmpDir:        os.TempDir(),
					},
				},
			}
			return cfg.Run(ctx)
		},
	}

	cmd.Flags().String("bind", defaultBind, "Host and port to bind to")
	cmd.Flags().Int("maxparallel", defaultMaxParallel, "Max concurrent jobs")
	return cmd
}
