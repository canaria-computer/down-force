/*
Copyright © 2025 canaria-computer
*/
package utils

import (
	"fmt"
	"net/mail"
	"path/filepath"
	"regexp"
	"strings"
)

// PlaceholderContext holds values for template expansion in email addresses
type PlaceholderContext struct {
	ReportID  string // e.g., "report-20240101-120000"
	Timestamp string // e.g., "20240101-120000"
	Date      string // e.g., "20240101"
	Time      string // e.g., "120000"
}

// NewPlaceholderContextFromReportDir creates a PlaceholderContext from a report directory name
// Expected format: report-YYYYMMDD-HHMMSS (e.g., "report-20240101-120000")
func NewPlaceholderContextFromReportDir(reportDir string) (*PlaceholderContext, error) {
	basename := filepath.Base(reportDir)

	// Match pattern: report-YYYYMMDD-HHMMSS
	pattern := regexp.MustCompile(`^report-(\d{8})-(\d{6})$`)
	matches := pattern.FindStringSubmatch(basename)

	if len(matches) != 3 {
		return nil, fmt.Errorf("report directory name does not match expected format 'report-YYYYMMDD-HHMMSS': %s", basename)
	}

	date := matches[1]
	time := matches[2]
	timestamp := date + "-" + time

	return &PlaceholderContext{
		ReportID:  basename,
		Timestamp: timestamp,
		Date:      date,
		Time:      time,
	}, nil
}

// ExpandPlaceholders replaces placeholders in the template string with values from the context
// Supported placeholders (case-insensitive): {report_id}, {timestamp}, {date}, {time}
// If context is nil, returns the template unchanged
func ExpandPlaceholders(template string, ctx *PlaceholderContext) string {
	if ctx == nil {
		return template
	}

	result := template

	// Case-insensitive replacement
	replacements := map[string]string{
		"{report_id}":  ctx.ReportID,
		"{timestamp}":  ctx.Timestamp,
		"{date}":       ctx.Date,
		"{time}":       ctx.Time,
		"{REPORT_ID}":  ctx.ReportID,
		"{TIMESTAMP}":  ctx.Timestamp,
		"{DATE}":       ctx.Date,
		"{TIME}":       ctx.Time,
		"{Report_Id}":  ctx.ReportID,
		"{Report_ID}":  ctx.ReportID,
		"{Timestamp}":  ctx.Timestamp,
		"{Date}":       ctx.Date,
		"{Time}":       ctx.Time,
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
	validPlaceholders := []string{"{report_id}", "{timestamp}", "{date}", "{time}"}
	placeholderPattern := regexp.MustCompile(`\{[^}]+\}`)
	found := placeholderPattern.FindAllString(template, -1)

	for _, placeholder := range found {
		valid := false
		placeholderLower := strings.ToLower(placeholder)
		for _, validPh := range validPlaceholders {
			if placeholderLower == validPh {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("unknown placeholder in template: %s (valid: report_id, timestamp, date, time)", placeholder)
		}
	}

	// Try to create a dummy context and validate
	dummyCtx := &PlaceholderContext{
		ReportID:  "report-20000101-000000",
		Timestamp: "20000101-000000",
		Date:      "20000101",
		Time:      "000000",
	}

	expanded := ExpandPlaceholders(template, dummyCtx)
	if err := ValidateEmailAddress(expanded); err != nil {
		return fmt.Errorf("template would produce invalid email: %w", err)
	}

	return nil
}
