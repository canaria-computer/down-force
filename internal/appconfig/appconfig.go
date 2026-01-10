/*
Copyright © 2025 canaria-computer
*/
package appconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	env "github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
)

const (
	EnvPrefix        = "DOWNFORCE_"
	DefaultConfigDir = ".config/down-force"
	ConfigFileName   = "config.yaml"
)

type AppConfig struct {
	Browser  BrowserConfig  `koanf:"browser"`
	Network  NetworkConfig  `koanf:"network"`
	Output   OutputConfig   `koanf:"output"`
	Reporter ReporterConfig `koanf:"reporter"`
	Email    EmailConfig    `koanf:"email"`
}

type BrowserConfig struct {
	Headless          bool `koanf:"headless"`
	PageLoadTimeout   int  `koanf:"page_load_timeout"`
	IdleTimeout       int  `koanf:"idle_timeout"`
	MaxRedirects      int  `koanf:"max_redirects"`
	DisableImages     bool `koanf:"disable_images"`
	DisableJavaScript bool `koanf:"disable_javascript"`
}

type NetworkConfig struct {
	Timeout  int       `koanf:"timeout"`
	Retry    int       `koanf:"retry"`
	ProxyURL string    `koanf:"proxy_url"`
	DNS      DNSConfig `koanf:"dns"`
}

type DNSConfig struct {
	EnableDoH bool     `koanf:"enable_doh"`
	Providers []string `koanf:"providers"`
}

type OutputConfig struct {
	DefaultDirectory  string       `koanf:"default_directory"`
	ScreenshotQuality int          `koanf:"screenshot_quality"`
	SaveHTML          bool         `koanf:"save_html"`
	SaveHAR           bool         `koanf:"save_har"`
	Report            ReportConfig `koanf:"report"`
}

type ReportConfig struct {
	DefangURLs bool `koanf:"defang_urls"`
}

type ReporterConfig struct {
	Organization OrganizationConfig `koanf:"organization"`
	Contact      ContactConfig      `koanf:"contact"`
	Consent      ConsentConfig      `koanf:"consent"`
}

type OrganizationConfig struct {
	Name   string `koanf:"name"`
	Domain string `koanf:"domain"`
	Email  string `koanf:"email"`
}

type ContactConfig struct {
	Name  string `koanf:"name"`
	Email string `koanf:"email"`
	Phone string `koanf:"phone"`
}

type ConsentConfig struct {
	Disclosure             bool `koanf:"disclosure"`
	ShareWithThirdParties  bool `koanf:"share_with_third_parties"`
	IdentityToThirdParties bool `koanf:"identity_to_third_parties"`
	ShareWithSiteOwner     bool `koanf:"share_with_site_owner"`
	IdentityToSiteOwner    bool `koanf:"identity_to_site_owner"`
}

type EmailConfig struct {
	From     string         `koanf:"from"`      // From email address (supports placeholders: {report_id}, {timestamp}, {date}, {time})
	ReplyTo  string         `koanf:"reply_to"`  // Reply-To email address (supports placeholders)
	IMAP     IMAPConfig     `koanf:"imap"`
	SMTP     SMTPConfig     `koanf:"smtp"`
	MimeType string         `koanf:"mime_type"`
	Security SecurityConfig `koanf:"security"`
}

type IMAPConfig struct {
	URI         string `koanf:"uri"`
	Secure      string `koanf:"secure"`
	DraftFolder string `koanf:"draft_folder"`
	Timeout     int    `koanf:"timeout"` // Connection timeout in seconds (default: 30)
}

type SMTPConfig struct {
	URI    string `koanf:"uri"`
	Secure string `koanf:"secure"`
}

