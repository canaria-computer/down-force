/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	initInteractive bool
	initMinimal     bool
	initStdout      bool
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init [filename]",
	Short: "Generate an evidence.yaml template file",
	Long: `Generate an evidence.yaml template file for phishing evidence collection.

The generated file contains:
- Target information (phishing URL, brand, legitimate domain)
- Device profiles for browser testing (auto-configures User-Agent, screen, capabilities)
- Optional notes section

Device profiles are preset configurations that automatically fill in browser details.
Use 'down-force devices' to view all available device profiles.

Examples:
  # Generate default template as evidence.yaml
  down-force init

  # Generate template with custom filename
  down-force init mycase.yaml

  # Interactive mode - prompts for device selection
  down-force init --interactive

  # Minimal template (single device: Google Pixel 7 Pro)
  down-force init --minimal

  # Output to stdout instead of file
  down-force init --stdout

Preset device profiles automatically configure:
  - User-Agent strings
  - Screen resolutions (vertical/horizontal)
  - Device capabilities (touch, mobile, etc.)
  - Accept-Language headers

Run 'down-force devices' to see all available profiles.`,
	Args: cobra.MaximumNArgs(1),
	Run:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().BoolVarP(&initInteractive, "interactive", "i", false, "Interactive mode - prompts for device selection")
	initCmd.Flags().BoolVarP(&initMinimal, "minimal", "m", false, "Generate minimal template (single device: Google Pixel 7 Pro)")
	initCmd.Flags().BoolVarP(&initStdout, "stdout", "s", false, "Output to stdout instead of file")
}

func runInit(cmd *cobra.Command, args []string) {
	// Determine output filename
	filename := "evidence.yaml"
	if len(args) > 0 {
		filename = args[0]
	}

	// Ensure .yaml extension
	if !strings.HasSuffix(filename, ".yaml") && !strings.HasSuffix(filename, ".yml") {
		filename += ".yaml"
	}

	var template string

	if initInteractive {
		// Interactive mode with huh
		opts, err := runInteractiveForm()
		if err != nil {
			if err == huh.ErrUserAborted {
				log.Info("Operation cancelled by user")
				return
			}
			log.Fatalf("Interactive mode failed: %v", err)
		}
		template = config.GenerateTemplate(opts)
	} else {
		// Non-interactive mode
		opts := config.DefaultTemplateOptions()
		opts.Minimal = initMinimal
		template = config.GenerateTemplate(opts)
	}

	// Output
	if initStdout {
		fmt.Print(template)
		return
	}

	// Check if file already exists
	if _, err := os.Stat(filename); err == nil {
		overwrite := false
		confirmForm := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title(fmt.Sprintf("File %s already exists", filename)).
					Description("Do you want to overwrite it?").
					Affirmative("Yes, overwrite").
					Negative("No, cancel").
					Value(&overwrite),
			),
		).WithTheme(huh.ThemeDracula())

		if err := confirmForm.Run(); err != nil || !overwrite {
			log.Info("Operation cancelled")
			return
		}
	}

	// Write to file
	if err := os.WriteFile(filename, []byte(template), config.FilePermissions); err != nil {
		log.Fatalf("Failed to write file: %v", err)
	}

	absPath, _ := filepath.Abs(filename)
	log.Infof("Created %s", absPath)
	log.Info("Next steps:")
	log.Infof("  1. Edit %s with your target information", filename)
	log.Infof("  2. Validate: down-force validate %s", filename)
	log.Infof("  3. Run: down-force lite -c %s", filename)
}

