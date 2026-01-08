/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	mail "github.com/xhit/go-simple-mail/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"gopkg.in/yaml.v3"
)

// EvidenceMetadata represents the metadata from evidence.yaml
type EvidenceMetadata struct {
	ReportID string `json:"report_id" yaml:"report_id"`
	Version  string `json:"version" yaml:"version"`
}

// EvidenceScreenshot represents a screenshot from evidence.yaml
type EvidenceScreenshot struct {
	UserAgent string `json:"user_agent" yaml:"user_agent"`
	Filename  string `json:"filename" yaml:"filename"`
	URL       string `json:"url" yaml:"url"`
}

// UserAgentConfig represents a user agent from evidence.yaml
type UserAgentConfig struct {
	Name string `yaml:"name"`
}

// EvidenceData represents the parsed evidence.yaml structure
type EvidenceData struct {
	ReportID   string               `yaml:"report_id"`
	Metadata   EvidenceMetadata     `json:"metadata" yaml:"metadata"`
	Screenshot []EvidenceScreenshot `json:"screenshots" yaml:"screenshots"`
	UserAgents []UserAgentConfig    `yaml:"user_agents"`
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

// ReportContent holds the loaded report data
type ReportContent struct {
	ReportID       string
	Body           []byte
	Evidence       EvidenceData
	ScreenshotPath string
}

// LoadReportContent loads all necessary report data from the directory
func LoadReportContent(reportDir string) (*ReportContent, error) {
	// Read evidence.snapshot.yaml for report ID and screenshots
	evidencePath := filepath.Join(reportDir, "evidence.snapshot.yaml")
	evidenceFile, err := os.Open(evidencePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open evidence.snapshot.yaml: %w", err)
	}
	defer func() {
		if err := evidenceFile.Close(); err != nil {
			log.Warn("failed to close evidence.snapshot.yaml file:", err)
		}
	}()

	evidenceContent, err := io.ReadAll(evidenceFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read evidence.snapshot.yaml: %w", err)
	}

	var evidenceData EvidenceData
	if err := yaml.Unmarshal(evidenceContent, &evidenceData); err != nil {
		return nil, fmt.Errorf("failed to parse evidence.snapshot.yaml: %w", err)
	}

	reportID := evidenceData.ReportID
	if reportID == "" {
		return nil, fmt.Errorf("report_id not found in evidence.snapshot.yaml")
	}

	reportMDPath := filepath.Join(reportDir, "Report.md")
	reportContent, err := os.ReadFile(reportMDPath)
	if err != nil {
		log.Warnf("failed to read Report.md: %v", err)
		return nil, fmt.Errorf("failed to read Report.md: %w", err)
	}

	screenshot := findScreenshot(reportDir, evidenceData)
	if screenshot != "" {
		log.Warnf("failed to find screenshot: %v", err)
	}

	return &ReportContent{
		ReportID:       reportID,
		Body:           reportContent,
		Evidence:       evidenceData,
		ScreenshotPath: screenshot,
	}, nil
}

// BuildEmailMessage creates an email.Message from an evidence report content
func BuildEmailMessage(content *ReportContent, includeHTML bool, allowEmptySender bool) (*mail.Email, error) {
	cfg := appconfig.GetConfig()

	// Default values for Message-ID generation
	senderUsername := "user"
	senderDomain := "example.com"

	// Validate configuration
	if cfg.Reporter.Contact.Email != "" {
		// Parse sender email for Message-ID generation
		senderParts := strings.Split(cfg.Reporter.Contact.Email, "@")
		if len(senderParts) == 2 {
			senderUsername = senderParts[0]
			senderDomain = senderParts[1]
		} else if !allowEmptySender {
			return nil, fmt.Errorf("invalid sender email format: %s", cfg.Reporter.Contact.Email)
		}
	} else if !allowEmptySender {
		return nil, fmt.Errorf("sender email not configured in appconfig.Reporter.Contact.Email")
	}

	m := mail.NewMSG()
	if cfg.Reporter.Contact.Email != "" {
		m.SetFrom(cfg.Reporter.Contact.Email)
		m.SetReplyTo(cfg.Reporter.Contact.Email)
	}

	subject := fmt.Sprintf("Phishing Report - %s", content.ReportID)
	m.SetSubject(subject)

	// Generate Message-ID
	random := generateRandomString(7)
	messageID := fmt.Sprintf("<%s#%s%%%s@%s>", senderUsername, content.ReportID, random, senderDomain)
	m.AddHeader("Message-ID", messageID)
	log.Debugf("Generated Message-ID: %s", messageID)

	if includeHTML {
		md := MarkdownRenderer()
		var htmlBuf bytes.Buffer
		if err := md.Convert(content.Body, &htmlBuf); err != nil {
			return nil, fmt.Errorf("failed to convert markdown to HTML: %w", err)
		}

		m.SetBody(mail.TextHTML, htmlBuf.String())
		m.AddAlternative(mail.TextPlain, string(content.Body))
	} else {
		m.SetBody(mail.TextPlain, string(content.Body))
	}

	if content.ScreenshotPath != "" {
		if err := m.Attach(&mail.File{FilePath: content.ScreenshotPath}); err != nil {
			log.Warnf("failed to attach screenshot: %v", err)
		}
	}

	return m, nil
}

// findScreenshot searches for a screenshot file matching user agents from evidence data
// and returns the absolute file path to the screenshot. Returns an empty string if no
// screenshot file is found or accessible. The search order prioritizes user agents
// listed in evidence.UserAgents, with a fallback to the first available screenshot.
func findScreenshot(reportDir string, evidence EvidenceData) string {
	if len(evidence.Screenshot) == 0 {
		log.Warn("no screenshots found in evidence.json")
		return ""
	}

	// Use UserAgents from evidence data
	var uaOrder []string
	for _, ua := range evidence.UserAgents {
		uaOrder = append(uaOrder, ua.Name)
	}

	// First, try to match the first user_agent name
	if len(uaOrder) > 0 {
		for _, ua := range uaOrder {
			for _, screenshot := range evidence.Screenshot {
				if screenshot.UserAgent == ua {
					screenshotPath := filepath.Join(reportDir, ua, screenshot.Filename)
					if _, err := os.Stat(screenshotPath); err == nil {
						log.Debugf("Using screenshot for user_agent %s: %s", ua, screenshotPath)
						return screenshotPath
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
			return screenshotPath
		}
	}

	return ""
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
