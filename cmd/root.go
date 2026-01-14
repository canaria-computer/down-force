package cmd

import (
	"os"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	debug   bool
)

var rootCmd = &cobra.Command{
	Use:     "down-force",
	Short:   "A phishing evidence collection tool",
	Long:    `down-force is a CLI tool designed to automate the process of collecting evidence of phishing attacks.`,
	Version: version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Set log level based on debug flag
		if debug {
			log.SetLevel(log.DebugLevel)
			log.Debug("Debug mode enabled")
		}

		configCommands := map[string]bool{
			"config":          true,
			"config init":     true,
			"config validate": true,
			"config show":     true,
		}

		if !configCommands[cmd.CommandPath()] {
			_, err := appconfig.LoadConfig(cfgFile)
			if err != nil && cfgFile != "" {
				log.Warn("Failed to load config file. Using default settings.", "error", err)
			}
		}
		return nil
	},
}

func Execute() {
	// Register all flag completion functions
	RegisterAllCompletions()

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetVersionTemplate(`{{printf "%s %s\n" .Name .Version}}`)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config-file", "", "Application config file path (default: ~/.config/down-force/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug/verbose output")
	rootCmd.PersistentFlags().BoolVar(&debug, "verbose", false, "Enable debug/verbose output (alias for --debug)")
}
