/*
Copyright © 2025-2026 Ennio Simões
Licensed under the MIT License. See LICENSE file for details.
*/
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/EnnioSimoes/synkgo/internal/config"
	"github.com/EnnioSimoes/synkgo/internal/config/prompts"
	"github.com/spf13/cobra"
)

// Version is injected at build time via -ldflags (e.g., -X .../cmd.Version=v0.1.0).
var Version = "dev"

var (
	cfgFile string
	envName string
)

// resolveConfigPath determines which configuration file to use.
// Accepts an optional positional [env] argument (e.g., "synkgo sync hml" -> synkgo-hml.json),
// as well as --env and --config flags. Defaults to synkgo.json (or discovers synkgo-*.json).
func resolveConfigPath(args []string, allowDiscover bool) (string, error) {
	env := envName
	if len(args) > 0 {
		if env != "" || cfgFile != "" {
			return "", fmt.Errorf("cannot combine positional environment %q with --env or --config", args[0])
		}
		env = args[0]
	}

	if cfgFile != "" || env != "" {
		return config.ResolvePath(cfgFile, env)
	}

	if allowDiscover {
		if _, err := os.Stat(config.DefaultFileName); err == nil {
			return config.DefaultFileName, nil
		}

		files, err := config.DiscoverFiles(".")
		if err != nil {
			return "", err
		}
		if len(files) == 1 {
			fmt.Printf("Using config file: %s\n", files[0])
			return files[0], nil
		}
		if len(files) > 1 {
			return prompts.RunSelectConfigFilePrompt(files)
		}
	}

	return config.DefaultFileName, nil
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "synkgo",
	Short: "Fast, concurrent MySQL table synchronization CLI with PII masking",
	Long: `
....................................................................................................
....................................................................................................
....................====-::::::::...=%%%#-.....:---:......+%%%*....--------:........................
...................:=====::::::::..#%=::+%**%%%%***#%%%%+%%=:-#%-..--------:........................
.....................-=-...........%%..:%%%=:.....:....:*%%*..=%=...................................
...................................-%%%%*===-:........:====%%%%%....................................
.............:=+****+=:.............:%%=======:......=======+%*..............-=*****+=:.............
.......:********************:......:%*==========-::==========+%%.......-*******************+........
......-**********************:.....%%=====#%*==========#%+====+%=.....***********************.......
......-####**************####:....=%+====#%%%*========%%%%+====%%.....*####**************####.......
......:*####################*.....+%======**+==========**+=====#%:....-#####################+.......
.......--==*############*==--.....+%========-:.#%%%%-.:-=======#%:....---=+*############+=---.......
.......----------------------.....=%-.:::::.....=%%.......:::..%%.....-----------------------.......
.......---=*=----++----------......%%:......=%%%%=#%%%%.......=%=.....:---+#=----+=----------.......
......:=--------------------=......:%*....::.................-%#......+=--------------------+.......
......-****+===-----====+****.......:%#:....................=%*.......+****+====----====+****.......
......:===++++***************:........*%*:................-%%-........+**********************.......
......:===++==+**++**********........+%%%%%+:..........-*%%%%%-.......+*+=***+***+***********.......
.......=======+**************......=%%%%%%%%-:::::::---+%%%%%%%#......=**********************.......
.........-====+***********+.......#%%%%%%%%=:-----------%%%%%%%%%=......:*#***************-.........
.................................%%%%%%%%%%-::::::::::::+%%%%%%%%%#.................................
......................:.........=%%%%%%%%%#.............:%%%%%%%%%%..........:......................
.....................-=:.........#%%%%%%%%-.............:#%%%%%%%%=.........:=:.....................
...................:=====********-.-%%%%%%...............*%%%%%=:.---------=====....................
....................-===-..........:%%%%%*...............:%%%%%*...........-===-....................
.....................:=............=%%%%%+................%%%%%%............:=:.....................
...................................======:................-=====....................................
....................................................................................................
	
Synkgo is a fast, concurrent CLI tool for copying and synchronizing tables between
MySQL databases with the same schema — ideal for populating staging or development
environments from production safely with built-in PII anonymization (LGPD/GDPR).`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = Version
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "Explicit path to configuration file (default: synkgo.json)")
	rootCmd.PersistentFlags().StringVarP(&envName, "env", "e", "", "Environment suffix for config file (e.g. --env hml -> synkgo-hml.json)")
}
