package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	forceOverwrite bool
)

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Generate default configuration file",
	Long:  `Generate default configuration file at ~/.config/down-force/config.yaml. Requires --force-overwrite flag to overwrite existing file.`,
	RunE:  runConfigInit,
}

func init() {
	configCmd.AddCommand(configInitCmd)
	configInitCmd.Flags().BoolVar(&forceOverwrite, "force-overwrite", false, "Force overwrite existing configuration file")
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	configPath, err := appconfig.GetDefaultConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	if _, err := os.Stat(configPath); err == nil {
		if !forceOverwrite {
			return fmt.Errorf("config file already exists: %s\nUse --force-overwrite flag to overwrite existing file", configPath)
		}
		log.Warn("Overwriting existing configuration file", "path", configPath)
	}

	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(configPath, []byte(appconfig.ConfigTemplate), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	log.Info("✓ Configuration file created", "path", configPath)
	return nil
}
