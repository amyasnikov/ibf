package main

import (
	"context"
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
			migrate, err := cmd.Flags().GetBool("migrate")
			if err != nil {
				return err
			}
			ctx, cancel := signalContext()
			defer cancel()
			cfg := entrypoints.AddSuperuserConfig{
				DBString:    dbURL,
				GetUsername: withExit(ctx, func() string { fmt.Println(); return getValue(cmd, "username") }),
				GetEmail:    withExit(ctx, func() string { return getValue(cmd, "email") }),
				GetPassword: withExit(ctx, func() string { return getSecretValue(cmd, "password") }),
				Migrate:     migrate,
			}
			return cfg.Run(ctx)
		},
	}

	cmd.Flags().String("username", "", "Superuser username")
	cmd.Flags().String("email", "", "Superuser email")
	cmd.Flags().String("password", "", "Superuser password")
	cmd.Flags().Bool("migrate", false, "Apply database migrations")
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

// exit at Ctrl-C or similar while waiting for input
func withExit(ctx context.Context, fn func() string) func() string {
	return func() string {
		ch := make(chan string)
		go func() {
			ch <- fn()
			close(ch)
		}()
		select {
		case <-ctx.Done():
			fmt.Println()
			os.Exit(1)
		case val := <-ch:
			return val
		}
		return ""
	}
}
