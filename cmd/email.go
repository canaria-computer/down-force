/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/canaria-computer/down-force/internal/email"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	// Persistent flags for email command
	emailReportDir string

	// Security flags for email command
	emailIgnoreTLSErrors bool
	emailAllowUnsafeHTML bool

	// Flags for draft subcommand
	emailDraftUpload    bool
	emailDraftExport    bool
	emailDraftPreview   bool
	emailDraftPlainText bool

	// Flags for send-with-confirm subcommand
	emailSendNoMessageID bool
)

// emailCmd represents the email command
var emailCmd = &cobra.Command{
	Use:   "email",
	Short: "Generate and send emails based on evidence reports",
	Long: `Generate emails from evidence collection reports and send them via SMTP or export as .eml files.

The email command generates a single email message from evidence reports and can:
  1. Export as .eml file (--export) - save to disk
  2. Upload to IMAP (--upload) - save to Drafts folder
  3. Send via SMTP (send-with-confirm) - deliver directly

All output methods use the same underlying message generation logic, ensuring
consistent email formatting and content regardless of delivery method.

By default, the command automatically selects the most recent report directory
(report-* with the latest timestamp). Use --report to specify a different directory.

Available subcommands:
  draft              Create email from report (--export, --upload, --preview)
  send-with-confirm  Generate and send email after user confirmation

Security Options:
  --ignore-tls-errors   Disable TLS certificate verification (development only)
  --allow-unsafe-html   Allow unsafe HTML embedding in emails (trusted sources only)

These options should only be used in development/testing environments with
self-signed certificates or controlled HTML sources. Production deployments
should use the secure defaults.

Examples:
  # Preview email draft from latest report
  down-force email draft --preview

  # Export as .eml file
  down-force email draft --export

  # Upload to IMAP Drafts folder
  down-force email draft --upload

  # Send email via SMTP with confirmation
  down-force email send-with-confirm

  # Use specific report directory
  down-force email draft --export --report report-20240101-120000

Configuration Precedence:
  1. CLI flags (--ignore-tls-errors, --allow-unsafe-html)
  2. Environment variables (DOWNFORCE_EMAIL_SECURITY_*)
  3. Configuration file (~/.config/down-force/config.yaml)
  4. Defaults (secure by default)`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

// emailDraftCmd represents the draft subcommand
var emailDraftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Create email draft from evidence report",
	Long: `Create an email message from an evidence report.

The message is generated with:
  - Subject line based on target information
  - HTML and plain-text versions
  - Attachments (screenshots, HTML snapshots)
  - Proper MIME encoding and headers

Output modes (choose one):
  --export        Save as .eml file (RFC 2822 format) to current directory
  --upload        Upload to IMAP server's Drafts folder (requires config)
  --preview       Display email preview in terminal (default)

Content options:
  --plain-text-only  Generate plain-text only (no HTML version)

Security Options:
  --ignore-tls-errors   Skip TLS verification for IMAP (development only)
  --allow-unsafe-html   Disable HTML sanitization (trusted sources only)

Examples:
  # Preview email from latest report
  down-force email draft
  down-force email draft --preview

  # Save as .eml file to disk
  down-force email draft --export

  # Upload to IMAP Drafts folder
  down-force email draft --upload

  # Export plain-text only
  down-force email draft --export --plain-text-only

  # Use specific report
  down-force email draft --export --report report-20240101-120000

Configuration:
  IMAP credentials needed for --upload. Set via:
  - ~/.config/down-force/config.yaml
  - DOWNFORCE_EMAIL_IMAP_URI environment variable`,
	Run: runEmailDraft,
}

