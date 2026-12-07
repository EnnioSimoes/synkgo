/*
Copyright © 2025-2026 Ennio Simões
Licensed under the MIT License. See LICENSE file for details.
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/spf13/cobra"
)

var (
	templateForce  bool
	templateStdout bool
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config [env]",
	Short: "Show or generate configuration",
	Args:  cobra.MaximumNArgs(1),
	Long: `Show the current configuration saved in synkgo.json (or synkgo-<env>.json, with passwords masked),
or use 'synkgo config template [env]' to generate a complete template file ready to edit.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		createFlag, err := cmd.Flags().GetBool("create")
		if err != nil {
			return fmt.Errorf("reading --create flag: %w", err)
		}

		path, err := resolveConfigPath(args, !createFlag)
		if err != nil {
			return err
		}

		if createFlag {
			if _, err := os.Stat(path); err == nil {
				fmt.Printf("%s already exists. Use 'synkgo init' to update table selection.\n", path)
				return nil
			}
			if err := config.Initialize(cmd.Context(), path); err != nil {
				return err
			}
		}

		return showConfig(path)
	},
}

var configTemplateCmd = &cobra.Command{
	Use:   "template [env]",
	Short: "Generate a complete synkgo.json (or synkgo-<env>.json) template",
	Args:  cobra.MaximumNArgs(1),
	Long: `Generate a complete configuration template including database_source,
database_destination, tables, and masking rules (name, company, email, cpf, cnpj)
so you can edit the file directly.

Examples:
  synkgo config template
  synkgo config template dev
  synkgo config template hml --force
  synkgo config template --stdout`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if templateStdout {
			data, err := json.MarshalIndent(config.DefaultTemplate(), "", "  ")
			if err != nil {
				return fmt.Errorf("encoding template JSON: %w", err)
			}
			fmt.Println(string(data))
			return nil
		}

		path, err := resolveConfigPath(args, false)
		if err != nil {
			return err
		}

		if err := config.WriteTemplate(path, templateForce); err != nil {
			return err
		}

		fmt.Printf("✅ Template written to %s (permissions: 0600)\n\n", path)
		fmt.Println("Next steps:")
		fmt.Printf("  1. Edit %s with your source/destination databases, tables, and masking rules.\n", path)
		fmt.Println("  2. Supported masking rules: name, company, email, cpf, cnpj")
		fmt.Println("  3. Optional env vars for passwords: SYNKGO_SOURCE_PASSWORD, SYNKGO_DEST_PASSWORD")
		fmt.Println("  4. Preview safely with: synkgo sync --dry-run")
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available synkgo*.json configuration files in the current directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		files, err := config.DiscoverFiles(".")
		if err != nil {
			return err
		}
		if len(files) == 0 {
			fmt.Println("No synkgo configuration files found. Create one with 'synkgo config template' or 'synkgo --env hml config template'.")
			return nil
		}
		fmt.Println("Available configuration files:")
		for _, f := range files {
			fmt.Printf("  - %s\n", f)
		}
		return nil
	},
}

func maskPassword(password string) string {
	if password == "" {
		return "(empty)"
	}
	return "********"
}

func showConfig(path string) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	fmt.Println("Database source configuration:")
	fmt.Printf("  Host:     %s\n", cfg.DatabaseSource.Host)
	fmt.Printf("  Port:     %s\n", cfg.DatabaseSource.Port)
	fmt.Printf("  Username: %s\n", cfg.DatabaseSource.Username)
	fmt.Printf("  Password: %s\n", maskPassword(cfg.DatabaseSource.Password))
	fmt.Printf("  Database: %s\n", cfg.DatabaseSource.Database)

	fmt.Println("\nDatabase destination configuration:")
	fmt.Printf("  Host:     %s\n", cfg.DatabaseDestination.Host)
	fmt.Printf("  Port:     %s\n", cfg.DatabaseDestination.Port)
	fmt.Printf("  Username: %s\n", cfg.DatabaseDestination.Username)
	fmt.Printf("  Password: %s\n", maskPassword(cfg.DatabaseDestination.Password))
	fmt.Printf("  Database: %s\n", cfg.DatabaseDestination.Database)

	fmt.Println("\nTables configured to sync:")
	if len(cfg.Tables) == 0 {
		fmt.Println("  (none)")
	}
	for _, table := range cfg.Tables {
		fmt.Printf("  - %s\n", table)
	}

	fmt.Println("\nMasking rules (LGPD):")
	if len(cfg.Masking) == 0 {
		fmt.Println("  (none) — run 'synkgo config template --stdout' to see examples")
	} else {
		tables := make([]string, 0, len(cfg.Masking))
		for t := range cfg.Masking {
			tables = append(tables, t)
		}
		sort.Strings(tables)
		for _, t := range tables {
			cols := make([]string, 0, len(cfg.Masking[t]))
			for c := range cfg.Masking[t] {
				cols = append(cols, c)
			}
			sort.Strings(cols)
			for _, c := range cols {
				fmt.Printf("  - %s.%s -> %s\n", t, c, cfg.Masking[t][c])
			}
		}
	}

	return nil
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.Flags().BoolP("create", "c", false, "Create a new config file if it doesn't exist")

	configCmd.AddCommand(configTemplateCmd)
	configTemplateCmd.Flags().BoolVarP(&templateForce, "force", "f", false, "Overwrite config file if it already exists")
	configTemplateCmd.Flags().BoolVar(&templateStdout, "stdout", false, "Print template JSON to stdout instead of writing a file")

	configCmd.AddCommand(configListCmd)
}
