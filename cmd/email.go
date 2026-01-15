/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/canaria-computer/down-force/internal/email"
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
	mail "github.com/xhit/go-simple-mail/v2"
)

var (
	emailReportDir string

	emailIgnoreTLSErrors bool
	emailAllowUnsafeHTML bool

	emailIMAPTimeout int
	emailSMTPTimeout int

	emailDraftUpload    bool
	emailDraftExport    bool
	emailDraftPreview   bool
	emailDraftPlainText bool

	emailSendNoMessageID bool
	emailSendNoConfirm   bool

	emailResendEditRecipients bool
	emailResendRegenerateID   bool
)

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
  resend             Resend a previously saved .eml file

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

var emailSendCmd = &cobra.Command{
	Use:   "send-with-confirm",
	Short: "Send email after confirmation",
	Long: `Generate email from evidence report and send it after user confirmation.

This command supports two input modes:

1. Interactive Mode (default):
   - Prompts for recipients using an interactive form
   - From/Reply-To are pre-filled from config (skippable but navigable)
   - To/CC/BCC support multiple addresses (one per line or semicolon-separated)
   - Displays email preview before sending
   - Requires user confirmation before sending

2. Stdin Mode (for CI/automation):
   - Detects piped input automatically
   - Reads recipients in format: to:addr@example.com (one per line)
   - Supported prefixes: to:, cc:, bcc:
   - Skips confirmation prompt automatically
   - Example:
       echo -e "to:user@example.com\ncc:other@example.com" | down-force email send-with-confirm

The Message-ID header is automatically generated by default for email tracking and threading.
Use --no-set-message-id to skip Message-ID generation and let the mail server assign one.

If sending fails, the email is automatically saved as report.eml in the report directory.
Use the 'resend' subcommand to retry sending the saved .eml file.

Flags:
  --no-confirm            Skip confirmation prompt (stdin mode auto-skips)
  --no-set-message-id     Skip Message-ID generation
  --smtp-timeout <sec>    SMTP connection timeout (default: config or 30s)

Security Options:
  --ignore-tls-errors   Disable TLS certificate verification (SMTP)
                        WARNING: Only use in development with self-signed certs
  --allow-unsafe-html   Disable HTML sanitization in email body
                        WARNING: Only use with trusted HTML sources

Examples:
  # Interactive mode (default)
  down-force email send-with-confirm

  # Stdin mode for CI/automation
  echo "to:user@example.com" | down-force email send-with-confirm

  # Stdin mode with heredoc (multiple recipients)
  down-force email send-with-confirm <<EOF
  to:user1@example.com
  to:user2@example.com
  cc:manager@example.com
  bcc:archive@example.com
  EOF

  # Send without confirmation prompt
  down-force email send-with-confirm --no-confirm

  # Send without setting Message-ID
  down-force email send-with-confirm --no-set-message-id

  # Send from specific report directory
  down-force email send-with-confirm --report report-20240101-120000

  # Development: disable TLS verification for self-signed certificates
  down-force email send-with-confirm --ignore-tls-errors

Configuration:
  SMTP server settings must be configured before sending.
  Use 'down-force config init' for SMTP setup.

Security:
  - Passwords are never logged or displayed
  - TLS/SSL encryption is enforced by default
  - Confirmation prompt prevents accidental sends (interactive mode)
  - Message-ID prevents replay attacks (when enabled)`,
	Run: runEmailSend,
}

var emailResendCmd = &cobra.Command{
	Use:   "resend <eml-file>",
	Short: "Resend a previously saved .eml file",
	Long: `Resend an email from a previously saved .eml file.

This command loads an existing .eml file (typically report.eml from a failed send)
and attempts to resend it via SMTP.

Options:
  --edit-recipients        Interactively edit recipients before sending
  --regenerate-message-id  Generate a new Message-ID (default: keep original)
  --no-confirm            Skip confirmation prompt

By default, the original recipients and Message-ID are preserved.
Use --edit-recipients to modify the recipient list interactively.
Use --regenerate-message-id to create a new Message-ID for the resend.

Security Options:
  --ignore-tls-errors   Disable TLS certificate verification (SMTP)
                        WARNING: Only use in development with self-signed certs

Examples:
  # Resend with original recipients and Message-ID
  down-force email resend report-20240101-120000/report.eml

  # Resend with edited recipients
  down-force email resend report.eml --edit-recipients

  # Resend with new Message-ID
  down-force email resend report.eml --regenerate-message-id

  # Resend with all modifications
  down-force email resend report.eml --edit-recipients --regenerate-message-id

Configuration:
  SMTP server settings must be configured before sending.
  Use 'down-force config email' for SMTP setup.`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeEMLFileArg,
	Run:               runEmailResend,
}