// emailSendCmd represents the send-with-confirm subcommand
var emailSendCmd = &cobra.Command{
	Use:   "send-with-confirm",
	Short: "Generate and send email via SMTP after confirmation",
	Long: `Generate an email message from a report and send it via SMTP.

This command:
  1. Generates the email using the same logic as 'draft'
  2. Displays a preview for review
  3. Prompts for user confirmation before sending
  4. Sends via SMTP if confirmed

Message-ID Handling:
  By default, a Message-ID is generated for email tracking and threading.
  Use --no-set-message-id to skip and let the mail server assign one.

Security Options:
  --ignore-tls-errors   Skip TLS verification for SMTP (development only)
  --allow-unsafe-html   Disable HTML sanitization (trusted sources only)

Examples:
  # Send with confirmation prompt
  down-force email send-with-confirm

  # Send without Message-ID
  down-force email send-with-confirm --no-set-message-id

  # From specific report
  down-force email send-with-confirm --report report-20240101-120000

Configuration:
  SMTP server settings required:
  - ~/.config/down-force/config.yaml
  - DOWNFORCE_EMAIL_SMTP_URI environment variable

Security:
  - Passwords never logged or displayed
  - TLS encryption enforced by default
  - User confirmation required before send
  - Message-ID prevents replay when enabled`,
	Run: runEmailSend,
}

func init() {
	rootCmd.AddCommand(emailCmd)
	emailCmd.AddCommand(emailDraftCmd)
	emailCmd.AddCommand(emailSendCmd)

	// Persistent flags (available to all email subcommands)
	emailCmd.PersistentFlags().StringVar(&emailReportDir, "report", "",
		"Report directory to use (default: latest report-* directory)")

	// Security flags (available to all email subcommands)
	emailCmd.PersistentFlags().BoolVar(&emailIgnoreTLSErrors, "ignore-tls-errors", false,
		"Disable TLS certificate verification (DEVELOPMENT ONLY - insecure)")
	emailCmd.PersistentFlags().BoolVar(&emailAllowUnsafeHTML, "allow-unsafe-html", false,
		"Allow unsafe HTML embedding without sanitization (DEVELOPMENT ONLY - XSS risk)")

	// Draft subcommand flags
	emailDraftCmd.Flags().BoolVar(&emailDraftUpload, "upload", false,
		"Upload draft to IMAP Drafts folder")
	emailDraftCmd.Flags().BoolVar(&emailDraftExport, "export", false,
		"Export draft as .eml file to current directory")
	emailDraftCmd.Flags().BoolVar(&emailDraftPreview, "preview", false,
		"Display email preview in terminal (default if no mode specified)")
	emailDraftCmd.Flags().BoolVar(&emailDraftPlainText, "plain-text-only", false,
		"Generate plain-text only email (no HTML version)")

	// Send subcommand flags
	emailSendCmd.Flags().BoolVar(&emailSendNoMessageID, "no-set-message-id", false,
		"Skip Message-ID generation (let server assign)")
}

