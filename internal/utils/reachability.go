package utils

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/charmbracelet/log"
)

func CheckReachability(targetURL string, userAgent string) error {
	log.Info("Checking reachability...", "url", targetURL)

	_, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 10 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   20 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		ExpectContinueTimeout: 2 * time.Second,
		DisableKeepAlives:     true, // Ensure connection is closed immediately after check to save resources
	}

	client := &http.Client{
		Timeout:   20 * time.Second,
		Transport: transport,
	}

	const maxAttempts = 6
	const baseBackoff = 1.0 // seconds
	const capBackoff = 8.0  // seconds

	var lastErr error

	for i := 1; i <= maxAttempts; i++ {
		// Attempt request
		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}
		// Use provided UA
		req.Header.Set("User-Agent", userAgent)

		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			log.Info("Reachability confirmed")
			return nil
		}

		lastErr = err
		log.Warn("Reachability check failed, retrying...", "attempt", i, "error", err)

		if i == maxAttempts {
			break
		}

		// Calculate backoff
		// attempt i (1-based) wait: min(8s, 2^(i-1))
		exponent := float64(i - 1)
		backoffSeconds := math.Pow(2, exponent)
		if backoffSeconds > capBackoff {
			backoffSeconds = capBackoff
		}
		if backoffSeconds < baseBackoff {
			backoffSeconds = baseBackoff
		}

		time.Sleep(time.Duration(backoffSeconds) * time.Second)
	}

	log.Error("Reachability check failed after max attempts", "error", lastErr)
	return fmt.Errorf("reachability check failed: %w", lastErr)
}