func init() {
	rootCmd.AddCommand(emailCmd)
	emailCmd.AddCommand(emailDraftCmd)
	emailCmd.AddCommand(emailSendCmd)
	emailCmd.AddCommand(emailResendCmd)

	emailCmd.PersistentFlags().StringVar(&emailReportDir, "report", "",
		"Report directory to use (default: latest report-* directory)")

	emailCmd.PersistentFlags().BoolVar(&emailIgnoreTLSErrors, "ignore-tls-errors", false,
		"Disable TLS certificate verification (DEVELOPMENT ONLY - insecure)")
	emailCmd.PersistentFlags().BoolVar(&emailAllowUnsafeHTML, "allow-unsafe-html", false,
		"Allow unsafe HTML embedding without sanitization (DEVELOPMENT ONLY - XSS risk)")

	emailCmd.PersistentFlags().IntVar(&emailIMAPTimeout, "imap-timeout", 0,
		"IMAP connection timeout in seconds (default: uses config value or 30s)")

	emailCmd.PersistentFlags().IntVar(&emailSMTPTimeout, "smtp-timeout", 0,
		"SMTP connection timeout in seconds (default: uses config value or 30s)")

	emailDraftCmd.Flags().BoolVar(&emailDraftUpload, "upload", false,
		"Upload draft to IMAP Drafts folder")
	emailDraftCmd.Flags().BoolVar(&emailDraftExport, "export", false,
		"Export draft as .eml file")
	emailDraftCmd.Flags().BoolVar(&emailDraftPreview, "preview", false,
		"Display email preview in terminal (default if no mode specified)")
	emailDraftCmd.Flags().BoolVar(&emailDraftPlainText, "plain-text-only", false,
		"Generate plain-text only email (no HTML)")

	emailSendCmd.Flags().BoolVar(&emailSendNoMessageID, "no-set-message-id", false,
		"Skip Message-ID generation (let server assign)")
	emailSendCmd.Flags().BoolVar(&emailSendNoConfirm, "no-confirm", false,
		"Skip confirmation prompt")

	emailResendCmd.Flags().BoolVar(&emailResendEditRecipients, "edit-recipients", false,
		"Interactively edit recipients before sending")
	emailResendCmd.Flags().BoolVar(&emailResendRegenerateID, "regenerate-message-id", false,
		"Generate a new Message-ID (default: keep original)")
	emailResendCmd.Flags().BoolVar(&emailSendNoConfirm, "no-confirm", false,
		"Skip confirmation prompt")
}

func runEmailDraft(cmd *cobra.Command, args []string) {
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

	if !emailDraftUpload && !emailDraftExport && !emailDraftPreview {
		emailDraftExport = true
		emailDraftUpload = true
	}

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

	reportContent, err := email.LoadReportContent(reportDir)
	if err != nil {
		log.Fatalf("Failed to load report content: %v", err)
	}

	includeHTML := !emailDraftPlainText
	msg, err := email.BuildEmailMessage(reportContent, includeHTML, emailDraftExport)
	if err != nil {
		log.Fatalf("Failed to build email message: %v", err)
	}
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

		if cfg.Email.IMAP.URI == "" {
			log.Error("IMAP URI is not configured")
			log.Info("Please configure IMAP settings using:")
			log.Info("  down-force config init")
			log.Info("Or set environment variable:")
			log.Info("  export DOWNFORCE_EMAIL_IMAP_URI='imap://user:pass@imap.example.com:993'")
			return
		}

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

		draftFolder, err := email.FindOrCreateDraftMailbox(client, cfg.Email.IMAP.DraftFolder)
		if err != nil {
			log.Errorf("Failed to find or create Drafts mailbox: %v", err)
			return
		}

		if err := email.UploadDraftMessage(client, msg, draftFolder); err != nil {
			log.Errorf("Failed to upload draft message: %v", err)
			return
		}

		log.Info("Draft uploaded successfully to IMAP server")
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

func previewEmail(msg *mail.Email, recipients email.Recipients, bodyMarkdown string) {
	log.Info("=== Email Preview ===")

	msgStr := msg.GetMessage()
	headers := parseEmailHeaders(msgStr)

	if subject := headers["Subject"]; subject != "" {
		log.Infof("Subject: %s", subject)
	}
	if from := headers["From"]; from != "" {
		log.Infof("From: %s", from)
	}
	if replyTo := headers["Reply-To"]; replyTo != "" {
		log.Infof("Reply-To: %s", replyTo)
	}

	if len(recipients.To) > 0 {
		log.Infof("To: %s", strings.Join(recipients.To, ", "))
	}
	if len(recipients.Cc) > 0 {
		log.Infof("Cc: %s", strings.Join(recipients.Cc, ", "))
	}
	if len(recipients.Bcc) > 0 {
		log.Infof("Bcc: %s", strings.Join(recipients.Bcc, ", "))
	}

	log.Info("")
	out, err := glamour.Render(bodyMarkdown, "dark")
	if err != nil {
		log.Errorf("Failed to render markdown preview: %v", err)
		return
	}
	fmt.Println(out)
}

func parseEmailHeaders(msgStr string) map[string]string {
	headers := make(map[string]string)
	lines := strings.Split(msgStr, "\n")

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			break
		}
		if idx := strings.Index(line, ":"); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			headers[key] = value
		}
	}

	return headers
}

