/*
Copyright © 2025 canaria-computer
*/
package email

import (
	"crypto/tls"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/charmbracelet/log"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	mail "github.com/xhit/go-simple-mail/v2"
)

// parseIMAPURI parses an IMAP URI in the format: imap://username:password@host:port
// Does NOT support placeholders - authentication credentials must be static values
// Only validates basic URI structure. Does not perform consistency checks (e.g., password with secure: None).
// Returns: host, port, username, password, error
func parseIMAPURI(uri string) (string, int, string, string, error) {
	if uri == "" {
		return "", 0, "", "", fmt.Errorf("IMAP URI is empty")
	}

	parsedURL, err := url.Parse(uri)
	if err != nil {
		return "", 0, "", "", fmt.Errorf("invalid IMAP URI format: %w", err)
	}

	if parsedURL.Scheme != "imap" && parsedURL.Scheme != "imaps" {
		return "", 0, "", "", fmt.Errorf("invalid URI scheme: expected 'imap://' or 'imaps://', got '%s://'", parsedURL.Scheme)
	}

	host := parsedURL.Hostname()
	if host == "" {
		return "", 0, "", "", fmt.Errorf("host not found in IMAP URI")
	}

	portStr := parsedURL.Port()
	port := 993 // Default IMAP SSL port
	if portStr != "" {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return "", 0, "", "", fmt.Errorf("invalid port in IMAP URI: %w", err)
		}
	}

	username := ""
	password := ""
	if parsedURL.User != nil {
		username = parsedURL.User.Username()
		password, _ = parsedURL.User.Password()
	}

	return host, port, username, password, nil
}

// ConnectIMAP establishes an IMAP connection with TLS configuration
func ConnectIMAP(cfg appconfig.IMAPConfig, ignoreTLS bool, timeoutOverride int) (*imapclient.Client, error) {
	host, port, username, password, err := parseIMAPURI(cfg.URI)
	if err != nil {
		return nil, fmt.Errorf("failed to parse IMAP URI: %w", err)
	}

	if username == "" || password == "" {
		return nil, fmt.Errorf("username or password not found in IMAP URI")
	}

	// Determine timeout
	timeout := cfg.Timeout
	if timeoutOverride > 0 {
		timeout = timeoutOverride
	}
	if timeout <= 0 {
		timeout = 30 // Fallback default
	}

	// Build TLS configuration
	tlsConfig := &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: ignoreTLS,
	}

	if ignoreTLS {
		log.Warn("IMAP: TLS certificate verification is DISABLED")
	}

	// Build connection address
	addr := fmt.Sprintf("%s:%d", host, port)

	var client *imapclient.Client
	options := &imapclient.Options{
		TLSConfig:   tlsConfig,
		DebugWriter: utils.NewDebugWriter(), // Debug output controlled by global log level
	}

	// Determine connection method based on secure setting
	secureMode := strings.ToUpper(cfg.Secure)
	switch secureMode {
	case "SSL", "TLS", "": // Default to SSL if not specified
		// Direct TLS connection (IMAPS)
		log.Infof("Connecting to IMAP server with SSL/TLS: %s (timeout: %ds)", addr, timeout)
		var err error
		client, err = imapclient.DialTLS(addr, options)
		if err != nil {
			return nil, fmt.Errorf("failed to connect via SSL/TLS: %w", err)
		}

	case "STARTTLS":
		// Plain connection first, then upgrade to TLS
		log.Infof("Connecting to IMAP server with STARTTLS: %s (timeout: %ds)", addr, timeout)
		var err error
		client, err = imapclient.DialStartTLS(addr, options)
		if err != nil {
			return nil, fmt.Errorf("failed to connect via STARTTLS: %w", err)
		}

	case "NONE":
		// Plain connection without encryption
		log.Warnf("Connecting to IMAP server WITHOUT encryption: %s (timeout: %ds)", addr, timeout)
		log.Warn("WARNING: Sending credentials over unencrypted connection")
		var err error
		client, err = imapclient.DialInsecure(addr, options)
		if err != nil {
			return nil, fmt.Errorf("failed to connect without encryption: %w", err)
		}

	default:
		return nil, fmt.Errorf("invalid secure mode: %s (valid: SSL, STARTTLS, None)", cfg.Secure)
	}

	// Authenticate
	log.Infof("Authenticating as: %s", username)
	if err := client.Login(username, password).Wait(); err != nil {
		client.Close()
		return nil, fmt.Errorf("IMAP authentication failed: %w", err)
	}

	log.Info("IMAP connection established successfully")
	return client, nil
}