func runInteractiveForm() (config.TemplateOptions, error) {
	opts := config.TemplateOptions{
		IncludeComments: true,
	}

	// Get builtin device names sorted
	deviceNames := config.GetBuiltinUserAgentNames()
	sort.Strings(deviceNames)

	// Build device options for multi-select
	deviceOptions := make([]huh.Option[string], len(deviceNames))
	for i, name := range deviceNames {
		ua := config.GetBuiltinUserAgent(name)

		// Add device type indicator
		var typeIndicator string
		if ua.Mobile {
			typeIndicator = "(Mobile)"
		} else {
			typeIndicator = "(Desktop)"
		}

		// Add default indicator
		defaultMark := ""
		if ua.DefaultEnabled {
			defaultMark = " [default]"
		}

		label := fmt.Sprintf("%s %s%s", name, typeIndicator, defaultMark)
		deviceOptions[i] = huh.NewOption(label, name)
	}

	// Default to opt-out devices
	selectedDevices := config.GetDefaultUserAgentNames()

	// Form: Target Information
	form := huh.NewForm(
		// Page 1: Welcome & Target URL
		huh.NewGroup(
			huh.NewNote().
				Title("down-force init").
				Description("Create an evidence.yaml configuration file for phishing investigation.\n\n"+
					"This wizard will guide you through setting up:\n"+
					"  - Target phishing site information\n"+
					"  - Device profiles for testing (auto-configured)\n"+
					"  - Optional notes\n\n"+
					"Tip: Use 'down-force devices' to view all available device profiles."),

			huh.NewInput().
				Title("Phishing URL").
				Description("Enter the URL of the phishing site to investigate").
				Placeholder("https://suspicious-site.example.com/login").
				Value(&opts.URL).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("URL is required")
					}
					if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
						return fmt.Errorf("URL must start with http:// or https://")
					}
					return nil
				}),
		).Title("Target Information"),

		// Page 2: Brand Information
		huh.NewGroup(
			huh.NewInput().
				Title("Impersonated Brand").
				Description("What company or service is being impersonated?").
				Placeholder("Example Bank").
				Value(&opts.Brand).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("brand name is required")
					}
					return nil
				}),

			huh.NewInput().
				Title("Legitimate Domain").
				Description("The official domain name of the impersonated brand").
				Placeholder("example-bank.com").
				Value(&opts.LegitimateDomain).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("legitimate domain is required")
					}
					return nil
				}),

			huh.NewInput().
				Title("Legitimate URL (optional)").
				Description("The official login or relevant page URL").
				Placeholder("https://example-bank.com/login").
				Value(&opts.LegitimateURL),
		).Title("Legitimate Site"),

		// Page 3: Device Profiles
		huh.NewGroup(
			huh.NewNote().
				Title("Device Profiles").
				Description("Select device profiles for evidence collection.\n\n"+
					"[default] = Selected by default\n"+
					"(Mobile)/(Desktop) = Device type\n\n"+
					"Configuration (User-Agent, screen, capabilities) is auto-filled on first run.\n"+
					"Use [Space] to toggle, [Enter] to confirm."),

			huh.NewMultiSelect[string]().
				Title("Select Device Profiles").
				Options(deviceOptions...).
				Value(&selectedDevices).
				Validate(func(selected []string) error {
					if len(selected) == 0 {
						return fmt.Errorf("at least one device profile is required")
					}
					return nil
				}),
		).Title("Device Profiles"),

		// Page 4: Optional Settings
		huh.NewGroup(
			huh.NewInput().
				Title("Report ID (optional)").
				Description("An existing case ID for tracking (leave empty to auto-generate)").
				Placeholder("CASE-2024-001").
				Value(&opts.ReportID),

			huh.NewText().
				Title("Notes (optional)").
				Description("Additional information about this phishing case").
				Placeholder("Enter any relevant notes here...\n\nExample:\n- Reported by: user@example.com\n- First seen: 2024-12-10").
				CharLimit(1000).
				Value(&opts.Notes),
		).Title("Additional Information"),
	).WithTheme(huh.ThemeDracula())

	err := form.Run()
	if err != nil {
		return opts, err
	}

	opts.UserAgents = selectedDevices
	return opts, nil
}
