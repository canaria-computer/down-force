package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	showFormat string
)

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration values",
	Long:  `Display currently effective configuration values. Shows final values after applying priority (CLI > env > file > default).`,
	RunE:  runConfigShow,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configShowCmd.Flags().StringVarP(&showFormat, "format", "f", "table", "Output format (yaml, json, table)")
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	switch strings.ToLower(showFormat) {
	case "json", "j":
		return showConfigJSON()
	case "yaml", "y":
		return showConfigYAML()
	case "table", "t":
		return showConfigTable()
	default:
		return fmt.Errorf("unknown format: %s (available: yaml, json, table)", showFormat)
	}
}

func showConfigJSON() error {
	cfg := appconfig.GetConfig()
	cfg = maskSensitiveData(cfg)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("JSON output failed: %w", err)
	}
	return nil
}

func showConfigYAML() error {
	cfg := appconfig.GetConfig()
	cfg = maskSensitiveData(cfg)
	encoder := yaml.NewEncoder(os.Stdout)
	encoder.SetIndent(2)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("YAML output failed: %w", err)
	}
	return nil
}

func showConfigTable() error {
	values := appconfig.GetAllConfigValues()

	sort.Slice(values, func(i, j int) bool {
		return values[i].Key < values[j].Key
	})

	maxKeyLen := 0
	maxValLen := 0
	for _, v := range values {
		if len(v.Key) > maxKeyLen {
			maxKeyLen = len(v.Key)
		}
		valStr := fmt.Sprintf("%v", v.Value)
		if strings.Contains(strings.ToLower(v.Key), "uri") {
			valStr = maskURI(valStr)
		} else if shouldMask(v.Key) {
			valStr = "********"
		}
		if len(valStr) > maxValLen {
			maxValLen = len(valStr)
		}
	}

	headerFmt := fmt.Sprintf("%%-%ds  %%-%ds  %%s\n", maxKeyLen, maxValLen)
	rowFmt := fmt.Sprintf("%%-%ds  %%-%ds  %%s\n", maxKeyLen, maxValLen)

	fmt.Printf(headerFmt, "KEY", "VALUE", "SOURCE")
	fmt.Println(strings.Repeat("-", maxKeyLen+maxValLen+20))

	for _, v := range values {
		valStr := fmt.Sprintf("%v", v.Value)
		if strings.Contains(strings.ToLower(v.Key), "uri") {
			valStr = maskURI(valStr)
		} else if shouldMask(v.Key) {
			valStr = "********"
		}

		fmt.Printf(rowFmt, v.Key, valStr, v.Source)
	}

	return nil
}

func maskSensitiveData(cfg *appconfig.AppConfig) *appconfig.AppConfig {
	masked := *cfg

	if strings.Contains(masked.Email.IMAP.URI, "://") {
		masked.Email.IMAP.URI = maskURI(masked.Email.IMAP.URI)
	}
	if strings.Contains(masked.Email.SMTP.URI, "://") {
		masked.Email.SMTP.URI = maskURI(masked.Email.SMTP.URI)
	}
	if strings.Contains(masked.Network.ProxyURL, "://") {
		masked.Network.ProxyURL = maskURI(masked.Network.ProxyURL)
	}

	return &masked
}

func maskURI(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return uri
	}

	if u.User == nil {
		return uri
	}

	password, hasPassword := u.User.Password()
	if !hasPassword || password == "" {
		return uri
	}

	username := u.User.Username()
	if username == "" {
		return uri
	}

	userInfo := username + ":" + password
	maskedUserInfo := username + ":********"

	return strings.Replace(uri, userInfo, maskedUserInfo, 1)
}

func shouldMask(key string) bool {
	lowerKey := strings.ToLower(key)
	return strings.Contains(lowerKey, "password") ||
		strings.Contains(lowerKey, "secret") ||
		strings.Contains(lowerKey, "token")
}