func displayEmailPreview(content string) {
	out, err := glamour.Render(content, "dark")
	if err != nil {
		log.Errorf("Failed to render markdown preview: %v", err)
		return
	}
	fmt.Println(out)
}

func runEmailResend(cmd *cobra.Command, args []string) {
	cfg := appconfig.GetConfig()

	effectiveIgnoreTLS := emailIgnoreTLSErrors || cfg.Email.Security.IgnoreTLSErrors

	if effectiveIgnoreTLS {
		log.Warn("TLS certificate verification is DISABLED")
	}

	emlPath := args[0]
	log.Infof("Loading email from: %s", emlPath)

	msg, recipients, err := email.LoadEmailFromEML(emlPath)
	if err != nil {
		log.Fatalf("Failed to load .eml file: %v", err)
	}

	log.Info("Email loaded successfully")

	if emailResendEditRecipients {
		log.Info("Editing recipients...")
		recipients, _, _, err = promptRecipients()
		if err != nil {
			log.Fatalf("Failed to edit recipients: %v", err)
		}
	}
	if emailResendRegenerateID {
		log.Info("Regenerating Message-ID...")

		msgStr := msg.GetMessage()
		headers := parseEmailHeaders(msgStr)
		fromAddr := headers["From"]

		senderUsername := "user"
		senderDomain := "example.com"
		if fromAddr != "" {
			senderParts := strings.Split(fromAddr, "@")
			if len(senderParts) == 2 {
				senderUsername = senderParts[0]
				senderDomain = senderParts[1]
			}
		}

		subject := headers["Subject"]
		reportID := "RESEND"
		if idx := strings.Index(subject, "#CaseId="); idx > 0 {
			reportID = subject[idx+8:]
			if endIdx := strings.IndexAny(reportID, " ]"); endIdx > 0 {
				reportID = reportID[:endIdx]
			}
		}

		random := generateRandomString(7)
		newMessageID := fmt.Sprintf("<%s#%s%%%s@%s>", senderUsername, reportID, random, senderDomain)
		msg.AddHeader("Message-ID", newMessageID)
		log.Infof("New Message-ID: %s", newMessageID)
	}
	msgStr := msg.GetMessage()
	bodyMarkdown := extractBodyFromMessage(msgStr)

	previewEmail(msg, recipients, bodyMarkdown)
	if !emailSendNoConfirm {
		var confirmed bool
		confirmForm := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Resend Email?").
					Description("Do you want to resend this email now?").
					Value(&confirmed),
			),
		).WithTheme(huh.ThemeDracula())

		if err := confirmForm.Run(); err != nil {
			log.Fatal("Confirmation cancelled")
		}

		if !confirmed {
			log.Info("Email resend cancelled by user")
			return
		}
	}

	// Validate SMTP configuration
	if cfg.Email.SMTP.URI == "" {
		log.Error("SMTP URI is not configured")
		log.Info("Please configure SMTP settings using:")
		log.Info("  down-force config init")
		log.Info("Or set environment variable:")
		log.Info("  export DOWNFORCE_EMAIL_SMTP_URI='smtp://user:pass@smtp.example.com:587'")
		return
	}

	// Create SMTP sender
	log.Info("Connecting to SMTP server...")
	sender, err := email.NewSMTPSender(cfg.Email.SMTP, effectiveIgnoreTLS, emailSMTPTimeout)
	if err != nil {
		log.Fatalf("Failed to create SMTP sender: %v", err)
	}
	defer func() {
		if err := sender.Close(); err != nil {
			log.Warnf("Failed to close SMTP connection: %v", err)
		}
	}()

	// Send email
	log.Info("Sending email...")
	if err := sender.Send(msg, recipients); err != nil {
		log.Errorf("Failed to resend email: %v", err)
		os.Exit(1)
	}

	log.Info("✓ Email resent successfully")
}

