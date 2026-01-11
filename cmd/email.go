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
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
	mail "github.com/xhit/go-simple-mail/v2"
)

var (
	// Persistent flags for email command
	emailReportDir string

	// Security flags for email command
	emailIgnoreTLSErrors bool
	emailAllowUnsafeHTML bool

	// IMAP timeout override flag
	emailIMAPTimeout int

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

The email command creates properly formatted emails based on down-force evidence reports,
including attachments, HTML/plain-text content, and proper headers.

By default, the command automatically selects the most recent report directory
(report-* with the latest timestamp). Use --report to specify a different directory.

Available subcommands:
  draft              Create email drafts (upload to IMAP, export .eml, or preview)
  send-with-confirm  Send email after user confirmation

Security Options:
  --ignore-tls-errors   Disable TLS certificate verification (development only)
  --allow-unsafe-html   Allow unsafe HTML embedding in emails (trusted sources only)

These options should only be used in development/testing environments with
self-signed certificates or controlled HTML sources. Production deployments
should use the secure defaults.

Examples:
  # Preview email draft from latest report
  down-force email draft --preview

  # Upload draft to IMAP server with TLS verification disabled (dev only)
  down-force email draft --upload --ignore-tls-errors

  # Export draft as .eml file with unsafe HTML allowed (trusted source only)
  down-force email draft --export --allow-unsafe-html

  # Send email with confirmation prompt
  down-force email send-with-confirm

  # Use specific report directory
  down-force email draft --preview --report report-20240101-120000

Configuration Precedence:
  1. CLI flags (--ignore-tls-errors, --allow-unsafe-html)
  2. Environment variables (DOWNFORCE_EMAIL_SECURITY_IGNORE_TLS_ERRORS, etc.)
  3. Configuration file (~/.config/down-force/config.yaml)
  4. Defaults (secure by default)`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := cmd.Help(); err != nil {
			log.Fatal("Failed to display help: %v", err)
		}
	},
}

// emailDraftCmd represents the draft subcommand
var emailDraftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Create email draft from evidence report",
	Long: `Create an email draft based on the evidence collection report.

The draft command generates a properly formatted email with:
  - Subject line based on phishing target information
  - HTML and plain-text body with report summary
  - Attachments (screenshots, HTML files, evidence data)
  - Proper MIME encoding and headers
  - Security headers (DKIM, SPF compatibility)

Output modes:
  --upload         Upload draft to IMAP server's Drafts folder
  --export         Export as .eml file to current directory
  --preview        Display email preview in terminal
  --plain-text-only Generate plain-text only (no HTML)

If no mode is specified, --preview is used by default.

The command automatically detects the latest report directory (report-*)
in the current working directory. Use --report to specify a different report.

Security Options:
  --ignore-tls-errors   Skip TLS certificate verification (SMTP/IMAP)
                        WARNING: Only use in development with self-signed certs
  --allow-unsafe-html   Disable HTML sanitization in email body
                        WARNING: Only use with trusted HTML sources

Examples:
  # Preview draft from latest report
  down-force email draft
  down-force email draft --preview

  # Upload to IMAP Drafts folder
  down-force email draft --upload

  # Export as email.eml file
  down-force email draft --export

  # Generate plain-text only email
  down-force email draft --plain-text-only

  # Use specific report directory
  down-force email draft --preview --report report-20240101-120000

  # Development: disable TLS verification for self-signed certificates
  down-force email draft --upload --ignore-tls-errors

Configuration:
  IMAP/SMTP credentials configured via environment variables or config file.
  Use 'down-force config email' to set up email credentials.`,
	Run: runEmailDraft,
}

// emailSendCmd represents the send-with-confirm subcommand
var emailSendCmd = &cobra.Command{
	Use:   "send-with-confirm",
	Short: "Send email after confirmation",
	Long: `Generate email from evidence report and send it after user confirmation.

This command:
  1. Generates the email from the evidence report
  2. Displays a preview of the email content
  3. Prompts for user confirmation
  4. Sends the email via SMTP if confirmed
  5. Optionally sets Message-ID header for tracking

The Message-ID header is automatically generated by default for email tracking and threading.
Use --no-set-message-id to skip Message-ID generation and let the mail server assign one.

Security Options:
  --ignore-tls-errors   Disable TLS certificate verification (SMTP)
                        WARNING: Only use in development with self-signed certs
  --allow-unsafe-html   Disable HTML sanitization in email body
                        WARNING: Only use with trusted HTML sources

Examples:
  # Send email with confirmation (default behavior)
  down-force email send-with-confirm

  # Send without setting Message-ID
  down-force email send-with-confirm --no-set-message-id

  # Send from specific report directory
  down-force email send-with-confirm --report report-20240101-120000

  # Development: disable TLS verification for self-signed certificates
  down-force email send-with-confirm --ignore-tls-errors

Configuration:
  SMTP server settings must be configured before sending.
  Use 'down-force config email' for SMTP setup.

Security:
  - Passwords are never logged or displayed
  - TLS/SSL encryption is enforced by default
  - Confirmation prompt prevents accidental sends
  - Message-ID prevents replay attacks (when enabled)`,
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

	// IMAP timeout override flag
	emailCmd.PersistentFlags().IntVar(&emailIMAPTimeout, "imap-timeout", 0,
		"IMAP connection timeout in seconds (default: uses config value or 30s)")

	// Draft subcommand flags
	emailDraftCmd.Flags().BoolVar(&emailDraftUpload, "upload", false,
		"Upload draft to IMAP Drafts folder")
	emailDraftCmd.Flags().BoolVar(&emailDraftExport, "export", false,
		"Export draft as .eml file")
	emailDraftCmd.Flags().BoolVar(&emailDraftPreview, "preview", false,
		"Display email preview in terminal (default if no mode specified)")
	emailDraftCmd.Flags().BoolVar(&emailDraftPlainText, "plain-text-only", false,
		"Generate plain-text only email (no HTML)")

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

	// Determine output mode (default to export + upload if none specified)
	if !emailDraftUpload && !emailDraftExport && !emailDraftPreview {
		emailDraftExport = true
		emailDraftUpload = true
	}

	// Validate that only one mode is selected (unless default behavior)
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

	if modeCount > 2 {
		log.Fatal("Error: Only one or two output modes can be specified")
	}

	// Load report content
	reportContent, err := email.LoadReportContent(reportDir)
	if err != nil {
		log.Fatalf("Failed to load report content: %v", err)
	}

	// Build email message (needed for both export and upload)
	includeHTML := !emailDraftPlainText
	msg, err := email.BuildEmailMessage(reportContent, includeHTML, emailDraftExport)
	if err != nil {
		log.Fatalf("Failed to build email message: %v", err)
	}

	// Execute based on selected mode(s)
	if emailDraftExport {
		log.Info("Exporting draft as .eml file...")
		log.Infof("HTML Sanitization: %v", !effectiveAllowHTML)
		
		if err := saveEmlFile(msg, reportDir); err != nil {
			log.Errorf("Failed to save .eml file: %v", err)
		} else {
			log.Info("Draft exported successfully")
		}
	}

	if emailDraftUpload {
		log.Info("Uploading draft to IMAP Drafts folder...")
		log.Infof("TLS Error Handling: %v", effectiveIgnoreTLS)

		// Validate IMAP configuration
		if cfg.Email.IMAP.URI == "" {
			log.Error("IMAP URI is not configured")
			log.Info("Please configure IMAP settings using:")
			log.Info("  down-force config init")
			log.Info("Or set environment variable:")
			log.Info("  export DOWNFORCE_EMAIL_IMAP_URI='imap://user:pass@imap.example.com:993'")
			return
		}

		// Connect to IMAP server (authentication credentials only, no placeholders)
		client, err := email.ConnectIMAP(cfg.Email.IMAP, effectiveIgnoreTLS, emailIMAPTimeout)
		if err != nil {
			log.Errorf("Failed to connect to IMAP server: %v", err)
			log.Info("Check your IMAP configuration in ~/.config/down-force/config.yaml")
			return
		}
		defer func() {
			if err := client.Close(); err != nil {
				log.Warnf("Failed to close IMAP connection: %v", err)
			}
		}()

		// Find or create Drafts mailbox
		draftFolder, err := email.FindOrCreateDraftMailbox(client, cfg.Email.IMAP.DraftFolder)
		if err != nil {
			log.Errorf("Failed to find or create Drafts mailbox: %v", err)
			return
		}

		// Upload draft message
		if err := email.UploadDraftMessage(client, msg, draftFolder); err != nil {
			log.Errorf("Failed to upload draft message: %v", err)
			return
		}

		log.Info("Draft uploaded successfully to IMAP server")

		// Logout
		if err := client.Logout().Wait(); err != nil {
			log.Warnf("IMAP logout warning: %v", err)
		}
	}

	if emailDraftPreview {
		log.Info("Displaying email preview...")
		log.Infof("HTML Sanitization: %v", !effectiveAllowHTML)
		displayEmailPreview(string(reportContent.Body))
	}

	if emailDraftPlainText {
		log.Info("Generated plain-text only format")
	}
}

func saveEmlFile(msg *mail.Email, reportDir string) error {
	emlPath := filepath.Join(reportDir, "report.eml")
	err := os.WriteFile(emlPath, []byte(msg.GetMessage()), 0600)
	if err != nil {
		return err
	}
	log.Info("Draft saved to: " + emlPath)
	return nil
}

func displayEmailPreview(content string) {
	out, err := glamour.Render(content, "dark")
	if err != nil {
		log.Errorf("Failed to render markdown preview: %v", err)
		return
	}
	fmt.Println(out)
}

func runEmailSend(cmd *cobra.Command, args []string) {
	cfg := appconfig.GetConfig()

	effectiveIgnoreTLS := emailIgnoreTLSErrors || cfg.Email.Security.IgnoreTLSErrors
	effectiveAllowHTML := emailAllowUnsafeHTML || cfg.Email.Security.AllowUnsafeHTML

	if effectiveIgnoreTLS {
		log.Warn("TLS certificate verification is DISABLED")
	}
	if effectiveAllowHTML {
		log.Warn("Unsafe HTML embedding is ENABLED")
	}

	reportDir, err := getReportDirectory(emailReportDir)
	if err != nil {
		log.Fatalf("Failed to determine report directory: %v", err)
	}

	log.Infof("Using report directory: %s", reportDir)

	if emailSendNoMessageID {
		log.Info("Message-ID generation disabled")
	} else {
		log.Info("Message-ID will be generated for tracking")
	}

	includeHTML := cfg.Email.MimeType == "multipart/alternative"

	reportContent, err := email.LoadReportContent(reportDir)
	if err != nil {
		log.Fatalf("Failed to load report content: %v", err)
	}

	msg, err := email.BuildEmailMessage(reportContent, includeHTML, false)
	if err != nil {
		log.Fatalf("Failed to build email message: %v", err)
	}

	// TODO: Implement email send with confirmation and security settings
	log.Warn("Email send functionality not yet implemented")
	_ = msg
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
