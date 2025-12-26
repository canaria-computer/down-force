package cmd

import (
	"fmt"
	"os"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var configValidateCmd = &cobra.Command{
	Use:   "validate [config-file]",
	Short: "Validate configuration file",
	Long:  `Validate configuration file syntax and values. If no file is specified, validates ~/.config/down-force/config.yaml.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runConfigValidate,
}

func init() {
	configCmd.AddCommand(configValidateCmd)
}

func runConfigValidate(cmd *cobra.Command, args []string) error {
	configPath := ""
	if len(args) > 0 {
		configPath = args[0]
	} else {
		var err error
		configPath, err = appconfig.GetDefaultConfigPath()
		if err != nil {
			return fmt.Errorf("failed to get config path: %w", err)
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file does not exist: %s", configPath)
	}

	log.Info("Validating configuration file", "path", configPath)

	cfg, err := appconfig.LoadConfig(configPath)
	if err != nil {
		log.Error("Failed to load config file", "error", err)
		return err
	}

	errs := appconfig.ValidateConfig(cfg)
	if len(errs) > 0 {
		log.Error("Configuration validation failed", "count", len(errs))
		for _, e := range errs {
			log.Error("Validation error", "error", e)
		}
		return fmt.Errorf("configuration validation failed (%d errors)", len(errs))
	}

	log.Info("✓ Configuration file is valid", "path", configPath)
	return nil
}
