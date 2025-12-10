/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	validateLax bool
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate <config-file>",
	Short: "Validate an evidence.yaml configuration file",
	Long: `Validate an evidence.yaml configuration file against the JSON schema.

By default, strict validation is performed which includes:
- JSON Schema validation
- Duplicate user agent name detection
- Directory name validity check for UA names
- Required field checks

Use --lax for lenient validation (schema only).

Examples:
  # Strict validation (default)
  down-force validate evidence.yaml

  # Lenient validation (schema only)
  down-force validate evidence.yaml --lax
`,
	Args: cobra.ExactArgs(1),
	Run:  runValidate,
}

func init() {
	rootCmd.AddCommand(validateCmd)

	validateCmd.Flags().BoolVar(&validateLax, "lax", false, "Lenient validation (schema only, skip strict checks)")
}

func runValidate(cmd *cobra.Command, args []string) {
	configPath := args[0]

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("❌ Config file not found: %s", configPath)
	}

	// Find schema file
	schemaPath, err := findSchemaPath()
	if err != nil {
		log.Fatalf("❌ Failed to find schema: %v", err)
	}

	// Validate
	strict := !validateLax
	result, err := config.ValidateConfigFromFile(configPath, schemaPath, strict)
	if err != nil {
		log.Fatalf("❌ Validation failed: %v", err)
	}

	// Report results
	if result.Valid {
		mode := "strict"
		if validateLax {
			mode = "lax"
		}
		log.Infof("✅ Validation passed (%s mode): %s", mode, configPath)
	} else {
		log.Errorf("❌ Validation failed: %d error(s) found", len(result.Errors))
		fmt.Println()

		for i, verr := range result.Errors {
			path := verr.Path
			if path == "" {
				path = "(root)"
			}
			fmt.Printf("  %d. %s\n", i+1, verr.Message)
			fmt.Printf("     Path: %s\n", path)
			if verr.Value != nil {
				fmt.Printf("     Value: %v\n", verr.Value)
			}
			fmt.Println()
		}

		os.Exit(1)
	}
}

// findSchemaPath locates the JSON schema file
func findSchemaPath() (string, error) {
	// Try relative paths first
	candidates := []string{
		"schema/evidence.schema.json",
		"../schema/evidence.schema.json",
		"../../schema/evidence.schema.json",
	}

	// Get executable path and try relative to it
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		candidates = append(candidates,
			filepath.Join(execDir, "schema", "evidence.schema.json"),
			filepath.Join(execDir, "..", "schema", "evidence.schema.json"),
		)
	}

	for _, path := range candidates {
		absPath, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		if _, err := os.Stat(absPath); err == nil {
			return absPath, nil
		}
	}

	return "", fmt.Errorf("schema file not found, searched: %v", candidates)
}
