/*
Copyright © 2025-2026 Ennio Simões
Licensed under the MIT License. See LICENSE file for details.
*/
package cmd

import (
	"fmt"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/EnnioSimoes/synkgo/internal/config/prompts"
	"github.com/EnnioSimoes/synkgo/internal/db"
	"github.com/spf13/cobra"
)

// tablesCmd represents the tables command
var tablesCmd = &cobra.Command{
	Use:   "tables [env]",
	Short: "Show or select source and destination tables",
	Args:  cobra.MaximumNArgs(1),
	Long:  `Shows source and destination tables based on synkgo.json (or synkgo-<env>.json), or interactively selects which matching tables to sync.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		selectFlag, err := cmd.Flags().GetBool("select")
		if err != nil {
			return fmt.Errorf("reading --select flag: %w", err)
		}

		path, err := resolveConfigPath(args, true)
		if err != nil {
			return err
		}

		cfg, err := config.Load(path)
		if err != nil {
			return err
		}

		sourceTables, destTables, err := config.FetchTables(cmd.Context(), cfg)
		if err != nil {
			return err
		}

		if selectFlag {
			matched := db.MatchTables(sourceTables, destTables)
			selected, err := prompts.RunMultiSelectTablesPrompt(matched, cfg.Tables)
			if err != nil {
				return err
			}
			cfg.Tables = selected
			return config.Save(path, cfg)
		}

		fmt.Println("Source tables:")
		for _, table := range sourceTables {
			fmt.Printf("  - %s\n", table)
		}

		fmt.Println("\nDestination tables:")
		for _, table := range destTables {
			fmt.Printf("  - %s\n", table)
		}

		matched := db.MatchTables(sourceTables, destTables)
		fmt.Printf("\nMatching tables (%d):\n", len(matched))
		for _, table := range matched {
			fmt.Printf("  - %s\n", table)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(tablesCmd)
	tablesCmd.Flags().BoolP("select", "s", false, "Interactively select matching tables to save in config")
}