// SecurityConfig contains security-related options for email operations
type SecurityConfig struct {
	// IgnoreTLSErrors allows SMTP/IMAP connections to proceed even if TLS verification fails.
	// WARNING: This disables certificate validation and should only be used for testing with
	// self-signed certificates or in development environments. Do NOT use in production.
	// Default: false (TLS verification is enforced)
	IgnoreTLSErrors bool `koanf:"ignore_tls_errors"`

	// AllowUnsafeHTML permits the embedding of potentially unsafe HTML in Markdown-generated emails.
	// WARNING: When enabled, user-supplied or untrusted HTML content may be embedded without sanitization,
	// potentially leading to XSS attacks or malicious content injection. Only enable if you trust the source
	// of the HTML content. Default: false (unsafe HTML is sanitized/escaped)
	AllowUnsafeHTML bool `koanf:"allow_unsafe_html"`
}

var globalConfig *AppConfig
var globalKoanf *koanf.Koanf

func DefaultConfig() *AppConfig {
	return &AppConfig{
		Browser: BrowserConfig{
			Headless:          true,
			PageLoadTimeout:   120,
			IdleTimeout:       10,
			MaxRedirects:      20,
			DisableImages:     false,
			DisableJavaScript: false,
			// Viewport defaults removed
		},
		Network: NetworkConfig{
			Timeout:  30,
			Retry:    2,
			ProxyURL: "",
			DNS: DNSConfig{
				EnableDoH: true,
				Providers: []string{"quad9", "cloudflare", "google"},
			},
		},
		Output: OutputConfig{
			DefaultDirectory:  "./reports",
			ScreenshotQuality: 90,
			SaveHTML:          true,
			SaveHAR:           true,
			Report: ReportConfig{
				DefangURLs: true,
			},
		},
		Reporter: ReporterConfig{
			// All defaults removed
		},
		Email: EmailConfig{
			IMAP: IMAPConfig{
				DraftFolder: "INBOX.Drafts", // Kept as requested
				Timeout:     30,              // Default timeout: 30 seconds
			},
			SMTP: SMTPConfig{
				// Defaults removed
			},
			MimeType: "text/plain",
			Security: SecurityConfig{
				IgnoreTLSErrors: false, // TLS verification enforced by default
				AllowUnsafeHTML: false, // HTML sanitization enforced by default
			},
		},
	}
}

func GetDefaultConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	return filepath.Join(homeDir, DefaultConfigDir, ConfigFileName), nil
}

func LoadConfig(configPath string) (*AppConfig, error) {
	k := koanf.New(".")

	defaults := DefaultConfig()
	if err := k.Load(structs.Provider(defaults, "koanf"), nil); err != nil {
		return nil, fmt.Errorf("failed to load default config: %w", err)
	}

	if configPath == "" {
		var err error
		configPath, err = GetDefaultConfigPath()
		if err != nil {
			return nil, err
		}
	}

	if _, err := os.Stat(configPath); err == nil {
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("failed to load config file %s: %w", configPath, err)
		}
	}

	envProvider := env.Provider(".", env.Opt{
		Prefix: EnvPrefix,
		TransformFunc: func(key, value string) (string, interface{}) {
			key = strings.ToLower(strings.TrimPrefix(key, EnvPrefix))
			key = strings.ReplaceAll(key, "_", ".")

			aliasMap := map[string]string{
				"reporter.org":         "reporter.organization.name",
				"reporter.org.domain":  "reporter.organization.domain",
				"reporter.org.email":   "reporter.organization.email",
				"reporter.email":       "reporter.contact.email",
				"reporter.name":        "reporter.contact.name",
				"reporter.phone":       "reporter.contact.phone",
				"downforce.proxy.url":  "network.proxy.url",
				"downforce.output.dir": "output.default.directory",
			}

			if mappedKey, exists := aliasMap[key]; exists {
				key = mappedKey
			}

			return key, value
		},
	})
	if err := k.Load(envProvider, nil); err != nil {
		return nil, fmt.Errorf("failed to load environment variables: %w", err)
	}

	var cfg AppConfig
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	globalConfig = &cfg
	globalKoanf = k
	return &cfg, nil
}

