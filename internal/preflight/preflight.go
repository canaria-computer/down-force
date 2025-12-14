/*
Copyright © 2025 canaria-computer
*/
package preflight

import (
	"fmt"
	"net/url"
	"sync"

	"github.com/canaria-computer/down-force/internal/network"
	"github.com/canaria-computer/down-force/internal/whois"
)

// PreflightResult contains the combined results of all pre-flight checks
type PreflightResult struct {
	URL          string                      `json:"url"`
	Domain       string                      `json:"domain"`
	DNS          *network.DNSResult          `json:"dns"`
	Reachability *network.ReachabilityResult `json:"reachability"`
	DomainRDAP   *whois.RDAPDomainResult     `json:"domain_rdap,omitempty"`
	IPRDAP       []*whois.RDAPIPResult       `json:"ip_rdap,omitempty"`
	DomainWHOIS  *whois.WHOISResult          `json:"domain_whois,omitempty"`
	DomainStatus whois.DomainStatus          `json:"domain_status"`
	AbuseEmails  []string                    `json:"abuse_emails"`
	Errors       []string                    `json:"errors"`
	CanProceed   bool                        `json:"can_proceed"`
}

// Run performs all pre-flight checks for the given URL
func Run(targetURL string) (*PreflightResult, error) {
	result := &PreflightResult{
		URL:        targetURL,
		CanProceed: true,
	}

	// Parse URL to get domain
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Invalid URL: %v", err))
		result.CanProceed = false
		return result, nil
	}
	result.Domain = parsedURL.Hostname()

	var wg sync.WaitGroup
	var mu sync.Mutex

	// DNS resolution
	wg.Add(1)
	go func() {
		defer wg.Done()
		dns, err := network.ResolveAll(result.Domain)
		mu.Lock()
		result.DNS = dns
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("DNS error: %v", err))
		} else if !dns.Success {
			result.Errors = append(result.Errors, "DNS resolution failed - no valid responses")
			result.CanProceed = false
		}
		mu.Unlock()
	}()

	// Reachability check
	wg.Add(1)
	go func() {
		defer wg.Done()
		reach, err := network.CheckReachability(targetURL)
		mu.Lock()
		result.Reachability = reach
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Reachability error: %v", err))
		} else if !network.IsReachable(reach) {
			result.Errors = append(result.Errors, network.GetStatusDescription(reach))
			// Don't set CanProceed=false for reachability failures,
			// as we may still want to collect WHOIS/RDAP data
		}
		mu.Unlock()
	}()

	// Domain RDAP lookup
	wg.Add(1)
	go func() {
		defer wg.Done()
		rdap, err := whois.LookupDomain(result.Domain)
		mu.Lock()
		result.DomainRDAP = rdap
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Domain RDAP error: %v", err))
		} else if rdap.Error != "" {
			result.Errors = append(result.Errors, fmt.Sprintf("Domain RDAP: %s", rdap.Error))
		} else {
			// Check domain status
			status := whois.CheckDomainStatus(rdap)
			result.DomainStatus = status
			if status.ShouldAbort() {
				result.Errors = append(result.Errors,
					fmt.Sprintf("Domain status is %s - site may already be down", status.String()))
				result.CanProceed = false
			}
			// Collect abuse emails
			for _, email := range rdap.AbuseEmails {
				result.AbuseEmails = appendUnique(result.AbuseEmails, email)
			}
		}
		mu.Unlock()
	}()

	// Domain WHOIS lookup (for abuse emails from legacy WHOIS)
	wg.Add(1)
	go func() {
		defer wg.Done()
		w, err := whois.LookupWHOIS(result.Domain)
		mu.Lock()
		result.DomainWHOIS = w
		if err == nil && w.Error == "" {
			for _, email := range w.AbuseEmails {
				result.AbuseEmails = appendUnique(result.AbuseEmails, email)
			}
		}
		mu.Unlock()
	}()

	wg.Wait()

	// IP RDAP lookups (after DNS resolution completes)
	if result.DNS != nil && result.DNS.Success {
		var ipWg sync.WaitGroup

		// Lookup for each unique IP
		allIPs := make(map[string]bool)
		for _, ip := range result.DNS.IPv4 {
			allIPs[ip] = true
		}
		for _, ip := range result.DNS.IPv6 {
			allIPs[ip] = true
		}

		for ip := range allIPs {
			ipWg.Add(1)
			go func(ipAddr string) {
				defer ipWg.Done()
				ipRDAP, err := whois.LookupIP(ipAddr)
				mu.Lock()
				if err == nil && ipRDAP.Error == "" {
					result.IPRDAP = append(result.IPRDAP, ipRDAP)
					for _, email := range ipRDAP.AbuseEmails {
						result.AbuseEmails = appendUnique(result.AbuseEmails, email)
					}
				}
				mu.Unlock()
			}(ip)
		}

		ipWg.Wait()
	}

	return result, nil
}

// appendUnique appends a value to a slice only if it's not already present
func appendUnique(slice []string, value string) []string {
	for _, v := range slice {
		if v == value {
			return slice
		}
	}
	return append(slice, value)
}

// Summary returns a human-readable summary of the preflight results
func Summary(result *PreflightResult) string {
	var sb fmt.Stringer = &summaryBuilder{result: result}
	return sb.String()
}

type summaryBuilder struct {
	result *PreflightResult
}

func (s *summaryBuilder) String() string {
	r := s.result
	var lines []string

	lines = append(lines, fmt.Sprintf("Target: %s", r.URL))
	lines = append(lines, fmt.Sprintf("Domain: %s", r.Domain))
	lines = append(lines, "")

	// DNS
	if r.DNS != nil {
		if r.DNS.Success {
			lines = append(lines, fmt.Sprintf("✅ DNS: Resolved (%d IPv4, %d IPv6)", len(r.DNS.IPv4), len(r.DNS.IPv6)))
			if r.DNS.Tampering {
				lines = append(lines, "   ⚠️  Potential DNS tampering detected")
			}
		} else {
			lines = append(lines, "❌ DNS: Resolution failed")
		}
	}

	// Reachability
	if r.Reachability != nil {
		if network.IsReachable(r.Reachability) {
			lines = append(lines, fmt.Sprintf("✅ Reachability: %s", network.GetStatusDescription(r.Reachability)))
		} else {
			lines = append(lines, fmt.Sprintf("⚠️  Reachability: %s", network.GetStatusDescription(r.Reachability)))
		}
	}

	// Domain status
	if r.DomainRDAP != nil && r.DomainRDAP.Error == "" {
		if r.DomainStatus.ShouldAbort() {
			lines = append(lines, fmt.Sprintf("❌ Domain Status: %s", r.DomainStatus.String()))
		} else {
			lines = append(lines, fmt.Sprintf("✅ Domain Status: %s", r.DomainStatus.String()))
		}
	}

	// Abuse emails
	if len(r.AbuseEmails) > 0 {
		lines = append(lines, fmt.Sprintf("📧 Abuse Contacts: %d found", len(r.AbuseEmails)))
		for _, email := range r.AbuseEmails {
			lines = append(lines, fmt.Sprintf("   - %s", email))
		}
	}

	// Overall
	lines = append(lines, "")
	if r.CanProceed {
		lines = append(lines, "✅ Preflight checks passed - can proceed with evidence collection")
	} else {
		lines = append(lines, "❌ Preflight checks failed - cannot proceed")
		for _, err := range r.Errors {
			lines = append(lines, fmt.Sprintf("   - %s", err))
		}
	}

	result := ""
	for _, line := range lines {
		result += line + "\n"
	}
	return result
}
