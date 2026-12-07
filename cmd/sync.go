/*
Copyright © 2025-2026 Ennio Simões
Licensed under the MIT License. See LICENSE file for details.
*/
package cmd

import (
	"fmt"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/EnnioSimoes/synkgo/internal/config/prompts"
	"github.com/EnnioSimoes/synkgo/internal/engine"
	"github.com/spf13/cobra"
)

var (
	syncWorkers   int
	syncBatchSize int
	syncRetries   int
	syncTables    []string
	syncDryRun    bool
	syncYes       bool
)

// syncCmd represents the sync command
var syncCmd = &cobra.Command{
	Use:   "sync [env]",
	Short: "Start the synchronization process",
	Args:  cobra.MaximumNArgs(1),
	Long: `Start the synchronization process between source and destination databases.
By default reads synkgo.json, or synkgo-<env>.json when an environment is passed
(e.g. 'synkgo sync dev' reads synkgo-dev.json, 'synkgo sync hml' reads synkgo-hml.json).

Examples:
  synkgo sync
  synkgo sync dev --dry-run
  synkgo sync hml --workers 4 --batch-size 500
  synkgo sync --tables clientes,pedidos --workers 2
  synkgo sync --yes`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if syncWorkers < 1 {
			return fmt.Errorf("--workers must be at least 1 (got %d)", syncWorkers)
		}
		if syncBatchSize < 1 {
			return fmt.Errorf("--batch-size must be at least 1 (got %d)", syncBatchSize)
		}
		if syncRetries < 0 {
			return fmt.Errorf("--retries must be >= 0 (got %d)", syncRetries)
		}

		path, err := resolveConfigPath(args, true)
		if err != nil {
			return err
		}

		if !syncDryRun {
			cfg, err := config.Load(path)
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			tablesToSync := cfg.Tables
			if len(syncTables) > 0 {
				tablesToSync = syncTables
			}
			if len(tablesToSync) == 0 {
				return fmt.Errorf("no tables specified for sync (configure %s or pass --tables)", path)
			}

			fmt.Println("⚠️  WARNING: All existing data in the following destination tables will be PERMANENTLY DELETED (TRUNCATE):")
			fmt.Printf("   Destination: %s:%s/%s\n",
				cfg.DatabaseDestination.Host,
				cfg.DatabaseDestination.Port,
				cfg.DatabaseDestination.Database,
			)
			fmt.Printf("   Tables (%d):  %v\n\n", len(tablesToSync), tablesToSync)

			if !syncYes {
				confirmed, err := prompts.RunConfirmPrompt("Proceed and truncate destination tables")
				if err != nil {
					return err
				}
				if !confirmed {
					fmt.Println("Sync cancelled. No data was modified.")
					return nil
				}
			}
		}

		opts := engine.SyncOptions{
			ConfigPath: path,
			Tables:     syncTables,
			Workers:    syncWorkers,
			BatchSize:  syncBatchSize,
			Retries:    syncRetries,
			DryRun:     syncDryRun,
		}
		return engine.Sync(cmd.Context(), opts)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)

	syncCmd.Flags().IntVarP(&syncWorkers, "workers", "w", 4, "Number of concurrent workers (goroutines) for async copy")
	syncCmd.Flags().IntVarP(&syncBatchSize, "batch-size", "b", engine.DefaultBatchSize, "Number of rows per batch INSERT")
	syncCmd.Flags().IntVarP(&syncRetries, "retries", "r", engine.DefaultRetries, "Number of retries per table on transient failures")
	syncCmd.Flags().StringSliceVarP(&syncTables, "tables", "t", nil, "Comma-separated list of tables to sync (overrides config file)")
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", false, "Preview row counts without truncating or writing data")
	syncCmd.Flags().BoolVarP(&syncYes, "yes", "y", false, "Skip confirmation prompt before truncating destination tables")
}
