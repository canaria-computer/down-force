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
- User agent profiles for browser testing
- Optional notes section

Examples:
  # Generate default template as evidence.yaml
  down-force init

  # Generate template with custom filename
  down-force init mycase.yaml

  # Interactive mode - prompts for values
  down-force init --interactive

  # Minimal template (single User Agent)
  down-force init --minimal

  # Output to stdout instead of file
  down-force init --stdout

Available builtin User Agent profiles:
` + formatBuiltinUAList(),
	Args: cobra.MaximumNArgs(1),
	Run:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().BoolVarP(&initInteractive, "interactive", "i", false, "Interactive mode - prompts for values")
	initCmd.Flags().BoolVarP(&initMinimal, "minimal", "m", false, "Generate minimal template (single UA)")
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
					Title(fmt.Sprintf("⚠️  File %s already exists", filename)).
					Description("Do you want to overwrite it?").
					Affirmative("✅ Yes, overwrite").
					Negative("❌ No, cancel").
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
	log.Infof("✅ Created %s", absPath)
	log.Info("📋 Next steps:")
	log.Infof("   1. Edit %s with your target information", filename)
	log.Infof("   2. Validate: down-force validate %s", filename)
	log.Infof("   3. Run: `down-force lite -c %s` or `down-force lite run`", filename)
}

func runInteractiveForm() (config.TemplateOptions, error) {
	opts := config.TemplateOptions{
		IncludeComments: true,
	}

	// Get builtin UA names sorted by category
	uaNames := config.GetBuiltinUserAgentNames()
	sort.Slice(uaNames, func(i, j int) bool {
		// Sort: Desktop first, then Mobile, then WebView
		ua1 := config.GetBuiltinUserAgent(uaNames[i])
		ua2 := config.GetBuiltinUserAgent(uaNames[j])

		// Desktop before Mobile
		if !ua1.Mobile && ua2.Mobile {
			return true
		}
		if ua1.Mobile && !ua2.Mobile {
			return false
		}
		// Alphabetical within category
		return uaNames[i] < uaNames[j]
	})

	// Build UA options for multi-select with emoji indicators
	uaOptions := make([]huh.Option[string], len(uaNames))
	for i, name := range uaNames {
		ua := config.GetBuiltinUserAgent(name)

		// Build label with emoji
		var emoji string
		if strings.Contains(name, "Webview") || strings.Contains(name, "LINE") {
			emoji = "📱" // WebView
		} else if ua.Mobile {
			emoji = "📲" // Mobile
		} else {
			emoji = "🖥️" // Desktop
		}

		// Add default indicator
		defaultMark := ""
		if ua.DefaultEnabled {
			defaultMark = " ⭐"
		}

		width := ua.Screen.Horizontal.Width
		height := ua.Screen.Horizontal.Height
		if ua.Mobile {
			width = ua.Screen.Vertical.Width
			height = ua.Screen.Vertical.Height
		}

		label := fmt.Sprintf("%s %s (%dx%d)%s", emoji, name, width, height, defaultMark)
		uaOptions[i] = huh.NewOption(label, name)
	}

	// Default to opt-out UAs selected
	selectedUAs := config.GetDefaultUserAgentNames()

	// Form: Target Information
	form := huh.NewForm(
		// Page 1: Welcome & Target URL
		huh.NewGroup(
			huh.NewNote().
				Title("🎯 down-force init").
				Description("Create an evidence.yaml configuration file for phishing investigation.\n\n"+
					"This wizard will guide you through setting up:\n"+
					"  📍 Target phishing site information\n"+
					"  🏢 Legitimate brand details\n"+
					"  🌐 Browser profiles to test\n"+
					"  📝 Optional notes"),

			huh.NewInput().
				Title("🔗 Phishing URL").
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
		).Title("🎯 Target Information"),

		// Page 2: Brand Information
		huh.NewGroup(
			huh.NewInput().
				Title("🏢 Impersonated Brand").
				Description("What company or service is being impersonated?").
				Placeholder("Example Bank").
				Value(&opts.Brand).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("Brand name is required")
					}
					return nil
				}),

			huh.NewInput().
				Title("🌐 Legitimate Domain").
				Description("The official domain name of the impersonated brand").
				Placeholder("example-bank.com").
				Value(&opts.LegitimateDomain).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("Legitimate domain is required")
					}
					return nil
				}),

			huh.NewInput().
				Title("🔗 Legitimate URL (optional)").
				Description("The official login or relevant page URL").
				Placeholder("https://example-bank.com/login").
				Value(&opts.LegitimateURL),
		).Title("🏢 Legitimate Site"),

		// Page 3: User Agents
		huh.NewGroup(
			huh.NewNote().
				Title("🌐 Browser Profiles").
				Description("Select which browser profiles to use for evidence collection.\n\n"+
					"⭐ = Recommended (selected by default)\n"+
					"🖥️ = Desktop  📲 = Mobile  📱 = WebView/App\n\n"+
					"Use [Space] to toggle, [Enter] to confirm"),

			huh.NewMultiSelect[string]().
				Title("Select User Agents").
				Options(uaOptions...).
				Value(&selectedUAs).
				Validate(func(selected []string) error {
					if len(selected) == 0 {
						return fmt.Errorf("At least one User Agent is required")
					}
					return nil
				}),
		).Title("🌐 Browser Profiles"),

		// Page 4: Optional Settings
		huh.NewGroup(
			huh.NewInput().
				Title("🆔 Report ID (optional)").
				Description("An existing case ID for tracking (leave empty to auto-generate)").
				Placeholder("CASE-2024-001").
				Value(&opts.ReportID),

			huh.NewText().
				Title("📝 Notes (optional)").
				Description("Additional information about this phishing case").
				Placeholder("Enter any relevant notes here...\n\nExample:\n- Reported by: user@example.com\n- First seen: 2024-12-10").
				CharLimit(1000).
				Value(&opts.Notes),
		).Title("📋 Additional Information"),
	).WithTheme(huh.ThemeDracula())

	err := form.Run()
	if err != nil {
		return opts, err
	}

	opts.UserAgents = selectedUAs
	return opts, nil
}

func formatBuiltinUAList() string {
	names := config.GetBuiltinUserAgentNames()
	sort.Strings(names)

	var sb strings.Builder
	for _, name := range names {
		ua := config.GetBuiltinUserAgent(name)
		mobileStr := "Desktop"
		if ua.Mobile {
			mobileStr = "Mobile"
		}
		defaultStr := ""
		if ua.DefaultEnabled {
			defaultStr = " [default]"
		}
		width := ua.Screen.Horizontal.Width
		height := ua.Screen.Horizontal.Height
		if ua.Mobile {
			width = ua.Screen.Vertical.Width
			height = ua.Screen.Vertical.Height
		}
		sb.WriteString(fmt.Sprintf("  - %s (%s, %dx%d)%s\n", name, mobileStr, width, height, defaultStr))
	}
	return sb.String()
}
