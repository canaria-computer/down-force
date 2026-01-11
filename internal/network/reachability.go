/*
Copyright © 2025 canaria-computer
*/
package network

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/charmbracelet/log"
)

// ReachabilityResult represents the result of reachability checks
type ReachabilityResult struct {
	URL          string `json:"url"`
	TCPReachable bool   `json:"tcp_reachable"`
	TLSValid     bool   `json:"tls_valid"`
	TLSError     string `json:"tls_error,omitempty"`
	HTTPStatus   int    `json:"http_status,omitempty"`
	ServerError  bool   `json:"server_error"` // 5xx
	NotFound     bool   `json:"not_found"`    // 404/410/451
	Forbidden    bool   `json:"forbidden"`    // 403
	Redirected   bool   `json:"redirected"`   // 3xx
	FinalURL     string `json:"final_url,omitempty"`
}

// CheckReachability performs TCP, TLS, and HTTP reachability checks
func CheckReachability(targetURL string) (*ReachabilityResult, error) {
	return CheckReachabilityWithTimeout(targetURL, 30*time.Second)
}

// CheckReachabilityWithTimeout performs reachability checks with custom timeout
func CheckReachabilityWithTimeout(targetURL string, timeout time.Duration) (*ReachabilityResult, error) {
	result := &ReachabilityResult{
		URL: targetURL,
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	host := parsedURL.Hostname()
	port := parsedURL.Port()
	if port == "" {
		if parsedURL.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}

	// TCP reachability check
	result.TCPReachable = checkTCP(host, port, timeout)
	if !result.TCPReachable {
		return result, nil
	}

	// TLS check for HTTPS
	if parsedURL.Scheme == "https" {
		result.TLSValid, result.TLSError = checkTLS(host, port, timeout)
	} else {
		result.TLSValid = true // Not applicable for HTTP
	}

	// HTTP status check
	httpResult, err := checkHTTP(targetURL, timeout)
	if err != nil {
		result.TLSError = err.Error()
		return result, nil
	}

	result.HTTPStatus = httpResult.statusCode
	result.FinalURL = httpResult.finalURL
	result.Redirected = httpResult.redirected
	result.ServerError = httpResult.statusCode >= 500 && httpResult.statusCode < 600
	result.NotFound = httpResult.statusCode == 404 || httpResult.statusCode == 410 || httpResult.statusCode == 451
	result.Forbidden = httpResult.statusCode == 403

	return result, nil
}

// checkTCP tests TCP connectivity
func checkTCP(host, port string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), timeout)
	if err != nil {
		return false
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Warnf("Error closing TCP connection: %v", err)
		}
	}()
	return true
}

// checkTLS performs TLS handshake and validates certificate
func checkTLS(host, port string, timeout time.Duration) (bool, string) {
	dialer := &net.Dialer{Timeout: timeout}

	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(host, port), &tls.Config{
		ServerName: host,
	})
	if err != nil {
		return false, err.Error()
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Warnf("Error closing TLS connection: %v", err)
		}
	}()

	err = conn.VerifyHostname(host)
	if err != nil {
		return false, err.Error()
	}

	return true, ""
}

type httpResult struct {
	statusCode int
	finalURL   string
	redirected bool
}

// checkHTTP performs HTTP request and follows redirects
func checkHTTP(targetURL string, timeout time.Duration) (*httpResult, error) {
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 20 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 10; Google Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Firefox/121.0 Mobile Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Warnf("Error closing response body: %v", cerr)
		}
	}()
	result := &httpResult{
		statusCode: resp.StatusCode,
		finalURL:   resp.Request.URL.String(),
		redirected: resp.Request.URL.String() != targetURL,
	}

	return result, nil
}

// IsReachable returns true if the target is accessible for evidence collection
func IsReachable(result *ReachabilityResult) bool {
	if !result.TCPReachable {
		return false
	}
	if !result.TLSValid && result.TLSError != "" {
		return false
	}
	if result.ServerError {
		return false
	}
	if result.NotFound {
		return false
	}
	return true
}

// GetStatusDescription returns a human-readable description of the status
func GetStatusDescription(result *ReachabilityResult) string {
	if !result.TCPReachable {
		return "TCP connection failed - host unreachable"
	}
	if !result.TLSValid && result.TLSError != "" {
		return fmt.Sprintf("TLS handshake failed: %s", result.TLSError)
	}
	if result.ServerError {
		return fmt.Sprintf("Server error (HTTP %d)", result.HTTPStatus)
	}
	if result.NotFound {
		return fmt.Sprintf("Content not found (HTTP %d) - possibly already taken down", result.HTTPStatus)
	}
	if result.Forbidden {
		return fmt.Sprintf("Access forbidden (HTTP %d)", result.HTTPStatus)
	}
	if result.Redirected {
		return fmt.Sprintf("Redirected to %s (HTTP %d)", result.FinalURL, result.HTTPStatus)
	}
	return fmt.Sprintf("OK (HTTP %d)", result.HTTPStatus)
}
