/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/spf13/cobra"
)

// RegisterAllCompletions registers all flag completion functions for the CLI.
// Call this after all commands are initialized.
func RegisterAllCompletions() {
	// email --report: complete with report-* directories
	_ = emailCmd.RegisterFlagCompletionFunc("report", completeReportDirectories)

	// devices --name: complete with device names
	_ = devicesCmd.RegisterFlagCompletionFunc("name", completeDeviceNames)

	// lite --config: complete with yaml files
	_ = liteCmd.RegisterFlagCompletionFunc("config", completeYAMLFiles)

	// root --config-file: complete with yaml files
	_ = rootCmd.RegisterFlagCompletionFunc("config-file", completeConfigFiles)
}

// completeReportDirectories provides completion for report directories
func completeReportDirectories(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	entries, err := os.ReadDir(cwd)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var completions []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "report-") {
			name := entry.Name()
			if strings.HasPrefix(name, toComplete) {
				completions = append(completions, name)
			}
		}
	}

	// Sort by name (newest first by timestamp convention)
	sort.Sort(sort.Reverse(sort.StringSlice(completions)))

	return completions, cobra.ShellCompDirectiveNoFileComp
}

// completeDeviceNames provides completion for device names
func completeDeviceNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	allDevices := config.GetAllPresetDevices()

	var completions []string
	toCompleteLower := strings.ToLower(toComplete)

	for name, device := range allDevices {
		nameLower := strings.ToLower(name)
		titleLower := strings.ToLower(device.Title)

		if strings.HasPrefix(nameLower, toCompleteLower) ||
			strings.HasPrefix(titleLower, toCompleteLower) ||
			strings.Contains(nameLower, toCompleteLower) ||
			strings.Contains(titleLower, toCompleteLower) {
			// Use device title as completion value
			completions = append(completions, device.Title)
		}
	}

	sort.Strings(completions)

	// Remove duplicates
	completions = uniqueStrings(completions)

	return completions, cobra.ShellCompDirectiveNoFileComp
}

// completeYAMLFiles provides completion for YAML config files
func completeYAMLFiles(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var completions []string

	// Match yaml/yml files
	patterns := []string{"*.yaml", "*.yml"}
	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(cwd, pattern))
		if err != nil {
			continue
		}
		for _, match := range matches {
			base := filepath.Base(match)
			if strings.HasPrefix(base, toComplete) || toComplete == "" {
				completions = append(completions, base)
			}
		}
	}

	// Also check subdirectories for evidence.yaml
	entries, _ := os.ReadDir(cwd)
	for _, entry := range entries {
		if entry.IsDir() {
			subPath := filepath.Join(cwd, entry.Name(), "evidence.yaml")
			if _, err := os.Stat(subPath); err == nil {
				relPath := filepath.Join(entry.Name(), "evidence.yaml")
				if strings.HasPrefix(relPath, toComplete) || toComplete == "" {
					completions = append(completions, relPath)
				}
			}
		}
	}

	sort.Strings(completions)

	return completions, cobra.ShellCompDirectiveDefault
}

// completeConfigFiles provides completion for application config files
func completeConfigFiles(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var completions []string

	// Add default config location
	homeDir, err := os.UserHomeDir()
	if err == nil {
		defaultPath := filepath.Join(homeDir, ".config", "down-force", "config.yaml")
		if _, err := os.Stat(defaultPath); err == nil {
			completions = append(completions, defaultPath)
		}
	}

	// Also complete local yaml files
	localCompletions, _ := completeYAMLFiles(cmd, args, toComplete)
	completions = append(completions, localCompletions...)

	return completions, cobra.ShellCompDirectiveDefault
}

// uniqueStrings removes duplicate strings from a sorted slice
func uniqueStrings(s []string) []string {
	if len(s) == 0 {
		return s
	}

	result := make([]string, 0, len(s))
	prev := ""
	for _, str := range s {
		if str != prev {
			result = append(result, str)
			prev = str
		}
	}
	return result
}

// SMTPSecureValues returns valid values for SMTP secure mode
var SMTPSecureValues = []string{"ssl", "tls", "starttls", "none"}

// SMTPAuthTypes returns valid values for SMTP authentication type
var SMTPAuthTypes = []string{"AUTO", "PLAIN", "LOGIN", "CRAM-MD5"}

// IMAPSecureValues returns valid values for IMAP secure mode
var IMAPSecureValues = []string{"ssl", "tls", "starttls", "none"}

// completeEvidenceYAMLArg provides completion for evidence.yaml positional argument
func completeEvidenceYAMLArg(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) >= 1 {
		// Only complete first argument
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return completeYAMLFiles(cmd, args, toComplete)
}

// completeEMLFileArg provides completion for .eml file positional argument
func completeEMLFileArg(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) >= 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var completions []string

	// Match .eml files in current directory
	matches, err := filepath.Glob(filepath.Join(cwd, "*.eml"))
	if err == nil {
		for _, match := range matches {
			base := filepath.Base(match)
			if strings.HasPrefix(base, toComplete) || toComplete == "" {
				completions = append(completions, base)
			}
		}
	}

	// Also check in report-* directories
	entries, _ := os.ReadDir(cwd)
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "report-") {
			emlMatches, _ := filepath.Glob(filepath.Join(cwd, entry.Name(), "*.eml"))
			for _, match := range emlMatches {
				relPath, _ := filepath.Rel(cwd, match)
				if strings.HasPrefix(relPath, toComplete) || toComplete == "" {
					completions = append(completions, relPath)
				}
			}
		}
	}

	sort.Strings(completions)

	return completions, cobra.ShellCompDirectiveDefault
}
