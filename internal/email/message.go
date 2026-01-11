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
	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
	"gopkg.in/yaml.v3"
)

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
	ReportID       string // Pure Report ID (e.g., "MjAyNjAxMDgtMTc0NTQ0")
	ReportDir      string // Report directory path (e.g., "report-MjAyNjAxMDgtMTc0NTQ0")
	Body           []byte
	Evidence       config.EvidenceConfig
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

	var evidenceData config.EvidenceConfig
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
	if screenshot == "" {
		log.Warnf("failed to find screenshot: %v", err)
	}

	return &ReportContent{
		ReportID:       reportID,
		ReportDir:      reportDir,
		Body:           reportContent,
		Evidence:       evidenceData,
		ScreenshotPath: screenshot,
	}, nil
}

// BuildEmailMessage creates an email.Message from an evidence report content
func BuildEmailMessage(content *ReportContent, includeHTML bool, allowEmptySender bool) (*mail.Email, error) {
	cfg := appconfig.GetConfig()

	// Create placeholder context from report directory for From/Reply-To expansion
	placeholderCtx, err := utils.NewPlaceholderContextFromReportDir(content.ReportDir)
	if err != nil {
		log.Warnf("Failed to create placeholder context from report directory: %v", err)
		placeholderCtx = nil
	}

	// Expand and validate From address (supports placeholders)
	fromAddress := cfg.Email.From
	if fromAddress == "" {
		// Fallback to legacy reporter.contact.email
		fromAddress = cfg.Reporter.Contact.Email
	}

	if fromAddress != "" {
		expandedFrom, err := utils.ExpandAndValidateEmailAddress(fromAddress, placeholderCtx)
		if err != nil {
			return nil, fmt.Errorf("invalid From email address: %w", err)
		}
		fromAddress = expandedFrom
	} else if !allowEmptySender {
		return nil, fmt.Errorf("From email address not configured (email.from or reporter.contact.email)")
	}

	// Expand and validate Reply-To address (supports placeholders)
	// Note: If Reply-To is not specified, we do NOT set it (RFC 5322: replies default to From)
	replyToAddress := cfg.Email.ReplyTo
	if replyToAddress != "" {
		expandedReplyTo, err := utils.ExpandAndValidateEmailAddress(replyToAddress, placeholderCtx)
		if err != nil {
			return nil, fmt.Errorf("invalid Reply-To email address: %w", err)
		}
		replyToAddress = expandedReplyTo
	}

	// Parse domain for Message-ID generation
	senderUsername := "user"
	senderDomain := "example.com"
	if fromAddress != "" {
		senderParts := strings.Split(fromAddress, "@")
		if len(senderParts) == 2 {
			senderUsername = senderParts[0]
			senderDomain = senderParts[1]
		} else if !allowEmptySender {
			return nil, fmt.Errorf("invalid From email format after expansion: %s", fromAddress)
		}
	}

	m := mail.NewMSG()
	if fromAddress != "" {
		m.SetFrom(fromAddress)
	}
	// Only set Reply-To if explicitly configured (RFC 5322: defaults to From if not present)
	if replyToAddress != "" {
		m.SetReplyTo(replyToAddress)
	}

	obbfuscatedDomain := ""
	if domain, err := utils.ObfuscateDomain(content.Evidence.Target.URL); err == nil && len(obbfuscatedDomain) <= 20 {
		obbfuscatedDomain = domain
	}

	subject := fmt.Sprintf(
		"Phishing Abuse [Takedown Request] | %s #CaseId=%s",
		obbfuscatedDomain,
		content.ReportID,
	)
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
		m.Attach(&mail.File{
			FilePath: content.ScreenshotPath,
			Name:     filepath.Base(content.ScreenshotPath),
		})
	}

	return m, nil
}

// findScreenshot searches for a screenshot file matching user agents from evidence data
// and returns the absolute file path to the screenshot. Returns an empty string if no
// screenshot file is found or accessible. The search order prioritizes user agents
// listed in evidence.UserAgents.
func findScreenshot(reportDir string, evidence config.EvidenceConfig) string {
	// Search for screenshot.png in each user agent directory
	for _, ua := range evidence.UserAgents {
		screenshotPath := filepath.Join(reportDir, ua.Name, "screenshot.png")
		if _, err := os.Stat(screenshotPath); err == nil {
			log.Debugf("Using screenshot for user_agent %s: %s", ua.Name, screenshotPath)
			return screenshotPath
		}
	}

	log.Warn("no screenshot.png found in any user agent directory")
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
