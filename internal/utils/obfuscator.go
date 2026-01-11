package utils

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

var (
	// ErrEmptyHostname is returned when no hostname can be extracted from the URL
	ErrEmptyHostname = errors.New("failed to extract hostname from URL")

	// ErrPunycodeConversion is returned when punycode conversion fails
	ErrPunycodeConversion = errors.New("punycode conversion failed")

	// punycodeProfile is a reusable IDNA profile for ASCII conversion
	punycodeProfile = idna.New()
)

// Config holds configuration options for URL obfuscation
type Config struct {
	// PreserveIPv6Colons preserves colons in IPv6 addresses per IETF draft-grimminck-safe-ioc-sharing-03
	PreserveIPv6Colons bool
	// ExtractRootDomain extracts only the root domain (eTLD+1) instead of the full hostname
	ExtractRootDomain bool
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		PreserveIPv6Colons: true,
		ExtractRootDomain:  true,
	}
}

// Obfuscator handles URL and domain obfuscation operations
type Obfuscator struct {
	config *Config
}

// New creates a new Obfuscator with the given configuration
func New(config *Config) *Obfuscator {
	if config == nil {
		config = DefaultConfig()
	}
	return &Obfuscator{config: config}
}

// ObfuscateDomain extracts and obfuscates the domain portion of a URL according to
// IETF draft-grimminck-safe-ioc-sharing-03.
//
// Process:
// 1. Extract domain from URL
// 2. Return IPv6 addresses unchanged (preserving colons and brackets)
// 3. For domains, extract root domain (eTLD+1)
// 4. Convert non-ASCII characters to Punycode
// 5. Replace dots with [.] for obfuscation
func (o *Obfuscator) ObfuscateDomain(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse URL: %w", err)
	}

	hostname := parsedURL.Hostname()
	if hostname == "" {
		return "", ErrEmptyHostname
	}

	// Handle IPv6 addresses - preserve colons and brackets per IETF specification
	if o.isIPv6(hostname) {
		return parsedURL.Host, nil
	}

	// Handle IPv4 addresses - obfuscate dots
	if o.isIPv4(hostname) {
		return strings.ReplaceAll(hostname, ".", "[.]"), nil
	}

	// Process domain names
	domain := hostname
	if o.config.ExtractRootDomain {
		domain = o.extractRootDomain(hostname)
	}

	// Convert internationalized domain names (IDN) to ASCII (Punycode)
	asciiDomain, err := punycodeProfile.ToASCII(domain)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrPunycodeConversion, err)
	}

	// Obfuscate by replacing dots with [.]
	return strings.ReplaceAll(asciiDomain, ".", "[.]"), nil
}

// ObfuscateURL obfuscates both the scheme and domain of a URL.
//
// Examples:
//   - "https://www.example.com/path" -> "hxxps://example[.]com"
//   - "http://[2001:db8::1]/path" -> "hxxp://[2001:db8::1]"
func (o *Obfuscator) ObfuscateURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse URL: %w", err)
	}

	obfuscatedDomain, err := o.ObfuscateDomain(rawURL)
	if err != nil {
		return "", err
	}

	obfuscatedScheme := obfuscateScheme(parsedURL.Scheme)

	return fmt.Sprintf("%s://%s", obfuscatedScheme, obfuscatedDomain), nil
}

// isIPv6 checks if the hostname is an IPv6 address
func (o *Obfuscator) isIPv6(hostname string) bool {
	ip := net.ParseIP(hostname)
	return ip != nil && ip.To4() == nil
}

// isIPv4 checks if the hostname is an IPv4 address
func (o *Obfuscator) isIPv4(hostname string) bool {
	ip := net.ParseIP(hostname)
	return ip != nil && ip.To4() != nil
}

// extractRootDomain extracts the root domain (eTLD+1) from a hostname
// Example: "www.example.co.uk" -> "example.co.uk"
func (o *Obfuscator) extractRootDomain(hostname string) string {
	rootDomain, err := publicsuffix.EffectiveTLDPlusOne(hostname)
	if err != nil {
		// If root domain cannot be determined, use the original hostname
		return hostname
	}
	return rootDomain
}

// obfuscateScheme obfuscates URI schemes according to IETF draft-grimminck-safe-ioc-sharing-03
// with enhanced support for unknown protocol schemes.
//
// Obfuscation rules (applied in order):
// 1. If "tp" exists: replace first "tp" with "xp" (e.g., ftp -> fxp, rtsp -> rxsp)
// 2. If "tt" exists: replace first "tt" with "xx" (e.g., http -> hxxp, https -> hxxps)
// 3. If "t" exists: replace first "t" with "x" (e.g., telnet -> xelnet, git -> gix)
// 4. Otherwise: append "x" to the end (e.g., ssh -> sshx, smb -> smbx)
func obfuscateScheme(scheme string) string {
	lowerScheme := strings.ToLower(scheme)

	// Rule 1: Replace "tp" with "xp" if present
	// Examples: ftp -> fxp, rtsp -> rxsp, http -> hxxp (before "tt" is processed)
	if strings.Contains(lowerScheme, "tp") {
		return strings.Replace(lowerScheme, "tp", "xp", 1)
	}

	// Rule 2: Replace "tt" with "xx" if present
	// Examples: http -> hxxp, https -> hxxps (when "tp" is not present)
	if strings.Contains(lowerScheme, "tt") {
		return strings.Replace(lowerScheme, "tt", "xx", 1)
	}

	// Rule 3: Replace first "t" with "x" if present
	// Examples: telnet -> xelnet, git -> gix, smtp -> smxp
	if strings.Contains(lowerScheme, "t") {
		return strings.Replace(lowerScheme, "t", "x", 1)
	}

	// Rule 4: Append "x" if no "t" is present
	// Examples: ssh -> sshx, smb -> smbx, file -> filex
	return lowerScheme + "x"
}

// Package-level convenience functions using default configuration

var defaultObfuscator = New(nil)

// ObfuscateDomain is a convenience function that uses the default obfuscator
func ObfuscateDomain(rawURL string) (string, error) {
	return defaultObfuscator.ObfuscateDomain(rawURL)
}

// ObfuscateURL is a convenience function that uses the default obfuscator
func ObfuscateURL(rawURL string) (string, error) {
	return defaultObfuscator.ObfuscateURL(rawURL)
}
