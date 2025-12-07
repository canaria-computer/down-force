package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version will be set by the linker.
var version = "unknown"

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of down-force",
	Long:  `All software has versions. This is down-force's.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("down-force version %s\n", version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}