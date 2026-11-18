package main

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
)

const defaultBind = "127.0.0.1:8009"

func newWebCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runweb",
		Short: "Run web server",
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
			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.WebServerConfig{
				Host:               host,
				Port:               port,
				DBString:           dbURL,
				Debug:              viper.GetBool("mode"),
				CORSAllowedOrigins: parseCORSOrigins(viper.GetString("cors_origins")),
				PublicURL:          publicURL,
			}
			return cfg.StartServer(ctx)
		},
	}

	cmd.Flags().String("bind", defaultBind, "Host and port to bind to")
	return cmd
}

func parseCORSOrigins(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
