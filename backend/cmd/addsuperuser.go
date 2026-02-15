package main

import (
	"github.com/spf13/cobra"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

func newAddSuperuserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "addsuperuser",
		Short: "Create a superuser account",
		RunE: func(cmd *cobra.Command, _ []string) error {
			dbURL, err := requireDBURL()
			if err != nil {
				return err
			}
			username, err := cmd.Flags().GetString("username")
			if err != nil {
				return err
			}
			email, err := cmd.Flags().GetString("email")
			if err != nil {
				return err
			}
			password, err := cmd.Flags().GetString("password")
			if err != nil {
				return err
			}
			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.AddSuperuserConfig{
				DBString: dbURL,
				Username: username,
				Email:    email,
				Password: password,
			}
			return cfg.Run(ctx)
		},
	}

	cmd.Flags().String("username", "", "Superuser username")
	cmd.Flags().String("email", "", "Superuser email")
	cmd.Flags().String("password", "", "Superuser password")
	_ = cmd.MarkFlagRequired("username")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}
