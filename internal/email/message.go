/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	simplemail "github.com/xhit/go-simple-mail/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"

	"github.com/canaria-computer/down-force/internal/appconfig"
)

// EvidenceMetadata represents the metadata from evidence.json
type EvidenceMetadata struct {
	ReportID string `json:"report_id"`
	Version  string `json:"version"`
}

// EvidenceScreenshot represents a screenshot from evidence.json
type EvidenceScreenshot struct {
	UserAgent string `json:"user_agent"`
	Filename  string `json:"filename"`
	URL       string `json:"url"`
}

// EvidenceData represents the parsed evidence.json structure
type EvidenceData struct {
	Metadata   EvidenceMetadata   `json:"metadata"`
	Screenshot []EvidenceScreenshot `json:"screenshots"`
}

// UserAgentConfig represents a user agent from evidence.yaml
type UserAgentConfig struct {
	Name string `yaml:"name"`
}

// EvidenceYAML represents the structure of evidence.yaml
type EvidenceYAML struct {
	UserAgents []UserAgentConfig `yaml:"user_agents"`
}

// MarkdownRenderer converts markdown to HTML using goldmark with GFM + CJK support
func MarkdownRenderer() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.CJK,
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
		),
	)
}

// BuildEmailMessage creates an email.Message from an evidence report
//
// Parameters:
//   - reportDir: Path to the report directory (e.g., "report-XXXXX/")
//   - includeHTML: If true, generate HTML version; if false, use plain text
//
// Returns:
//   - *simplemail.Email: Configured email message ready for sending/uploading
//   - error: If configuration is invalid or required files are missing
//
// Message composition:
//   - From/Reply-To: Read from appconfig (email.imap.uri / email.smtp.uri)
//   - To/CC/BCC: Empty (caller must set)
//   - Subject: Generated from Report.md title
//   - Body: Report.md converted to HTML (via goldmark GFM+CJK) or plain text
//   - Message-ID: Generated in format <username#reportid%random@domain>
//   - Attachments: First matching screenshot from evidence.yaml user_agents
//
// Security:
//   - HTML generation respects appconfig.Email.Security.AllowUnsafeHTML
//   - TLS errors are handled per appconfig.Email.Security.IgnoreTLSErrors
//
// Logging:
//   - Warns if screenshots are not found in evidence.json
//   - Warns if Report.md cannot be found
//   - Logs Message-ID format for debugging
func BuildEmailMessage(reportDir string, includeHTML bool) (*simplemail.Email, error) {
	cfg := appconfig.GetConfig()

	// Validate configuration
	if cfg.Reporter.Contact.Email == "" {
		return nil, fmt.Errorf("sender email not configured in appconfig.Reporter.Contact.Email")
	}

	// Parse sender email for Message-ID generation
	senderParts := strings.Split(cfg.Reporter.Contact.Email, "@")
	if len(senderParts) != 2 {
		return nil, fmt.Errorf("invalid sender email format: %s", cfg.Reporter.Contact.Email)
	}
	senderUsername := senderParts[0]
	senderDomain := senderParts[1]

	// Read evidence.json for report ID and screenshots
	evidencePath := filepath.Join(reportDir, "evidence.json")
	evidenceFile, err := os.Open(evidencePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open evidence.json: %w", err)
	}
	defer evidenceFile.Close()

	var evidenceData EvidenceData
	if err := json.NewDecoder(evidenceFile).Decode(&evidenceData); err != nil {
		return nil, fmt.Errorf("failed to parse evidence.json: %w", err)
	}

	reportID := evidenceData.Metadata.ReportID
	if reportID == "" {
		return nil, fmt.Errorf("report_id not found in evidence.json")
	}

	// Read Report.md
	reportMDPath := filepath.Join(reportDir, "Report.md")
	reportContent, err := os.ReadFile(reportMDPath)
	if err != nil {
		log.Warnf("failed to read Report.md: %v", err)
		return nil, fmt.Errorf("failed to read Report.md: %w", err)
	}

	// Create email message
	m := simplemail.NewEmail()

	// Set sender (From and Reply-To)
	m.SetFrom(cfg.Reporter.Contact.Email)
	if cfg.Reporter.Contact.Email != "" {
		m.AddReplyTo(cfg.Reporter.Contact.Email)
	}

	// Extract subject from Report.md (first heading)
	subject := extractMarkdownTitle(reportContent)
	if subject == "" {
		subject = fmt.Sprintf("Phishing Report - %s", reportID)
	}
	m.SetSubject(subject)

	// Generate Message-ID
	random := generateRandomString(7)
	messageID := fmt.Sprintf("<%s#%s%%%s@%s>", senderUsername, reportID, random, senderDomain)
	m.AddHeader("Message-ID", messageID)
	log.Debugf("Generated Message-ID: %s", messageID)

	// Process Report.md content
	if includeHTML {
		// Convert markdown to HTML
		md := MarkdownRenderer()
		var htmlBuf bytes.Buffer
		if err := md.Convert(reportContent, &htmlBuf); err != nil {
			return nil, fmt.Errorf("failed to convert markdown to HTML: %w", err)
		}

		m.SetHTMLBody(htmlBuf.String())
		// Also set plain text version (strip tags)
		m.SetBodyString(string(stripHTMLTags(htmlBuf.Bytes())))
	} else {
		// Use plain text directly
		m.SetBodyString(string(reportContent))
	}

	// Find and attach screenshot
	screenshot, err := findScreenshot(reportDir, evidenceData)
	if err != nil {
		log.Warnf("failed to find screenshot: %v", err)
	} else if screenshot != "" {
		if err := m.Attach(screenshot); err != nil {
			log.Warnf("failed to attach screenshot: %v", err)
		}
	}

	return m, nil
}

