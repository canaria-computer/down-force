/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

// refreshCmd represents the refresh command
var refreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Refresh cached access information",
	Long: `Force refresh the cached access information by fetching fresh data from IP providers.

This clears the existing cache and immediately fetches new access information,
then displays the updated data.

Example:
  down-force cache refresh
`,
	Run: runCacheRefresh,
}

func init() {
	cacheCmd.AddCommand(refreshCmd)
}

func runCacheRefresh(cmd *cobra.Command, args []string) {
	log.Info("Refreshing access information...")

	accessInfo, err := utils.GetAccessInfo(true) // Force refresh
	if err != nil {
		log.Fatalf("Failed to refresh access info: %v", err)
	}

	log.Info("✅ Cache refreshed successfully")
	log.Info("Access info", 
		"ipv4", accessInfo.FromIPv4,
		"country", accessInfo.Country,
		"location", accessInfo.Location,
	)
}
