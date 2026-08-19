package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newRootCommand() (*cobra.Command, error) {
	root := &cobra.Command{
		Use:   "iacinator",
		Short: "IaCinator CLI tool",
	}

	root.PersistentFlags().String("dburl", "", "Database connection string")
	if err := viper.BindPFlag("dburl", root.PersistentFlags().Lookup("dburl")); err != nil {
		return nil, fmt.Errorf("bind dburl flag: %w", err)
	}
	viper.BindEnv("dburl", "ICN_DBURL")
	viper.BindEnv("mode", "ICN_DEBUG")

	root.AddCommand(
		newRunCommand(),
		newMigrateCommand(),
		newWorkerCommand(),
		newWebCommand(),
		newAddSuperuserCommand(),
	)
	return root, nil
}