func extractBodyFromMessage(msgStr string) string {
	lines := strings.Split(msgStr, "\n")
	bodyStart := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			bodyStart = i + 1
			break
		}
	}

	if bodyStart < 0 || bodyStart >= len(lines) {
		return ""
	}

	return strings.Join(lines[bodyStart:], "\n")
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
	log.Debugf("Email MimeType config: '%s', includeHTML: %v", cfg.Email.MimeType, includeHTML)

	reportContent, err := email.LoadReportContent(reportDir)
	if err != nil {
		log.Fatalf("Failed to load report content: %v", err)
	}

	msg, err := email.BuildEmailMessage(reportContent, includeHTML, false)
	if err != nil {
		log.Fatalf("Failed to build email message: %v", err)
	}

	var recipients email.Recipients
	var fromOverride, replyToOverride string
	stat, _ := os.Stdin.Stat()
	isStdinPipe := (stat.Mode() & os.ModeCharDevice) == 0

	if isStdinPipe {
		log.Info("Reading recipients from stdin...")
		recipients, err = readRecipientsFromStdin()
		if err != nil {
			log.Fatalf("Failed to read recipients from stdin: %v", err)
		}
		emailSendNoConfirm = true
	} else {
		log.Info("Interactive mode: prompting for recipients...")
		recipients, fromOverride, replyToOverride, err = promptRecipients()
		if err != nil {
			log.Fatalf("Failed to prompt for recipients: %v", err)
		}
		if fromOverride != "" {
			msg.SetFrom(fromOverride)
		}
		if replyToOverride != "" {
			msg.SetReplyTo(replyToOverride)
		}
	}

	previewEmail(msg, recipients, string(reportContent.Body))
	if !emailSendNoConfirm {
		var confirmed bool
		confirmForm := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Send Email?").
					Description("Do you want to send this email now?").
					Value(&confirmed),
			),
		).WithTheme(huh.ThemeDracula())

		if err := confirmForm.Run(); err != nil {
			log.Fatal("Confirmation cancelled")
		}

		if !confirmed {
			log.Info("Email send cancelled by user")
			return
		}
	}

	// Validate SMTP configuration
	if cfg.Email.SMTP.URI == "" {
		log.Error("SMTP URI is not configured")
		log.Info("Please configure SMTP settings using:")
		log.Info("  down-force config init")
		log.Info("Or set environment variable:")
		log.Info("  export DOWNFORCE_EMAIL_SMTP_URI='smtp://user:pass@smtp.example.com:587'")
		return
	}

	// Create SMTP sender
	log.Info("Connecting to SMTP server...")
	sender, err := email.NewSMTPSender(cfg.Email.SMTP, effectiveIgnoreTLS, emailSMTPTimeout)
	if err != nil {
		log.Fatalf("Failed to create SMTP sender: %v", err)
	}
	defer func() {
		if err := sender.Close(); err != nil {
			log.Warnf("Failed to close SMTP connection: %v", err)
		}
	}()

	log.Info("Sending email...")
	if err := sender.Send(msg, recipients); err != nil {
		log.Errorf("Failed to send email: %v", err)
		emlPath := filepath.Join(reportDir, "report.eml")
		savedPath, saveErr := email.SaveEmailWithRecipients(msg, recipients, emlPath)
		if saveErr != nil {
			log.Errorf("Failed to save email to .eml file: %v", saveErr)
		} else {
			log.Infof("Email saved to: %s", savedPath)
			log.Info("To resend, use:")
			log.Infof("  down-force email resend %s", savedPath)
		}

		os.Exit(1)
	}

	log.Info("✓ Email sent successfully")
}

