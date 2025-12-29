/*
Copyright © 2025 canaria-computer
*/
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

const (
	// FilePermissions defines the permission bits for created files.
	FilePermissions = 0600
	// DirPermissions defines the permission bits for created directories.
	DirPermissions = 0700
)

// EvidenceConfig represents the structure of evidence.yaml.
type EvidenceConfig struct {
	Version    string            `yaml:"version" json:"version"`
	ReportID   string            `yaml:"report_id,omitempty" json:"report_id,omitempty"`
	Target     TargetConfig      `yaml:"target" json:"target"`
	UserAgents []UserAgentConfig `yaml:"user_agents" json:"user_agents"`
	Notes      string            `yaml:"notes,omitempty" json:"notes,omitempty"`
}

// TargetConfig represents target site information
type TargetConfig struct {
	URL              string `yaml:"url" json:"url"`
	Brand            string `yaml:"brand" json:"brand"`
	LegitimateURL    string `yaml:"legitimate_url,omitempty" json:"legitimate_url,omitempty"`
	LegitimateDomain string `yaml:"legitimate_domain" json:"legitimate_domain"`
}

// UserAgentConfig represents a user agent configuration
type UserAgentConfig struct {
	Name            string `yaml:"name" json:"name"`
	UserAgentString string `yaml:"user_agent_string,omitempty" json:"user_agent_string,omitempty"`
	ViewportWidth   int    `yaml:"viewport_width,omitempty" json:"viewport_width,omitempty"`
	ViewportHeight  int    `yaml:"viewport_height,omitempty" json:"viewport_height,omitempty"`
}

// ValidationError represents a single validation error
type ValidationError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
	Value   any    `json:"value,omitempty"`
}

// ValidationResult contains all validation errors
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors"`
}

// AddError adds an error to the validation result
func (vr *ValidationResult) AddError(path, message string, value any) {
	vr.Valid = false
	vr.Errors = append(vr.Errors, ValidationError{
		Path:    path,
		Message: message,
		Value:   value,
	})
}

// LoadConfig loads and parses an evidence.yaml file
func LoadConfig(path string) (*EvidenceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg EvidenceConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &cfg, nil
}

// SaveConfig saves the config back to a YAML file
func SaveConfig(path string, cfg *EvidenceConfig) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add schema reference at the top
	schemaLine := "# yaml-language-server: $schema=https://raw.githubusercontent.com/canaria-computer/down-force/main/schema/evidence.schema.json\n"
	finalData := schemaLine + string(data)

	if err := os.WriteFile(path, []byte(finalData), FilePermissions); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// ValidateConfig validates the config against the JSON schema
func ValidateConfig(cfg *EvidenceConfig, schemaPath string, strict bool) (*ValidationResult, error) {
	result := &ValidationResult{Valid: true, Errors: []ValidationError{}}

	// Convert config to JSON for schema validation
	jsonData, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to convert config to JSON: %w", err)
	}

	// Load and compile schema
	schema, err := jsonschema.Compile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema: %w", err)
	}

	// Validate against schema
	var v interface{}
	if err := json.Unmarshal(jsonData, &v); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if err := schema.Validate(v); err != nil {
		// Extract all validation errors
		if ve, ok := err.(*jsonschema.ValidationError); ok {
			extractSchemaErrors(ve, result)
		} else {
			result.AddError("", err.Error(), nil)
		}
	}

	// Additional strict validations
	if strict {
		validateStrict(cfg, result)
	}

	return result, nil
}

// ValidateConfigFromFile validates a config file
func ValidateConfigFromFile(configPath, schemaPath string, strict bool) (*ValidationResult, error) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		result := &ValidationResult{Valid: false}
		result.AddError("", fmt.Sprintf("Failed to load config: %v", err), nil)
		return result, nil
	}

	return ValidateConfig(cfg, schemaPath, strict)
}

// extractSchemaErrors recursively extracts all schema validation errors
func extractSchemaErrors(ve *jsonschema.ValidationError, result *ValidationResult) {
	if len(ve.Causes) == 0 {
		// Leaf error
		path := ve.InstanceLocation
		message := ve.Message
		if message == "" && ve.KeywordLocation != "" {
			message = fmt.Sprintf("schema violation at %s", ve.KeywordLocation)
		}
		result.AddError(path, message, nil)
	} else {
		// Recurse into causes
		for _, cause := range ve.Causes {
			extractSchemaErrors(cause, result)
		}
	}
}

// validateStrict performs additional strict validations
func validateStrict(cfg *EvidenceConfig, result *ValidationResult) {
	// Check for duplicate UA names
	uaNames := make(map[string]bool)
	for i, ua := range cfg.UserAgents {
		if uaNames[ua.Name] {
			result.AddError(
				fmt.Sprintf("/user_agents/%d/name", i),
				fmt.Sprintf("duplicate user agent name: %s", ua.Name),
				ua.Name,
			)
		}
		uaNames[ua.Name] = true
	}

	// Validate UA names are valid for directory names
	for i, ua := range cfg.UserAgents {
		if !isValidDirectoryName(ua.Name) {
			result.AddError(
				fmt.Sprintf("/user_agents/%d/name", i),
				fmt.Sprintf("invalid user agent name for directory: %s (use only alphanumeric, underscore, hyphen)", ua.Name),
				ua.Name,
			)
		}
	}

	// Check URL format
	if cfg.Target.URL != "" && !strings.HasPrefix(cfg.Target.URL, "http://") && !strings.HasPrefix(cfg.Target.URL, "https://") {
		result.AddError(
			"/target/url",
			"URL must start with http:// or https://",
			cfg.Target.URL,
		)
	}

	// Check required fields are not empty (strict mode)
	if cfg.Target.URL == "" {
		result.AddError("/target/url", "URL is required", nil)
	}
	if cfg.Target.Brand == "" {
		result.AddError("/target/brand", "brand is required", nil)
	}
	if cfg.Target.LegitimateDomain == "" {
		result.AddError("/target/legitimate_domain", "legitimate_domain is required", nil)
	}
	if len(cfg.UserAgents) == 0 {
		result.AddError("/user_agents", "at least one user agent is required", nil)
	}
}

// isValidDirectoryName checks if a string is valid for use as a directory name
func isValidDirectoryName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// CompleteConfig fills in missing UA strings from builtin profiles
// Returns true if any modifications were made
func CompleteConfig(cfg *EvidenceConfig) bool {
	modified := false

	for i := range cfg.UserAgents {
		ua := &cfg.UserAgents[i]

		// If user_agent_string is empty and name matches a builtin, fill it in
		if ua.UserAgentString == "" {
			if builtin := GetBuiltinUserAgent(ua.Name); builtin != nil {
				ua.UserAgentString = builtin.UserAgentString
				modified = true

				// Also fill viewport if not set
				if ua.ViewportWidth == 0 {
					ua.ViewportWidth = builtin.ViewportWidth
					modified = true
				}
				if ua.ViewportHeight == 0 {
					ua.ViewportHeight = builtin.ViewportHeight
					modified = true
				}
			}
		}
	}

	return modified
}

// LoadAndCompleteConfig loads a config and completes missing UA strings
func LoadAndCompleteConfig(path string) (*EvidenceConfig, bool, error) {
	cfg, err := LoadConfig(path)
	if err != nil {
		return nil, false, err
	}

	modified := CompleteConfig(cfg)
	return cfg, modified, nil
}
