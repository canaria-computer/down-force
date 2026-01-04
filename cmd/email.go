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

// EmailMessage represents a complete email with headers and body.
// It is the core data structure passed between message creation and output handlers.
type EmailMessage struct {
	// Headers contains the email headers (To, From, Subject, etc.)
	Headers map[string]string

	// Body contains the complete message body (MIME-encoded if multipart)
	Body []byte

	// MimeType indicates the content type (text/plain or multipart/alternative)
	MimeType string

	// HasAttachments indicates whether the message includes attachments
	HasAttachments bool
}

// EmailBuilder defines the contract for email message composition.
// External implementations handle payload assembly, MD processing, and attachments.
type EmailBuilder interface {
	// BuildMessage creates an EmailMessage from report data.
	// Implementations handle:
	// - Markdown file processing and HTML conversion
	// - Attachment collection and encoding
	// - Header assembly (To, From, Subject, etc.)
	// - MIME payload construction
	// - Security option application (HTML sanitization, etc.)
	BuildMessage(reportDir string, opts BuildOptions) (*EmailMessage, error)
}

// BuildOptions contains options that affect message creation.
type BuildOptions struct {
	// PlainTextOnly suppresses HTML body generation
	PlainTextOnly bool

	// IgnoreTLSErrors indicates security configuration (for context, not for message building)
	IgnoreTLSErrors bool

	// AllowUnsafeHTML indicates if HTML should be sanitized
	AllowUnsafeHTML bool

	// SetMessageID determines whether to generate a Message-ID header
	SetMessageID bool
}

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
		cmd.Help()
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

// BuildEmailMessage orchestrates the creation of an email message from a report.
// It coordinates with an EmailBuilder implementation to construct the message,
// then returns the complete EmailMessage ready for output.
//
// This function is responsible for:
// - Orchestrating message creation
// - Passing configuration and options to the builder
// - Returning a complete, ready-to-use EmailMessage
//
// This function is NOT responsible for:
// - Payload assembly details
// - Markdown/attachment processing (delegated to builder)
// - Output format specifics
// - Transmission/storage mechanics
func BuildEmailMessage(reportDir string, builder EmailBuilder, opts BuildOptions) (*EmailMessage, error) {
	if reportDir == "" {
		return nil, fmt.Errorf("report directory is required")
	}
	if builder == nil {
		return nil, fmt.Errorf("email builder is required")
	}

	log.Debugf("Building email message from report: %s", reportDir)

	// Delegate message construction to builder implementation
	message, err := builder.BuildMessage(reportDir, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build email message: %w", err)
	}

	if message == nil {
		return nil, fmt.Errorf("builder returned nil message")
	}

	log.Debugf("Email message built successfully (MIME: %s, Attachments: %v)",
		message.MimeType, message.HasAttachments)

	return message, nil
}

// saveEMLFile outputs an EmailMessage to an .eml file.
// It is responsible for:
// - Writing message to file system
// - Formatting as RFC 5322 email
// - Reporting file creation status
//
// It is NOT responsible for:
// - Message creation/validation
// - Header/payload assembly
// - Output directory creation (caller's responsibility)
func saveEMLFile(message *EmailMessage, outputDir string) (string, error) {
	if message == nil {
		return "", fmt.Errorf("email message is required")
	}

	filePath := filepath.Join(outputDir, "email.eml")

	log.Infof("Saving email to file: %s", filePath)

	// TODO: Implement RFC 5322 formatting and file writing
	// - Format headers from message.Headers
	// - Write message.Body
	// - Handle file permissions

	log.Warn(".eml file writing not yet implemented")
	return filePath, nil
}

// uploadDraft uploads an EmailMessage to an IMAP Drafts folder.
// It is responsible for:
// - IMAP connection management
// - Authentication and folder selection
// - Message transmission to server
// - Connection cleanup
//
// It is NOT responsible for:
// - Message creation/validation
// - Header/payload assembly
// - TLS verification logic (delegates to connection layer)
func uploadDraft(message *EmailMessage, cfg *appconfig.AppConfig) error {
	if message == nil {
		return fmt.Errorf("email message is required")
	}
	if cfg == nil {
		return fmt.Errorf("config is required")
	}

	log.Infof("Uploading draft to IMAP server: %s", cfg.Email.IMAP.URI)

	// TODO: Implement IMAP upload
	// - Parse IMAP URI
	// - Establish connection (respect cfg.Email.Security.IgnoreTLSErrors)
	// - Authenticate
	// - Select draft folder (cfg.Email.IMAP.DraftFolder)
	// - Append message
	// - Close connection

	log.Warn("IMAP upload not yet implemented")
	return nil
}

