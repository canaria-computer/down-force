/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// cacheCmd represents the cache command
var cacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Manage cached access information",
	Long: `Manage the cached access information used during evidence collection.

The cache stores your IP address, geographic location, ISP, and ASN information
to avoid repeated API calls to IP information providers. Cache is valid for 6 hours.

Available subcommands:
  show    - Display current cached information
  clear   - Remove cached information
  refresh - Force refresh the cache with new data

Examples:
  # Show current cache
  down-force cache show

  # Clear cache
  down-force cache clear

  # Refresh cache
  down-force cache refresh
`,
}

func init() {
	rootCmd.AddCommand(cacheCmd)
}
