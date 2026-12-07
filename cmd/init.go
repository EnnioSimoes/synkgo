/*
Copyright © 2025-2026 Ennio Simões
Licensed under the MIT License. See LICENSE file for details.
*/
package cmd

import (
	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init [env]",
	Short: "Initialize synkgo configuration file (synkgo.json or synkgo-<env>.json)",
	Args:  cobra.MaximumNArgs(1),
	Long: `Initialize synkgo configuration file (synkgo.json, or synkgo-<env>.json when env is provided).
If the file already exists, database credentials are preserved and you can re-select tables.

Examples:
  synkgo init
  synkgo init dev
  synkgo init hml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := resolveConfigPath(args, false)
		if err != nil {
			return err
		}
		return config.Initialize(cmd.Context(), path)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
