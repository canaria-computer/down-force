/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

// showCmd represents the show command
var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show cached access information",
	Long: `Display the currently cached access information including:
- Source IP addresses (IPv4 and IPv6)
- Geographic location
- ISP and ASN information
- Cache timestamp and expiration

Example:
  down-force cache show
`,
	Run: runCacheShow,
}

func init() {
	cacheCmd.AddCommand(showCmd)
}

func runCacheShow(cmd *cobra.Command, args []string) {
	cachePath := utils.GetCachePath()
	
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Info("No cache found. Run evidence collection to create cache.")
			return
		}
		log.Fatalf("Failed to read cache: %v", err)
	}

	var cached utils.CachedAccessInfo
	if err := json.Unmarshal(data, &cached); err != nil {
		log.Fatalf("Failed to parse cache: %v", err)
	}

	fmt.Println("📊 Cached Access Information")
	fmt.Println("=" + string(make([]byte, 50)))
	fmt.Printf("IPv4 Address:  %s\n", cached.Data.FromIPv4)
	if cached.Data.FromIPv6 != "" {
		fmt.Printf("IPv6 Address:  %s\n", cached.Data.FromIPv6)
	}
	fmt.Printf("Country:       %s\n", cached.Data.Country)
	if cached.Data.City != "" {
		fmt.Printf("City:          %s\n", cached.Data.City)
	}
	fmt.Printf("Location:      %s\n", cached.Data.Location)
	fmt.Printf("ISP:           %s\n", cached.Data.ISP)
	fmt.Printf("ASN:           %s\n", cached.Data.ASN)
	fmt.Println()
	fmt.Printf("Cached At:     %s\n", cached.CachedAt.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("Expires At:    %s\n", cached.ExpiresAt.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("Cache Key:     %s\n", cached.CacheKey)
}