func runEmailDraft(cmd *cobra.Command, args []string) {
	// Load application configuration
	cfg := appconfig.GetConfig()

	// Apply security settings (CLI flags override config file)
	effectiveIgnoreTLS := emailIgnoreTLSErrors || cfg.Email.Security.IgnoreTLSErrors
	effectiveAllowHTML := emailAllowUnsafeHTML || cfg.Email.Security.AllowUnsafeHTML

	// Display security configuration
	if effectiveIgnoreTLS {
		log.Warn("TLS certificate verification is DISABLED")
	}
	if effectiveAllowHTML {
		log.Warn("Unsafe HTML embedding is ENABLED")
	}

	// Determine report directory
	reportDir, err := getReportDirectory(emailReportDir)
	if err != nil {
		log.Fatalf("Failed to determine report directory: %v", err)
	}

	log.Infof("Using report directory: %s", reportDir)

	// Determine output mode (default to preview if none specified)
	if !emailDraftUpload && !emailDraftExport && !emailDraftPreview {
		emailDraftPreview = true
	}

	// Validate that only one mode is selected
	modeCount := 0
	if emailDraftUpload {
		modeCount++
	}
	if emailDraftExport {
		modeCount++
	}
	if emailDraftPreview {
		modeCount++
	}

	if modeCount > 1 {
		log.Fatal("Error: Only one output mode can be specified (--upload, --export, or --preview)")
	}

	// Configure message generation
	msgConfig := &email.EmailMessageConfig{
		From:            cfg.Email.IMAP.URI, // TODO: parse From address from config
		To:              "",                  // TODO: determine recipient
		PlainTextOnly:   emailDraftPlainText,
		NoSetMessageID:  true,                // drafts don't need Message-ID by default
		AllowUnsafeHTML: effectiveAllowHTML,
	}

	// Generate email message
	msg, err := email.BuildEmailMessage(reportDir, msgConfig)
	if err != nil {
		log.Fatalf("Failed to generate email message: %v", err)
	}

	// Output based on selected mode
	if emailDraftExport {
		if err := exportEmailAsEML(msg); err != nil {
			log.Fatalf("Failed to export email: %v", err)
		}
	} else if emailDraftUpload {
		if err := uploadEmailDraft(msg, reportDir, effectiveIgnoreTLS); err != nil {
			log.Fatalf("Failed to upload draft: %v", err)
		}
	} else if emailDraftPreview {
		if err := previewEmailMessage(msg); err != nil {
			log.Fatalf("Failed to display preview: %v", err)
		}
	}
}

func runEmailSend(cmd *cobra.Command, args []string) {
	// Load application configuration
	cfg := appconfig.GetConfig()

	// Apply security settings (CLI flags override config file)
	effectiveIgnoreTLS := emailIgnoreTLSErrors || cfg.Email.Security.IgnoreTLSErrors
	effectiveAllowHTML := emailAllowUnsafeHTML || cfg.Email.Security.AllowUnsafeHTML

	// Display security configuration
	if effectiveIgnoreTLS {
		log.Warn("TLS certificate verification is DISABLED")
	}
	if effectiveAllowHTML {
		log.Warn("Unsafe HTML embedding is ENABLED")
	}

	// Determine report directory
	reportDir, err := getReportDirectory(emailReportDir)
	if err != nil {
		log.Fatalf("Failed to determine report directory: %v", err)
	}

	log.Infof("Using report directory: %s", reportDir)

	// Configure message generation
	msgConfig := &email.EmailMessageConfig{
		From:            cfg.Email.IMAP.URI, // TODO: parse From address from config
		To:              "",                  // TODO: determine recipient
		PlainTextOnly:   false,
		NoSetMessageID:  emailSendNoMessageID,
		AllowUnsafeHTML: effectiveAllowHTML,
	}

	// Generate email message
	msg, err := email.BuildEmailMessage(reportDir, msgConfig)
	if err != nil {
		log.Fatalf("Failed to generate email message: %v", err)
	}

	// Send with confirmation
	if err := sendEmailWithConfirm(msg, reportDir, effectiveIgnoreTLS); err != nil {
		log.Fatalf("Failed to send email: %v", err)
	}
}

// exportEmailAsEML exports the generated message as an .eml file
// This method handles file I/O for the --export flag
func exportEmailAsEML(msg *email.Message) error {
	// Generate default filename with timestamp
	filename := fmt.Sprintf("evidence-report-%d.eml", time.Now().Unix())

	log.Infof("Exporting email to %s", filename)

	if err := msg.ExportAsEMLFile(filename); err != nil {
		return err
	}

	log.Infof("Email exported successfully to %s", filename)
	return nil
}

