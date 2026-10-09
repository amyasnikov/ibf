package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/amyasnikov/infrabuf/internal/entrypoints"
)

func newAddSuperuserCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "addsuperuser",
		Short:         "Create a superuser account",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dbURL, err := requireDBURL()
			if err != nil {
				return err
			}
			username := getValue(cmd, "username")
			email := getValue(cmd, "email")
			password := getSecretValue(cmd, "password")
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
	return cmd
}

func getValue(cmd *cobra.Command, varname string) (res string) {
	if value, err := cmd.Flags().GetString(varname); err == nil && value != "" {
		return value
	}
	for res == "" {
		fmt.Printf("%s: ", varname)
		fmt.Scan(&res)
	}
	return
}

func getSecretValue(cmd *cobra.Command, varname string) (res string) {
	if value, err := cmd.Flags().GetString(varname); err == nil && value != "" {
		return value
	}
	for res == "" {
		fmt.Printf("%s: ", varname)
		secret, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err == nil {
			res = string(secret)
		}
	}
	return
}
