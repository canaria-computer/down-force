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
		executeLiteCollection("evidence.yaml", true)
	},
}

func init() {
	liteCmd.AddCommand(runCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// runCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// runCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
