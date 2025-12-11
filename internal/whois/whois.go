/*
Copyright © 2025 canaria-computer
*/
package whois

import (
	"bufio"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

// WHOISResult represents the result of a WHOIS lookup
type WHOISResult struct {
	Domain      string   `json:"domain"`
	RawText     string   `json:"raw_text"`
	AbuseEmails []string `json:"abuse_emails"`
	Error       string   `json:"error,omitempty"`
}

// whoisServers maps TLDs to their WHOIS servers
var whoisServers = map[string]string{
	"com":  "whois.verisign-grs.com",
	"net":  "whois.verisign-grs.com",
	"org":  "whois.pir.org",
	"info": "whois.afilias.net",
	"io":   "whois.nic.io",
	"co":   "whois.nic.co",
	"me":   "whois.nic.me",
	"jp":   "whois.jprs.jp",
}

// LookupWHOIS performs a WHOIS lookup for a domain
func LookupWHOIS(domain string) (*WHOISResult, error) {
	result := &WHOISResult{
		Domain: domain,
	}

	// Get TLD
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		result.Error = "invalid domain"
		return result, nil
	}
	tld := parts[len(parts)-1]

	// Find WHOIS server
	server, ok := whoisServers[strings.ToLower(tld)]
	if !ok {
		server = "whois.iana.org"
	}

	// Query WHOIS server
	rawText, err := queryWHOIS(server, domain)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}

	result.RawText = rawText
	result.AbuseEmails = ExtractAbuseEmails(rawText)

	return result, nil
}

// queryWHOIS sends a WHOIS query to the specified server
func queryWHOIS(server, domain string) (string, error) {
	conn, err := net.DialTimeout("tcp", server+":43", 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("connection failed: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(30 * time.Second))

	// Send query
	_, err = conn.Write([]byte(domain + "\r\n"))
	if err != nil {
		return "", fmt.Errorf("write failed: %w", err)
	}

	// Read response
	var result strings.Builder
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		result.WriteString(scanner.Text())
		result.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read failed: %w", err)
	}

	return result.String(), nil
}

// abuseEmailRegex matches email addresses in lines containing "abuse"
// Pattern: finds email addresses on lines that contain the word "abuse"
var abuseLineRegex = regexp.MustCompile(`(?i)abuse.*?([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)

// emailOnAbuseLineRegex is an alternative pattern for lines like "Abuse Contact Email: xxx@yyy.com"
var emailOnAbuseLineRegex = regexp.MustCompile(`(?i)^[^@]*abuse[^@]*:\s*([a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)

// ExtractAbuseEmails extracts abuse-related email addresses from WHOIS text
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