// uploadEmailDraft uploads the generated message to IMAP Drafts folder
// This method handles IMAP protocol for the --upload flag
func uploadEmailDraft(msg *email.Message, reportDir string, ignoreTLSErrors bool) error {
	log.Info("Uploading draft to IMAP Drafts folder...")
	log.Infof("TLS verification: %v", !ignoreTLSErrors)

	// TODO: Implement IMAP connection and upload
	// 1. Connect to IMAP server using config credentials
	// 2. Select Drafts folder
	// 3. Append message using msg.SerializeToEML()
	// 4. Handle TLS certificate verification based on ignoreTLSErrors flag

	log.Warn("IMAP upload not yet implemented")
	return fmt.Errorf("IMAP upload functionality not yet implemented")
}

// previewEmailMessage displays the generated message in the terminal
// This method handles terminal output for the --preview flag
func previewEmailMessage(msg *email.Message) error {
	log.Info("Displaying email preview...")

	// TODO: Implement terminal preview
	// Display email headers and formatted content

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("EMAIL PREVIEW")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("From: %s\n", msg.From)
	fmt.Printf("To: %s\n", msg.To)
	fmt.Printf("Subject: %s\n", msg.Subject)
	fmt.Printf("Date: %s\n", msg.Date.Format(time.RFC1123Z))
	if msg.MessageID != "" {
		fmt.Printf("Message-ID: %s\n", msg.MessageID)
	}
	fmt.Printf("Content-Type: %s\n", msg.ContentType)
	fmt.Println(strings.Repeat("-", 60))

	if msg.HTML != "" {
		fmt.Println("[HTML VERSION]")
		fmt.Println(msg.HTML)
		fmt.Println()
	}

	if msg.PlainText != "" {
		fmt.Println("[PLAIN TEXT VERSION]")
		fmt.Println(msg.PlainText)
	}

	if len(msg.Attachments) > 0 {
		fmt.Println("\n[ATTACHMENTS]")
		for _, att := range msg.Attachments {
			fmt.Printf("  - %s (%s, %d bytes)\n", att.Filename, att.MimeType, len(att.Data))
		}
	}

	fmt.Println(strings.Repeat("=", 60))
	return nil
}

// sendEmailWithConfirm sends the generated message via SMTP after user confirmation
// This method handles SMTP protocol and user interaction for send-with-confirm
func sendEmailWithConfirm(msg *email.Message, reportDir string, ignoreTLSErrors bool) error {
	log.Info("Email ready to send. Please review the message.")
	log.Infof("TLS verification: %v", !ignoreTLSErrors)

	// TODO: Implement user confirmation prompt
	// 1. Display email preview
	// 2. Prompt user for confirmation
	// 3. Connect to SMTP server
	// 4. Send message using msg.SerializeToEML()
	// 5. Handle TLS certificate verification

	log.Warn("SMTP send functionality not yet implemented")
	return fmt.Errorf("SMTP send functionality not yet implemented")
}

// getReportDirectory determines which report directory to use
// If reportDir is specified, use that. Otherwise, find the latest report-* directory.
func getReportDirectory(reportDir string) (string, error) {
	if reportDir != "" {
		// User specified a directory
		return reportDir, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		log.Error("Failed to get current working directory: %v", err)
		return "", err
	}
	entries, err := os.ReadDir(cwd)
	if err != nil {
		log.Error("Failed to read current working directory: %v", err)
		return "", err
	}
	var reportDirs []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "report-") {
			hasFile, err := hasAnyFile(entry.Name())
			if err != nil {
				log.Error("Failed to check if directory is empty: %v", err)
				return "", err
			}
			if hasFile {
				reportDirs = append(reportDirs, entry.Name())
			}
		}
	}
	if len(reportDirs) > 0 {
		sort.Strings(reportDirs)
		latestDir := reportDirs[len(reportDirs)-1]
		return latestDir, nil
	}
	log.Error("No report directory found")
	return "", fmt.Errorf("no report directory found")
}

func hasAnyFile(dirPath string) (bool, error) {
	var fileFound bool

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			fileFound = true
			return filepath.SkipDir
		}

		return nil
	})

	if err == filepath.SkipDir {
		err = nil
	}

	return fileFound, err
}

// Helper for time package
import "time"
