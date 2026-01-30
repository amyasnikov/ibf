package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/amyasnikov/iacinator/internal/entrypoints"
)

const (
	defaultMaxParallel = 100
	defaultBatchSize   = 100
)

func newWorkerCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runworker",
		Short: "Run job worker",
		RunE: func(cmd *cobra.Command, _ []string) error {
			dbURL, err := requireDBURL()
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
			cfg := entrypoints.WorkerConfig{
				DBString:    dbURL,
				MaxParallel: maxParallel,
				SyncConfig: entrypoints.SyncConfig{
					FileBatchSize: defaultBatchSize,
					TmpDir:        os.TempDir(),
				},
			}
			return cfg.Run(ctx)
		},
	}

	cmd.Flags().Int("max-parallel", defaultMaxParallel, "Max concurrent jobs")
	return cmd
}