func GetConfig() *AppConfig {
	if globalConfig == nil {
		cfg, err := LoadConfig("")
		if err != nil {
			return DefaultConfig()
		}
		return cfg
	}
	return globalConfig
}

func ValidateConfig(cfg *AppConfig) []error {
	var errs []error

	if cfg.Browser.PageLoadTimeout <= 0 {
		errs = append(errs, fmt.Errorf("browser.page_load_timeout must be positive"))
	}
	if cfg.Browser.IdleTimeout <= 0 {
		errs = append(errs, fmt.Errorf("browser.idle_timeout must be positive"))
	}
	if cfg.Browser.MaxRedirects < 0 {
		errs = append(errs, fmt.Errorf("browser.max_redirects cannot be negative"))
	}

	if cfg.Network.Timeout <= 0 {
		errs = append(errs, fmt.Errorf("network.timeout must be positive"))
	}
	if cfg.Network.Retry < 0 {
		errs = append(errs, fmt.Errorf("network.retry cannot be negative"))
	}

	if cfg.Output.ScreenshotQuality < 1 || cfg.Output.ScreenshotQuality > 100 {
		errs = append(errs, fmt.Errorf("output.screenshot_quality must be between 1 and 100"))
	}

	validSecure := map[string]bool{"None": true, "SSL": true, "STARTTLS": true}
	if !validSecure[cfg.Email.IMAP.Secure] {
		errs = append(errs, fmt.Errorf("email.imap.secure must be one of: None, SSL, STARTTLS"))
	}
	if !validSecure[cfg.Email.SMTP.Secure] {
		errs = append(errs, fmt.Errorf("email.smtp.secure must be one of: None, SSL, STARTTLS"))
	}

	validMimeTypes := map[string]bool{"text/plain": true, "multipart/alternative": true}
	if !validMimeTypes[cfg.Email.MimeType] {
		errs = append(errs, fmt.Errorf("email.mime-type must be one of: text/plain, multipart/alternative"))
	}

	// Warn about security options in production
	if cfg.Email.Security.IgnoreTLSErrors {
		errs = append(errs, fmt.Errorf("SECURITY WARNING: email.security.ignore_tls_errors is enabled - TLS verification is disabled"))
	}
	if cfg.Email.Security.AllowUnsafeHTML {
		errs = append(errs, fmt.Errorf("SECURITY WARNING: email.security.allow_unsafe_html is enabled - unsafe HTML will be embedded without sanitization (untrusted content at risk)"))
	}

	return errs
}

func GetConfigSource(key string) string {
	if globalKoanf == nil {
		return "default"
	}

	envKey := EnvPrefix + strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
	if os.Getenv(envKey) != "" {
		return "env"
	}

	configPath, _ := GetDefaultConfigPath()
	if _, err := os.Stat(configPath); err == nil {
		k := koanf.New(".")
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err == nil {
			if k.Exists(key) {
				return "file"
			}
		}
	}

	return "default"
}

type ConfigValue struct {
	Key    string
	Value  interface{}
	Source string
}

func GetAllConfigValues() []ConfigValue {
	cfg := GetConfig()
	k := globalKoanf
	if k == nil {
		k = koanf.New(".")
		_ = k.Load(structs.Provider(cfg, "koanf"), nil)
	}

	allKeys := k.All()
	var values []ConfigValue

	flattenMap("", allKeys, &values)
	return values
}

func flattenMap(prefix string, m map[string]interface{}, values *[]ConfigValue) {
	for key, val := range m {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		switch v := val.(type) {
		case map[string]interface{}:
			flattenMap(fullKey, v, values)
		default:
			*values = append(*values, ConfigValue{
				Key:    fullKey,
				Value:  v,
				Source: GetConfigSource(fullKey),
			})
		}
	}
}

func FormatDuration(seconds int) string {
	d := time.Duration(seconds) * time.Second
	return d.String()
}