func getReportDirectory(reportDir string) (string, error) {
	if reportDir != "" {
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
		if entry.IsDir() {
			// Check if the directory contains Report.md (evidence report directory)
			reportFile := filepath.Join(entry.Name(), "Report.md")
			if _, err := os.Stat(reportFile); err == nil {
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

func readRecipientsFromStdin() (email.Recipients, error) {
	recipients := email.Recipients{}
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return email.Recipients{}, fmt.Errorf("invalid format: %s (expected prefix:email)", line)
		}

		prefix := strings.ToLower(strings.TrimSpace(parts[0]))
		addr := strings.TrimSpace(parts[1])

		if err := utils.ValidateEmailAddress(addr); err != nil {
			return email.Recipients{}, fmt.Errorf("invalid email address '%s': %w", addr, err)
		}

		switch prefix {
		case "to":
			recipients.To = append(recipients.To, addr)
		case "cc":
			recipients.Cc = append(recipients.Cc, addr)
		case "bcc":
			recipients.Bcc = append(recipients.Bcc, addr)
		default:
			return email.Recipients{}, fmt.Errorf("unknown prefix: %s (expected to/cc/bcc)", prefix)
		}
	}

	if err := scanner.Err(); err != nil {
		return email.Recipients{}, fmt.Errorf("error reading stdin: %w", err)
	}

	if err := recipients.Validate(); err != nil {
		return email.Recipients{}, err
	}

	return recipients, nil
}

func promptRecipients() (email.Recipients, string, string, error) {
	cfg := appconfig.GetConfig()
	fromAddr := cfg.Email.From
	if fromAddr == "" {
		fromAddr = cfg.Reporter.Contact.Email
	}
	replyToAddr := cfg.Email.ReplyTo

	reportDir, err := getReportDirectory(emailReportDir)
	if err == nil {
		placeholderCtx, err := utils.NewPlaceholderContextFromReportDir(reportDir)
		if err == nil {
			if fromAddr != "" {
				expandedFrom, err := utils.ExpandAndValidateEmailAddress(fromAddr, placeholderCtx)
				if err == nil {
					fromAddr = expandedFrom
				}
			}
			if replyToAddr != "" {
				expandedReplyTo, err := utils.ExpandAndValidateEmailAddress(replyToAddr, placeholderCtx)
				if err == nil {
					replyToAddr = expandedReplyTo
				}
			}
		}
	}

	var toInput, ccInput, bccInput string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewNote().
				Title("Email Recipients").
				Description("Enter recipient email addresses.\n\n"+
					"- From/Reply-To are pre-filled from config (skippable but navigable)\n"+
					"- To/CC/BCC support multiple addresses (one per line or semicolon-separated)\n"+
					"- At least one recipient (To, CC, or BCC) is required"),

			huh.NewInput().
				Title("From").
				Description("Sender email address (from config)").
				Value(&fromAddr),

			huh.NewInput().
				Title("Reply-To (optional)").
				Description("Reply-To email address (from config)").
				Value(&replyToAddr),

			huh.NewText().
				Title("To").
				Description("Primary recipients (one per line or semicolon-separated)").
				Placeholder("user1@example.com\nuser2@example.com").
				CharLimit(2000).
				Value(&toInput),

			huh.NewText().
				Title("CC (optional)").
				Description("Carbon copy recipients (one per line or semicolon-separated)").
				Placeholder("cc1@example.com;cc2@example.com").
				CharLimit(2000).
				Value(&ccInput),

			huh.NewText().
				Title("BCC (optional)").
				Description("Blind carbon copy recipients (one per line or semicolon-separated)").
				Placeholder("bcc1@example.com\nbcc2@example.com").
				CharLimit(2000).
				Value(&bccInput),
		).Title("Recipients"),
	).WithTheme(huh.ThemeDracula())

	if err := form.Run(); err != nil {
		return email.Recipients{}, "", "", fmt.Errorf("form cancelled: %w", err)
	}

	recipients := email.Recipients{}
	toAddrs := parseMultilineAddresses(toInput)
	for _, addr := range toAddrs {
		if err := utils.ValidateEmailAddress(addr); err != nil {
			return email.Recipients{}, "", "", fmt.Errorf("invalid To address '%s': %w", addr, err)
		}
		recipients.To = append(recipients.To, addr)
	}

	ccAddrs := parseMultilineAddresses(ccInput)
	for _, addr := range ccAddrs {
		if err := utils.ValidateEmailAddress(addr); err != nil {
			return email.Recipients{}, "", "", fmt.Errorf("invalid CC address '%s': %w", addr, err)
		}
		recipients.Cc = append(recipients.Cc, addr)
	}

	bccAddrs := parseMultilineAddresses(bccInput)
	for _, addr := range bccAddrs {
		if err := utils.ValidateEmailAddress(addr); err != nil {
			return email.Recipients{}, "", "", fmt.Errorf("invalid BCC address '%s': %w", addr, err)
		}
		recipients.Bcc = append(recipients.Bcc, addr)
	}

	if err := recipients.Validate(); err != nil {
		return email.Recipients{}, "", "", err
	}

	return recipients, fromAddr, replyToAddr, nil
}

func parseMultilineAddresses(input string) []string {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	var addresses []string
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		parts := strings.Split(line, ";")
		for _, part := range parts {
			addr := strings.TrimSpace(part)
			if addr != "" {
				addresses = append(addresses, addr)
			}
		}
	}

	return addresses
}
