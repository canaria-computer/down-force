/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Message represents an email message with all its components
type Message struct {
	// Header fields
	MessageID   string
	From        string
	To          string
	Subject     string
	Date        time.Time
	ContentType string
	MIMEVersion string

	// Body content
	PlainText string
	HTML      string

	// Attachments
	Attachments []Attachment

	// Security settings
	AllowUnsafeHTML bool
}

// Attachment represents an email attachment
type Attachment struct {
	Filename string // e.g., "screenshot.png"
	MimeType string // e.g., "image/png"
	Data     []byte // file contents
}

// BuildEmailMessage generates an email message from an evidence report directory.
// This is the core message generation function used by all output methods:
// - exportEmailAsEML() saves to .eml file
// - uploadEmailDraft() uploads to IMAP
// - sendEmailWithConfirm() sends via SMTP
func BuildEmailMessage(reportDir string, cfg *EmailMessageConfig) (*Message, error) {
	if _, err := os.Stat(reportDir); err != nil {
		return nil, fmt.Errorf("report directory not found: %w", err)
	}

	msg := &Message{
		MIMEVersion:     "1.0",
		Date:            time.Now(),
		AllowUnsafeHTML: cfg.AllowUnsafeHTML,
	}

	// Generate Message-ID if not skipped
	if !cfg.NoSetMessageID {
		msg.MessageID = generateMessageID()
	}

	// Load report metadata
	if err := loadReportMetadata(reportDir, msg, cfg); err != nil {
		return nil, err
	}

	// Load or generate email content
	if err := generateEmailContent(reportDir, msg, cfg); err != nil {
		return nil, err
	}

	// Load attachments from report directory
	if err := loadAttachments(reportDir, msg); err != nil {
		return nil, err
	}

	// Set MIME type based on content
	if msg.HTML != "" && msg.PlainText != "" {
		msg.ContentType = "multipart/alternative"
	} else if msg.HTML != "" {
		msg.ContentType = "text/html; charset=utf-8"
	} else {
		msg.ContentType = "text/plain; charset=utf-8"
	}

	return msg, nil
}

// EmailMessageConfig contains configuration for message generation
type EmailMessageConfig struct {
	From            string // sender email
	To              string // recipient email
	PlainTextOnly   bool   // skip HTML generation
	NoSetMessageID  bool   // skip Message-ID generation
	AllowUnsafeHTML bool   // allow unsafe HTML (security option)
}

// generateMessageID creates a unique Message-ID header value
func generateMessageID() string {
	// RFC 5322 format: unique-id@domain-name
	// Using timestamp + random component
	timestamp := time.Now().UnixNano()
	domain := "down-force.local" // placeholder, should be configurable
	return fmt.Sprintf("<%d.downforce@%s>", timestamp, domain)
}

// loadReportMetadata reads report metadata (subject, target info) from report directory
func loadReportMetadata(reportDir string, msg *Message, cfg *EmailMessageConfig) error {
	// TODO: Read evidence.yaml from report directory
	// Extract:
	// - target.url (for subject line)
	// - target.brand (for subject line)
	// - target.legitimate_domain (for context)

	// Set From/To addresses from config
	msg.From = cfg.From
	msg.To = cfg.To

	// TODO: Read Report.md or evidence.yaml to generate subject
	// Example: "Phishing Report: Suspicious site impersonating BRAND"
	msg.Subject = "Phishing Evidence Report"

	return nil
}

// generateEmailContent creates the email body (plain-text and/or HTML)
func generateEmailContent(reportDir string, msg *Message, cfg *EmailMessageConfig) error {
	// TODO: Read Report.md from report directory
	// Generate plain-text version
	msg.PlainText = generatePlainTextBody(reportDir, msg)

	// Generate HTML version if not plain-text-only
	if !cfg.PlainTextOnly {
		msg.HTML = generateHTMLBody(reportDir, msg)
		if cfg.AllowUnsafeHTML {
			// Allow unsafe HTML (for development/testing)
		} else {
			// TODO: Apply HTML sanitization (remove dangerous tags)
		}
	}

	return nil
}

// generatePlainTextBody creates the plain-text email body from report
func generatePlainTextBody(reportDir string, msg *Message) string {
	var buf bytes.Buffer
	buf.WriteString("Phishing Evidence Report\n")
	buf.WriteString(strings.Repeat("=", 50) + "\n\n")

	// TODO: Read Report.md and convert to plain-text
	// Include:
	// - Report ID
	// - Collection timestamp
	// - Target URL
	// - Screenshot descriptions
	// - Evidence summary

	buf.WriteString("[Evidence Summary]\n")
	buf.WriteString(fmt.Sprintf("Report Directory: %s\n", reportDir))
	buf.WriteString(fmt.Sprintf("Generated: %s\n\n", msg.Date.Format(time.RFC3339)))

	// TODO: Add actual report content
	buf.WriteString("This is a placeholder for the actual report content.\n")
	buf.WriteString("Content will be generated from Report.md in the evidence directory.\n")

	return buf.String()
}

