/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	netmail "net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/log"
	mail "github.com/xhit/go-simple-mail/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"

	plaintextextractor "github.com/huantt/plaintext-extractor"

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

type ReportContent struct {
	ReportID       string // Pure Report ID (e.g., "MjAyNjAxMDgtMTc0NTQ0")
	ReportDir      string // Report directory path (e.g., "report-MjAyNjAxMDgtMTc0NTQ0")
	Body           []byte
	Evidence       config.EvidenceConfig
	ScreenshotPath string
}

func LoadReportContent(reportDir string) (*ReportContent, error) {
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

func BuildEmailMessage(content *ReportContent, includeHTML bool, allowEmptySender bool) (*mail.Email, error) {
	cfg := appconfig.GetConfig()

	placeholderCtx, err := utils.NewPlaceholderContextFromReportDir(content.ReportDir)
	if err != nil {
		log.Warnf("Failed to create placeholder context from report directory: %v", err)
		placeholderCtx = nil
	}

	fromAddress := cfg.Email.From
	if fromAddress == "" {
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

	replyToAddress := cfg.Email.ReplyTo
	if replyToAddress != "" {
		expandedReplyTo, err := utils.ExpandAndValidateEmailAddress(replyToAddress, placeholderCtx)
		if err != nil {
			return nil, fmt.Errorf("invalid Reply-To email address: %w", err)
		}
		replyToAddress = expandedReplyTo
	}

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

	random := generateRandomString(7)
	messageID := fmt.Sprintf("<%s#%s%%%s@%s>", senderUsername, content.ReportID, random, senderDomain)
	m.AddHeader("Message-ID", messageID)
	log.Debugf("Generated Message-ID: %s", messageID)

	if includeHTML {
		log.Debug("Building multipart/alternative email (HTML + Plain text)")
		md := MarkdownRenderer()
		var htmlBuf bytes.Buffer
		if err := md.Convert(content.Body, &htmlBuf); err != nil {
			return nil, fmt.Errorf("failed to convert markdown to HTML: %w", err)
		}

		m.SetBody(mail.TextHTML, htmlBuf.String())
		m.AddAlternative(mail.TextPlain, string(content.Body))
	} else {
		log.Debug("Building text/plain email (Plain text only)")
		markdownExtractor := plaintextextractor.NewMarkdownExtractor()
		plainText, err := markdownExtractor.PlainText(string(content.Body))
		if err != nil {
			return nil, fmt.Errorf("failed to extract plain text from markdown: %w", err)
		}
		m.SetBody(mail.TextPlain, *plainText)
	}

	if content.ScreenshotPath != "" {
		m.Attach(&mail.File{
			FilePath: content.ScreenshotPath,
			Name:     filepath.Base(content.ScreenshotPath),
		})
	}

	return m, nil
}

func findScreenshot(reportDir string, evidence config.EvidenceConfig) string {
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

func generateRandomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[randomInt(0, len(charset))]
	}
	return string(b)
}

func randomInt(min, max int) int {
	return min + rand.Intn(max-min)
}

func SaveEmailWithRecipients(msg *mail.Email, recipients Recipients, outputPath string) (string, error) {
	if err := AddRecipientsToMessage(msg, recipients); err != nil {
		return "", fmt.Errorf("failed to add recipients: %w", err)
	}

	emlBytes := msg.GetMessage()
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, []byte(emlBytes), 0644); err != nil {
		return "", fmt.Errorf("failed to write EML file: %w", err)
	}

	absPath, err := filepath.Abs(outputPath)
	if err != nil {
		log.Warnf("failed to get absolute path: %v", err)
		absPath = outputPath
	}

	log.Infof("Email saved to %s", absPath)
	return absPath, nil
}

func LoadEmailFromEML(emlPath string) (*mail.Email, Recipients, error) {
	file, err := os.Open(emlPath)
	if err != nil {
		return nil, Recipients{}, fmt.Errorf("failed to open EML file: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Warnf("failed to close EML file: %v", err)
		}
	}()

	msg, err := netmail.ReadMessage(file)
	if err != nil {
		return nil, Recipients{}, fmt.Errorf("failed to parse EML file: %w", err)
	}

	recipients := Recipients{}
	if toHeader := msg.Header.Get("To"); toHeader != "" {
		addresses, err := netmail.ParseAddressList(toHeader)
		if err == nil {
			for _, addr := range addresses {
				recipients.To = append(recipients.To, addr.Address)
			}
		}
	}

	if ccHeader := msg.Header.Get("Cc"); ccHeader != "" {
		addresses, err := netmail.ParseAddressList(ccHeader)
		if err == nil {
			for _, addr := range addresses {
				recipients.Cc = append(recipients.Cc, addr.Address)
			}
		}
	}

	if bccHeader := msg.Header.Get("Bcc"); bccHeader != "" {
		addresses, err := netmail.ParseAddressList(bccHeader)
		if err == nil {
			for _, addr := range addresses {
				recipients.Bcc = append(recipients.Bcc, addr.Address)
			}
		}
	}

	bodyBytes, err := io.ReadAll(msg.Body)
	if err != nil {
		return nil, Recipients{}, fmt.Errorf("failed to read email body: %w", err)
	}

	m := mail.NewMSG()
	if from := msg.Header.Get("From"); from != "" {
		addresses, err := netmail.ParseAddressList(from)
		if err == nil && len(addresses) > 0 {
			m.SetFrom(addresses[0].Address)
		}
	}

	if replyTo := msg.Header.Get("Reply-To"); replyTo != "" {
		addresses, err := netmail.ParseAddressList(replyTo)
		if err == nil && len(addresses) > 0 {
			m.SetReplyTo(addresses[0].Address)
		}
	}

	if subject := msg.Header.Get("Subject"); subject != "" {
		m.SetSubject(subject)
	}

	if messageID := msg.Header.Get("Message-ID"); messageID != "" {
		m.AddHeader("Message-ID", messageID)
	}

	if date := msg.Header.Get("Date"); date != "" {
		m.AddHeader("Date", date)
	} else {
		m.AddHeader("Date", time.Now().Format(time.RFC1123Z))
	}

	contentType := msg.Header.Get("Content-Type")
	isHTML := strings.Contains(strings.ToLower(contentType), "text/html")

	if isHTML {
		m.SetBody(mail.TextHTML, string(bodyBytes))
	} else {
		m.SetBody(mail.TextPlain, string(bodyBytes))
	}

	return m, recipients, nil
}