// findOrCreateDraftMailbox searches for a mailbox with \Drafts attribute.
// If not found, creates a mailbox named "Drafts-down-force".
// Returns the mailbox path.
func FindOrCreateDraftMailbox(client *imapclient.Client, preferredFolder string) (string, error) {
	log.Info("Searching for Drafts mailbox...")

	// List all mailboxes (attributes are included by default)
	log.Debug("Listing all mailboxes...")
	listCmd := client.List("", "*", nil)
	mailboxes, err := listCmd.Collect()
	if err != nil {
		return "", fmt.Errorf("failed to list mailboxes: %w", err)
	}

	log.Infof("Found %d mailboxes", len(mailboxes))

	// Search for mailbox with \Drafts attribute
	// Note: Most IMAP servers return attributes even without SPECIAL-USE option
	for _, mbox := range mailboxes {
		for _, attr := range mbox.Attrs {
			if attr == imap.MailboxAttrDrafts {
				log.Infof("Found Drafts mailbox with \\Drafts attribute: %s", mbox.Mailbox)
				return mbox.Mailbox, nil
			}
		}
	}

	// Fallback: Search for common Drafts mailbox names
	commonNames := []string{"Drafts", "INBOX.Drafts", "Draft", "INBOX.Draft"}
	if preferredFolder != "" {
		commonNames = append([]string{preferredFolder}, commonNames...)
	}

	log.Debug("Searching for Drafts by common names...")
	for _, name := range commonNames {
		for _, mbox := range mailboxes {
			if strings.EqualFold(mbox.Mailbox, name) {
				log.Infof("Found Drafts mailbox by name: %s", mbox.Mailbox)
				return mbox.Mailbox, nil
			}
		}
	}

	// No Drafts mailbox found, create fallback
	fallbackName := "Drafts-down-force"
	log.Warnf("No Drafts mailbox found, creating fallback: %s", fallbackName)

	createCmd := client.Create(fallbackName, nil)
	if err := createCmd.Wait(); err != nil {
		return "", fmt.Errorf("failed to create fallback Drafts mailbox: %w", err)
	}

	log.Infof("Created fallback Drafts mailbox: %s", fallbackName)
	return fallbackName, nil
}

// UploadDraftMessage uploads an email message to the IMAP server as a draft
func UploadDraftMessage(client *imapclient.Client, msg *mail.Email, folder string) error {
	// Get RFC 5322 formatted message
	rawMessage := msg.GetMessage()

	log.Infof("Uploading draft message to folder: %s (%d bytes)", folder, len(rawMessage))

	// Append message with \Draft flag
	options := &imap.AppendOptions{
		Flags: []imap.Flag{imap.FlagDraft},
		Time:  time.Now(),
	}

	appendCmd := client.Append(folder, int64(len(rawMessage)), options)
	if _, err := appendCmd.Write([]byte(rawMessage)); err != nil {
		appendCmd.Close()
		return fmt.Errorf("failed to write message data: %w", err)
	}
	if err := appendCmd.Close(); err != nil {
		return fmt.Errorf("failed to close append command: %w", err)
	}
	appendData, err := appendCmd.Wait()
	if err != nil {
		return fmt.Errorf("failed to append message to IMAP server: %w", err)
	}

	log.Infof("Draft uploaded successfully (UID: %d)", appendData.UID)
	return nil
}
