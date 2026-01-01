package cmd

import (
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage application configuration",
	Long:  `Manage application behavior configuration. Validate, initialize, and view current configuration values.`,
}

func init() {
	rootCmd.AddCommand(configCmd)
}
