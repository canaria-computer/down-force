/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"os"

	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

// clearCmd represents the clear command
var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear cached access information",
	Long: `Remove the cached access information file.

This forces the next evidence collection to fetch fresh access information
from IP providers instead of using cached data.

Example:
  down-force cache clear
`,
	Run: runCacheClear,
}

func init() {
	cacheCmd.AddCommand(clearCmd)
}

func runCacheClear(cmd *cobra.Command, args []string) {
	cachePath := utils.GetCachePath()
	
	if err := os.Remove(cachePath); err != nil {
		if os.IsNotExist(err) {
			log.Info("No cache to clear")
			return
		}
		log.Fatalf("Failed to clear cache: %v", err)
	}

	log.Info("✅ Cache cleared successfully")
}
