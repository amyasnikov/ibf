package main

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

const defaultBind = "127.0.0.1:8009"

func newWebCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runweb",
		Short: "Run web server",
		RunE: func(cmd *cobra.Command, _ []string) error {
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
			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.WebServerConfig{
				Host:     host,
				Port:     port,
				DBString: dbURL,
				Debug:    viper.GetBool("mode"),
			}
			return cfg.StartServer(ctx)
		},
	}

	cmd.Flags().String("bind", defaultBind, "Host and port to bind to")
	return cmd
}
