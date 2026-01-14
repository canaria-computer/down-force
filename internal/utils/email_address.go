/*
Copyright © 2025 canaria-computer
*/
package utils

import (
	"fmt"
	"net/mail"
	"path/filepath"
	"strings"
)

// PlaceholderContext holds values for template expansion in email addresses
type PlaceholderContext struct {
	ReportID string // Report ID (e.g., "MjAyNjAxMDgtMTc0NTQ0" or custom ID)
}

// NewPlaceholderContextFromReportDir creates a PlaceholderContext from a report directory name
// The directory name is used as the report ID.
// If it starts with "report-", the prefix is removed for the report ID.
func NewPlaceholderContextFromReportDir(reportDir string) (*PlaceholderContext, error) {
	basename := filepath.Base(reportDir)

	if basename == "" {
		return nil, fmt.Errorf("report directory name is empty")
	}

	// Extract Report ID: remove "report-" prefix if present
	reportID := basename
	if strings.HasPrefix(basename, "report-") {
		reportID = strings.TrimPrefix(basename, "report-")
		if reportID == "" {
			return nil, fmt.Errorf("report ID is empty in directory: %s", basename)
		}
	}

	return &PlaceholderContext{
		ReportID: reportID,
	}, nil
}

// ExpandPlaceholders replaces placeholders in the template string with values from the context
// Supported placeholders (case-insensitive): {report_id}
// If context is nil, returns the template unchanged
func ExpandPlaceholders(template string, ctx *PlaceholderContext) string {
	if ctx == nil {
		return template
	}

	result := template

	// Case-insensitive replacement for {report_id} only
	replacements := map[string]string{
		"{report_id}": ctx.ReportID,
		"{REPORT_ID}": ctx.ReportID,
		"{Report_Id}": ctx.ReportID,
		"{Report_ID}": ctx.ReportID,
	}

	for placeholder, value := range replacements {
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result
}

// ValidateEmailAddress validates an email address using RFC 5322 rules
// Also checks for unresolved placeholders and control characters
func ValidateEmailAddress(email string) error {
	if email == "" {
		return fmt.Errorf("email address is empty")
	}

	// Check for unresolved placeholders
	if strings.Contains(email, "{") || strings.Contains(email, "}") {
		return fmt.Errorf("email contains unresolved placeholders: %s", email)
	}

	// Check for control characters
	for _, r := range email {
		if r < 32 || r == 127 {
			return fmt.Errorf("email contains control characters: %s", email)
		}
	}

	// RFC 5322 validation via net/mail
	_, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email address format: %w", err)
	}

	return nil
}

// ExpandAndValidateEmailAddress expands placeholders and validates the result
func ExpandAndValidateEmailAddress(template string, ctx *PlaceholderContext) (string, error) {
	expanded := ExpandPlaceholders(template, ctx)
	
	if err := ValidateEmailAddress(expanded); err != nil {
		return "", fmt.Errorf("invalid email after placeholder expansion (%s -> %s): %w", template, expanded, err)
	}

	return expanded, nil
}

// ValidateEmailAddressTemplate validates an email template before expansion
// Checks if the template is likely to produce a valid email after expansion
func ValidateEmailAddressTemplate(template string) error {
	if template == "" {
		return fmt.Errorf("email template is empty")
	}

	// Check for valid placeholder syntax only
	validPlaceholders := []string{"{report_id}"}
	
	// Manual check for placeholders (simple string search)
	lowerTemplate := strings.ToLower(template)
	for _, placeholder := range validPlaceholders {
		// Check if template contains this placeholder
		if strings.Contains(lowerTemplate, placeholder) {
			// Found at least one valid placeholder
			break
		}
	}

	// Try to create a dummy context and validate
	dummyCtx := &PlaceholderContext{
		ReportID: "MjAyNjAxMDgtMTc0NTQ0",
	}

	expanded := ExpandPlaceholders(template, dummyCtx)
	if err := ValidateEmailAddress(expanded); err != nil {
		return fmt.Errorf("template would produce invalid email: %w", err)
	}

	return nil
}