// previewEmailMessage displays an EmailMessage to the terminal.
// It is responsible for:
// - Formatting message for human readability
// - Terminal output
// - Sensitive data handling (e.g., not showing auth tokens)
//
// It is NOT responsible for:
// - Message creation/validation
// - RFC 5322 compliance
// - File/network I/O
func previewEmailMessage(message *EmailMessage) error {
	if message == nil {
		return fmt.Errorf("email message is required")
	}

	log.Infof("Displaying email preview")

	// TODO: Implement preview formatting
	// - Print headers in readable format
	// - Display body (truncate if large)
	// - Show attachment list
	// - Format for terminal width

	log.Warn("Preview formatting not yet implemented")
	fmt.Println("\nEmail Headers:")
	fmt.Println("(preview formatting not yet implemented)")
	fmt.Println("\nEmail Body:")
	fmt.Println("(preview formatting not yet implemented)")
	return nil
}

// sendEmail transmits an EmailMessage via SMTP after user confirmation.
// It is responsible for:
// - User confirmation prompt
// - SMTP connection management
// - Authentication
// - Message transmission
// - Connection cleanup and error handling
//
// It is NOT responsible for:
// - Message creation/validation
// - Header/payload assembly
// - TLS verification logic (delegates to connection layer)
func sendEmail(message *EmailMessage, cfg *appconfig.AppConfig) error {
	if message == nil {
		return fmt.Errorf("email message is required")
	}
	if cfg == nil {
		return fmt.Errorf("config is required")
	}

	log.Infof("Preparing to send email via SMTP: %s", cfg.Email.SMTP.URI)

	// TODO: Implement user confirmation
	// - Display message preview
	// - Prompt for confirmation
	// - Handle cancellation

	// TODO: Implement SMTP send
	// - Parse SMTP URI
	// - Establish connection (respect cfg.Email.Security.IgnoreTLSErrors)
	// - Authenticate
	// - Send message
	// - Handle delivery status
	// - Close connection

	log.Warn("SMTP send not yet implemented")
	return nil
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

	// Prepare build options
	buildOpts := BuildOptions{
		PlainTextOnly:   emailDraftPlainText,
		IgnoreTLSErrors: effectiveIgnoreTLS,
		AllowUnsafeHTML: effectiveAllowHTML,
		SetMessageID:    false, // drafts don't need Message-ID
	}

	// TODO: Get EmailBuilder implementation
	// For now, this is a placeholder - the builder will be injected or created here
	// var builder EmailBuilder = NewEmailBuilder()  // To be implemented

	// TODO: BuildEmailMessage call would go here
	// message, err := BuildEmailMessage(reportDir, builder, buildOpts)

	// Execute based on selected mode
	if emailDraftUpload {
		log.Info("Uploading draft to IMAP Drafts folder...")
		// TODO: Call uploadDraft(message, cfg)
		log.Warn("IMAP upload not yet implemented")
	} else if emailDraftExport {
		log.Info("Exporting draft as .eml file...")
		// TODO: Call saveEMLFile(message, ".")
		log.Warn(".eml export not yet implemented")
	} else if emailDraftPreview {
		log.Info("Displaying email preview...")
		// TODO: Call previewEmailMessage(message)
		log.Warn("Preview display not yet implemented")
	}

	fmt.Printf("\nReport directory: %s\n", reportDir)
	fmt.Printf("Ignore TLS Errors: %v\n", effectiveIgnoreTLS)
	fmt.Printf("Allow Unsafe HTML: %v\n", effectiveAllowHTML)
	fmt.Printf("Plain Text Only: %v\n", emailDraftPlainText)
	fmt.Println("Email draft functionality ready for implementation.")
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

	// Prepare build options
	buildOpts := BuildOptions{
		PlainTextOnly:   false,
		IgnoreTLSErrors: effectiveIgnoreTLS,
		AllowUnsafeHTML: effectiveAllowHTML,
		SetMessageID:    !emailSendNoMessageID,
	}

	if emailSendNoMessageID {
		log.Info("Message-ID generation disabled")
	} else {
		log.Info("Message-ID will be generated for tracking")
	}

	// TODO: Get EmailBuilder implementation
	// var builder EmailBuilder = NewEmailBuilder()  // To be implemented

	// TODO: BuildEmailMessage call would go here
	// message, err := BuildEmailMessage(reportDir, builder, buildOpts)

	// TODO: Call sendEmail(message, cfg)
	log.Warn("Email send functionality not yet implemented")

	fmt.Printf("\nReport directory: %s\n", reportDir)
	fmt.Printf("Ignore TLS Errors: %v\n", effectiveIgnoreTLS)
	fmt.Printf("Allow Unsafe HTML: %v\n", effectiveAllowHTML)
	fmt.Println("Email send-with-confirm functionality ready for implementation.")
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
