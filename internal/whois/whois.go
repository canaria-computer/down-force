/*
Copyright © 2025 canaria-computer
*/
package whois

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
)

// WHOISResult represents the result of a WHOIS lookup.
type WHOISResult struct {
	Domain      string   `json:"domain"`
	RawText     string   `json:"raw_text"`
	AbuseEmails []string `json:"abuse_emails"`
	Error       string   `json:"error,omitempty"`
}

// LookupWHOIS performs a WHOIS lookup for a domain using likexian/whois.
func LookupWHOIS(domain string) (*WHOISResult, error) {
	result := &WHOISResult{
		Domain: domain,
	}

	// 1. Query WHOIS using library
	rawText, err := whois.Whois(domain)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}
	result.RawText = rawText

	// 2. Parse WHOIS to get structured data (optional check)
	// We primarily want abuse emails, which we can extract from raw text or parsed data.
	// The parsed data is currently not used as we extract abuse emails directly from raw text.
	if _, err := whoisparser.Parse(rawText); err != nil {
		log.Debug("WHOIS parsing failed (non-fatal)", "error", err)
	}

	// 3. Extract Abuse Emails
	result.AbuseEmails = ExtractAbuseEmails(rawText)

	return result, nil
}

// abuseLineRegex matches email addresses in lines containing "abuse"
// Pattern: finds email addresses on lines that contain the word "abuse"
var abuseLineRegex = regexp.MustCompile(`(?i)abuse.*?([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)

// emailOnAbuseLineRegex is an alternative pattern for lines like "Abuse Contact Email: xxx@yyy.com"
var emailOnAbuseLineRegex = regexp.MustCompile(`(?i)^[^@]*abuse[^@]*:\s*([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)

// ExtractAbuseEmails extracts abuse-related email addresses from WHOIS text.
func ExtractAbuseEmails(whoisText string) []string {
	seen := make(map[string]bool)
	var emails []string

	lines := strings.Split(whoisText, "\n")
	for _, line := range lines {
		lineLower := strings.ToLower(line)

		// Only process lines containing "abuse"
		if !strings.Contains(lineLower, "abuse") {
			continue
		}

		// Try the specific pattern first (e.g., "Abuse Contact Email: xxx@yyy.com")
		matches := emailOnAbuseLineRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			email := strings.ToLower(matches[1])
			if !seen[email] {
				seen[email] = true
				emails = append(emails, email)
			}
			continue
		}

		// Try the general pattern
		matches = abuseLineRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			email := strings.ToLower(matches[1])
			if !seen[email] {
				seen[email] = true
				emails = append(emails, email)
			}
		}
	}

	return emails
}
