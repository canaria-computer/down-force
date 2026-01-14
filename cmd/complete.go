/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	completeDryRun bool
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:   "complete <config-file>",
	Short: "Auto-complete user agent strings in evidence.yaml",
	Long: `Auto-complete missing user agent strings in an evidence.yaml file.

When a user agent entry uses a builtin name (e.g., "Desktop_Chrome") but doesn't
specify a user_agent_string, this command fills in the builtin UA string and
viewport dimensions.

This ensures idempotency - the config file will contain the exact UA strings
that will be used during evidence collection.

Examples:
  # Complete missing UA strings in place
  down-force complete evidence.yaml

  # Preview changes without modifying the file
  down-force complete evidence.yaml --dry-run
`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeEvidenceYAMLArg,
	Run:               runComplete,
}

func init() {
	rootCmd.AddCommand(completeCmd)

	completeCmd.Flags().BoolVar(&completeDryRun, "dry-run", false, "Preview changes without modifying the file")
}

func runComplete(cmd *cobra.Command, args []string) {
	configPath := args[0]

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("❌ Config file not found: %s", configPath)
	}

	cfg, modified, err := config.LoadAndCompleteConfig(configPath)
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	if !modified {
		log.Infof("✅ No changes needed: all user agents are already complete")
		return
	}

	fmt.Println("📝 Changes to be applied:")
	fmt.Println()

	for _, ua := range cfg.UserAgents {
		builtin := config.GetBuiltinUserAgent(ua.Name)
		if builtin != nil && ua.UserAgentString == builtin.Name {
			fmt.Printf("  • %s\n", ua.Name)
			fmt.Printf("    UA: %s...\n", truncateString(ua.UserAgentString, 60))
			fmt.Printf("    Viewport (Horiz): %dx%d\n", ua.Screen.Horizontal.Width, ua.Screen.Horizontal.Height)
			fmt.Printf("    Viewport (Vert):  %dx%d\n", ua.Screen.Vertical.Width, ua.Screen.Vertical.Height)
			fmt.Println()
		}
	}

	if completeDryRun {
		log.Info("🔍 Dry run - no changes written")
		return
	}

	if err := config.SaveConfig(configPath, cfg); err != nil {
		log.Fatalf("❌ Failed to save config: %v", err)
	}

	log.Infof("✅ Updated %s with complete user agent strings", configPath)
}
