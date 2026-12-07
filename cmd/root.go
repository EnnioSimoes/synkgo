/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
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

// Version é injetada em tempo de build via -ldflags (ex.: -X .../cmd.Version=v0.1.0).
var Version = "dev"

var (
	cfgFile string
	envName string
)

// resolveConfigPath determina qual arquivo de configuração usar.
// Aceita um argumento posicional opcional [env] (ex.: "synkgo sync hml" -> synkgo-hml.json),
// além das flags --env e --config. Por padrão usa synkgo.json (ou descobre synkgo-*.json).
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
	Short: "Command line tool for copy database",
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
	
Synkgo is a command line tool for help copy data between databases with same 
structure. For example: It is useful when you need copy a use case in production for your 
homolog or develop environment.`,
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
