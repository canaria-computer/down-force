package utils

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/charmbracelet/log"
)

const (
	maxRetryAttempts      = 6
	initialRetryDelay     = 1 * time.Second
	maxRetryDelay         = 8 * time.Second
	requestTimeout        = 20 * time.Second
	dialTimeout           = 10 * time.Second
	tlsHandshakeTimeout   = 20 * time.Second
	responseHeaderTimeout = 20 * time.Second
)

// CheckReachability verifies if the target URL is accessible with retry logic.
func CheckReachability(targetURL string, userAgent string) error {
	log.Info("Checking reachability...", "url", targetURL)

	if _, err := url.Parse(targetURL); err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	client := newHTTPClient()

	var lastErr error
	for attempt := 1; attempt <= maxRetryAttempts; attempt++ {
		if err := attemptRequest(client, targetURL, userAgent); err == nil {
			log.Info("Reachability confirmed")
			return nil
		} else {
			lastErr = err
			log.Warn("Reachability check failed, retrying...", "attempt", attempt, "error", err)
		}

		if attempt < maxRetryAttempts {
			backoff := calculateBackoff(attempt)
			time.Sleep(backoff)
		}
	}

	log.Error("Reachability check failed after max attempts", "error", lastErr)
	return fmt.Errorf("reachability check failed: %w", lastErr)
}

// newHTTPClient creates a configured HTTP client for reachability checks.
func newHTTPClient() *http.Client {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: dialTimeout,
		}).DialContext,
		TLSHandshakeTimeout:   tlsHandshakeTimeout,
		ResponseHeaderTimeout: responseHeaderTimeout,
		ExpectContinueTimeout: 2 * time.Second,
		DisableKeepAlives:     true,
	}

	return &http.Client{
		Timeout:   requestTimeout,
		Transport: transport,
	}
}

// attemptRequest performs a single HTTP GET request.
func attemptRequest(client *http.Client, targetURL, userAgent string) error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Warn("Failed to close response body", "error", err)
		}
	}()

	return nil
}

// calculateBackoff calculates exponential backoff duration with cap.
// Formula: min(maxRetryDelay, 2^(attempt-1) * initialRetryDelay)
func calculateBackoff(attempt int) time.Duration {
	// 2^(attempt-1) with bit shifting for efficiency
	multiplier := 1 << (attempt - 1)
	backoff := time.Duration(multiplier) * initialRetryDelay

	return min(backoff, maxRetryDelay)
}
