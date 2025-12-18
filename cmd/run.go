/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Shorthand for lite interactive evidence collection",
	Long: `Shorthand command for: down-force lite -c evidence.yaml -interactive

This command runs the lite evidence collection in interactive mode using the 'evidence.yaml' configuration file.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Shorthand for: down-force lite -c evidence.yaml -interactive
		executeLiteCollection("evidence.yaml", true, browserPath, false)
	},
}

func init() {
	liteCmd.AddCommand(runCmd)

	// Local flag for run command, sharing the same variable as lite command
	runCmd.Flags().StringVarP(&browserPath, "browser", "b", "", "Path to browser executable")
}