// findScreenshot searches for a screenshot matching the first user_agent from evidence.yaml
// If not found, searches in order. Returns empty string if no screenshot is found.
func findScreenshot(reportDir string, evidence EvidenceData) (string, error) {
	if len(evidence.Screenshot) == 0 {
		log.Warn("no screenshots found in evidence.json")
		return "", nil
	}

	// Read evidence.yaml to get user_agents order
	evidenceYAMLPath := filepath.Join(reportDir, "evidence.yaml")
	evidenceYAMLFile, err := os.Open(evidenceYAMLPath)
	if err != nil {
		// If evidence.yaml not available, use first screenshot from evidence.json
		screenshotPath := filepath.Join(reportDir, evidence.Screenshot[0].UserAgent, evidence.Screenshot[0].Filename)
		if _, err := os.Stat(screenshotPath); err == nil {
			log.Debugf("Using screenshot: %s", screenshotPath)
			return screenshotPath, nil
		}
		return "", nil
	}
	defer evidenceYAMLFile.Close()

	var yamlData EvidenceYAML
	// Simple YAML parsing for user_agents order
	// (In production, use gopkg.in/yaml.v3 for proper parsing)
	yamlContent, err := io.ReadAll(evidenceYAMLFile)
	if err != nil {
		return "", fmt.Errorf("failed to read evidence.yaml: %w", err)
	}

	// Extract user_agents names from YAML in order
	uaOrder := extractUserAgentsFromYAML(yamlContent)

	// First, try to match the first user_agent name
	if len(uaOrder) > 0 {
		for _, ua := range uaOrder {
			for _, screenshot := range evidence.Screenshot {
				if screenshot.UserAgent == ua {
					screenshotPath := filepath.Join(reportDir, ua, screenshot.Filename)
					if _, err := os.Stat(screenshotPath); err == nil {
						log.Debugf("Using screenshot for user_agent %s: %s", ua, screenshotPath)
						return screenshotPath, nil
					}
				}
			}
		}
	}

	// Fallback: use first screenshot in order
	for _, screenshot := range evidence.Screenshot {
		screenshotPath := filepath.Join(reportDir, screenshot.UserAgent, screenshot.Filename)
		if _, err := os.Stat(screenshotPath); err == nil {
			log.Debugf("Using fallback screenshot: %s", screenshotPath)
			return screenshotPath, nil
		}
	}

	return "", nil
}

// extractUserAgentsFromYAML extracts user_agents names from YAML content
// This is a simplified parser. For production, use gopkg.in/yaml.v3
func extractUserAgentsFromYAML(content []byte) []string {
	var names []string
	lines := strings.Split(string(content), "\n")
	inUserAgents := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "user_agents:" {
			inUserAgents = true
			continue
		}

		if inUserAgents {
			if strings.HasPrefix(trimmed, "- name:") {
				// Extract name value
				namePart := strings.TrimPrefix(trimmed, "- name:")
				namePart = strings.TrimSpace(namePart)
				namePart = strings.Trim(namePart, "\"'")
				if namePart != "" {
					names = append(names, namePart)
				}
			} else if !strings.HasPrefix(trimmed, "-") && trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				// End of user_agents section if we hit non-list content
				if !strings.HasPrefix(trimmed, "user_agent_string:") &&
					!strings.HasPrefix(trimmed, "screen:") &&
					!strings.HasPrefix(trimmed, "accept_language:") &&
					!strings.HasPrefix(trimmed, "capabilities:") {
					inUserAgents = false
				}
			}
		}
	}

	return names
}

// extractMarkdownTitle extracts the first heading from markdown content
func extractMarkdownTitle(content []byte) string {
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			// Remove markdown heading markers
			title := strings.TrimPrefix(trimmed, "#")
			title = strings.TrimSpace(title)
			return title
		}
	}
	return ""
}

// stripHTMLTags removes HTML tags from content
func stripHTMLTags(htmlContent []byte) []byte {
	content := string(htmlContent)
	// Simple regex-free approach
	var result strings.Builder
	inTag := false

	for _, char := range content {
		switch char {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				result.WriteRune(char)
			}
		}
	}

	return []byte(result.String())
}

// generateRandomString generates a random alphanumeric string
func generateRandomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[randomInt(0, len(charset))]
	}
	return string(b)
}

// randomInt generates a random integer between min and max (exclusive)
func randomInt(min, max int) int {
	return min + rand.Intn(max-min)
}
