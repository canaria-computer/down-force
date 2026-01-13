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
	"github.com/charmbracelet/log"
	mail "github.com/xhit/go-simple-mail/v2"
)

const (
	maxRetryAttempts  = 3
	initialRetryDelay = 1 * time.Second
	maxRetryDelay     = 8 * time.Second
)

type SMTPSender struct {
	client *mail.SMTPClient
	server *mail.SMTPServer
}

func NewSMTPSender(cfg appconfig.SMTPConfig, ignoreTLS bool, timeout int) (*SMTPSender, error) {
	if cfg.URI == "" {
		return nil, fmt.Errorf("SMTP URI is not configured")
	}

	host, port, username, password, err := ParseSMTPURI(cfg.URI)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SMTP URI: %w", err)
	}

	server := mail.NewSMTPClient()
	server.Host = host
	server.Port = port
	server.Username = username
	server.Password = password

	if timeout > 0 {
		server.ConnectTimeout = time.Duration(timeout) * time.Second
		server.SendTimeout = time.Duration(timeout) * time.Second
	} else if cfg.Timeout > 0 {
		server.ConnectTimeout = time.Duration(cfg.Timeout) * time.Second
		server.SendTimeout = time.Duration(cfg.Timeout) * time.Second
	} else {
		server.ConnectTimeout = 30 * time.Second
		server.SendTimeout = 30 * time.Second
	}

	authType := cfg.AuthType
	if authType == "" || authType == "AUTO" {
		server.Authentication = mail.AuthAuto
	} else {
		switch strings.ToUpper(authType) {
		case "PLAIN":
			server.Authentication = mail.AuthPlain
		case "LOGIN":
			server.Authentication = mail.AuthLogin
		case "CRAM-MD5":
			server.Authentication = mail.AuthCRAMMD5
		default:
			return nil, fmt.Errorf("unsupported authentication type: %s (supported: AUTO, PLAIN, LOGIN, CRAM-MD5)", authType)
		}
	}

	secureMode := strings.ToLower(cfg.Secure)
	switch secureMode {
	case "ssl", "tls":
		server.Encryption = mail.EncryptionSSLTLS
	case "starttls":
		server.Encryption = mail.EncryptionSTARTTLS
	case "none", "":
		server.Encryption = mail.EncryptionNone
		log.Warn("SMTP connection without encryption (Secure: None) - not recommended for production")
	default:
		return nil, fmt.Errorf("invalid SMTP secure mode: %s (supported: SSL, STARTTLS, None)", cfg.Secure)
	}

	if server.Encryption != mail.EncryptionNone {
		server.TLSConfig = &tls.Config{
			ServerName:         host,
			InsecureSkipVerify: ignoreTLS,
		}
	}

	server.KeepAlive = false

	return &SMTPSender{
		server: server,
	}, nil
}

func ParseSMTPURI(uri string) (string, int, string, string, error) {
	if uri == "" {
		return "", 0, "", "", fmt.Errorf("SMTP URI is empty")
	}

	parsedURL, err := url.Parse(uri)
	if err != nil {
		return "", 0, "", "", fmt.Errorf("invalid SMTP URI format: %w", err)
	}

	if parsedURL.Scheme != "smtp" && parsedURL.Scheme != "smtps" {
		return "", 0, "", "", fmt.Errorf("invalid URI scheme: expected 'smtp://' or 'smtps://', got '%s://'", parsedURL.Scheme)
	}

	host := parsedURL.Hostname()
	if host == "" {
		return "", 0, "", "", fmt.Errorf("host not found in SMTP URI")
	}

	portStr := parsedURL.Port()
	port := 587 // Default SMTP STARTTLS port
	if portStr != "" {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return "", 0, "", "", fmt.Errorf("invalid port in SMTP URI: %w", err)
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

func (s *SMTPSender) Send(msg *mail.Email, recipients Recipients) error {
	if err := recipients.Validate(); err != nil {
		return err
	}

	if err := AddRecipientsToMessage(msg, recipients); err != nil {
		return fmt.Errorf("failed to add recipients to message: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= maxRetryAttempts; attempt++ {
		client, err := s.server.Connect()
		if err != nil {
			lastErr = fmt.Errorf("failed to connect to SMTP server: %w", err)
			if shouldRetry(err, attempt) {
				log.Warn("SMTP connection failed, retrying...", "attempt", attempt, "error", err)
				if attempt < maxRetryAttempts {
					backoff := calculateBackoff(attempt)
					time.Sleep(backoff)
				}
				continue
			}
			return lastErr
		}

		// Send the email
		err = msg.Send(client)
		if err == nil {
			log.Info("Email sent successfully")
			return nil
		}

		lastErr = fmt.Errorf("failed to send email: %w", err)
		
		if shouldRetry(err, attempt) {
			log.Warn("Email send failed, retrying...", "attempt", attempt, "error", err)
			if attempt < maxRetryAttempts {
				backoff := calculateBackoff(attempt)
				time.Sleep(backoff)
			}
		} else {
			return lastErr
		}
	}

	log.Error("Email send failed after max attempts", "error", lastErr)
	return fmt.Errorf("email send failed after %d attempts: %w", maxRetryAttempts, lastErr)
}

func (s *SMTPSender) Close() error {
	return nil
}

func shouldRetry(err error, attempt int) bool {
	if attempt >= maxRetryAttempts {
		return false
	}

	errStr := strings.ToLower(err.Error())
	
	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return true
	}

	if strings.Contains(errStr, "connection refused") || strings.Contains(errStr, "connection reset") {
		return true
	}

	if strings.Contains(errStr, "4") && (strings.Contains(errStr, "smtp") || strings.Contains(errStr, "mail")) {
		return true
	}

	if strings.Contains(errStr, "auth") || strings.Contains(errStr, "authentication") {
		return false
	}
	if strings.Contains(errStr, "5") && (strings.Contains(errStr, "smtp") || strings.Contains(errStr, "mail")) {
		return false
	}

	return true
}

func calculateBackoff(attempt int) time.Duration {
	multiplier := 1 << (attempt - 1)
	backoff := time.Duration(multiplier) * initialRetryDelay

	if backoff > maxRetryDelay {
		return maxRetryDelay
	}
	return backoff
}