// generateHTMLBody creates the HTML email body from report
func generateHTMLBody(reportDir string, msg *Message) string {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n")
	buf.WriteString("<html>\n")
	buf.WriteString("<head>\n")
	buf.WriteString("<meta charset=\"utf-8\">\n")
	buf.WriteString("<title>" + escapeHTML(msg.Subject) + "</title>\n")
	buf.WriteString("<style>\n")
	buf.WriteString(emailCSS())
	buf.WriteString("</style>\n")
	buf.WriteString("</head>\n")
	buf.WriteString("<body>\n")
	buf.WriteString("<div class=\"container\">\n")

	// Header
	buf.WriteString("<h1>Phishing Evidence Report</h1>\n")
	buf.WriteString(fmt.Sprintf("<p class=\"meta\">Generated: %s</p>\n", msg.Date.Format(time.RFC3339)))

	// TODO: Read Report.md and convert to HTML
	// Include:
	// - Formatted evidence summary
	// - Screenshot thumbnails
	// - Evidence details

	buf.WriteString("<div class=\"content\">\n")
	buf.WriteString("<p>This is a placeholder for the actual report content.</p>\n")
	buf.WriteString("<p>Content will be generated from Report.md in the evidence directory.</p>\n")
	buf.WriteString("</div>\n")

	buf.WriteString("</div>\n")
	buf.WriteString("</body>\n")
	buf.WriteString("</html>\n")

	return buf.String()
}

// loadAttachments loads evidence files (screenshots, HTML, etc.) from report directory
func loadAttachments(reportDir string, msg *Message) error {
	// TODO: Scan report directory for:
	// - screenshots/*.png (images)
	// - html-snapshot.html (preserved HTML)
	// - har-data.json (HTTP archive)
	// - evidence.yaml (configuration reference)

	// For now, just log that this needs implementation
	_ = filepath.Walk(reportDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}

		// TODO: Determine MIME type from file extension
		// TODO: Load file data and create Attachment
		// msg.Attachments = append(msg.Attachments, Attachment{...})

		return nil
	})

	return nil
}

// SerializeToEML converts the message to RFC 2822 format for .eml files
// Returns the complete email as a string suitable for writing to a .eml file
func (m *Message) SerializeToEML() string {
	var buf bytes.Buffer

	// Write headers
	headers := textproto.MIMEHeader{}
	headers.Set("MIME-Version", m.MIMEVersion)
	headers.Set("Date", m.Date.Format(time.RFC1123Z))
	headers.Set("Subject", m.Subject)
	headers.Set("From", m.From)
	headers.Set("To", m.To)
	if m.MessageID != "" {
		headers.Set("Message-ID", m.MessageID)
	}
	headers.Set("Content-Type", m.ContentType)

	// Write all headers
	for key, values := range headers {
		for _, value := range values {
			fmt.Fprintf(&buf, "%s: %s\n", key, value)
		}
	}

	buf.WriteString("\n")

	// Write body
	if len(m.Attachments) > 0 {
		// Multipart message with attachments
		boundary := generateBoundary()
		buf.WriteString(fmt.Sprintf("---%s\n", boundary))

		// Plain-text part
		if m.PlainText != "" {
			buf.WriteString("Content-Type: text/plain; charset=utf-8\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\n\n")
			writeQuotedPrintable(&buf, m.PlainText)
			buf.WriteString(fmt.Sprintf("\n---%s\n", boundary))
		}

		// HTML part (if present)
		if m.HTML != "" {
			buf.WriteString("Content-Type: text/html; charset=utf-8\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\n\n")
			writeQuotedPrintable(&buf, m.HTML)
			buf.WriteString(fmt.Sprintf("\n---%s\n", boundary))
		}

		// Attachments
		for _, att := range m.Attachments {
			buf.WriteString(fmt.Sprintf("Content-Type: %s\n", att.MimeType))
			buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=%s\n", att.Filename))
			buf.WriteString("Content-Transfer-Encoding: base64\n\n")
			// TODO: Base64 encode attachment data
			buf.WriteString(fmt.Sprintf("---%s--\n", boundary))
		}
	} else if m.HTML != "" && m.PlainText != "" {
		// Multipart alternative (HTML + plain-text)
		boundary := generateBoundary()
		buf.WriteString(fmt.Sprintf("boundary=%s\n\n", boundary))
		buf.WriteString(fmt.Sprintf("--%s\n", boundary))
		buf.WriteString("Content-Type: text/plain; charset=utf-8\n\n")
		writeQuotedPrintable(&buf, m.PlainText)
		buf.WriteString(fmt.Sprintf("\n--%s\n", boundary))
		buf.WriteString("Content-Type: text/html; charset=utf-8\n\n")
		writeQuotedPrintable(&buf, m.HTML)
		buf.WriteString(fmt.Sprintf("\n--%s--\n", boundary))
	} else if m.HTML != "" {
		// HTML only
		writeQuotedPrintable(&buf, m.HTML)
	} else {
		// Plain-text only
		writeQuotedPrintable(&buf, m.PlainText)
	}

	return buf.String()
}

// ExportAsEMLFile writes the message to a .eml file
func (m *Message) ExportAsEMLFile(filepath string) error {
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create .eml file: %w", err)
	}
	defer file.Close()

	emlContent := m.SerializeToEML()
	if _, err := io.WriteString(file, emlContent); err != nil {
		return fmt.Errorf("failed to write .eml file: %w", err)
	}

	return nil
}

// Helper functions

func generateBoundary() string {
	return fmt.Sprintf("boundary_%d", time.Now().UnixNano())
}

func writeQuotedPrintable(w io.Writer, text string) error {
	qp := quotedprintable.NewWriter(w)
	defer qp.Close()
	_, err := qp.Write([]byte(text))
	return err
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

func emailCSS() string {
	return `
body {
    font-family: Arial, sans-serif;
    line-height: 1.6;
    color: #333;
    background-color: #f9f9f9;
}
.container {
    max-width: 600px;
    margin: 0 auto;
    padding: 20px;
    background-color: #fff;
    border-radius: 5px;
}
h1 {
    color: #d32f2f;
    border-bottom: 2px solid #d32f2f;
    padding-bottom: 10px;
}
.meta {
    color: #666;
    font-size: 12px;
}
.content {
    margin-top: 20px;
}
`
}
