/*
Copyright © 2025 canaria-computer
*/
package network

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/tantalor93/doh-go/doh"
)

// DNSResult represents the result of DNS resolution
type DNSResult struct {
	Domain    string                    `json:"domain"`
	IPv4      []string                  `json:"ipv4"`
	IPv6      []string                  `json:"ipv6"`
	Providers map[string]ProviderResult `json:"providers"`
	Tampering bool                      `json:"tampering"`
	Success   bool                      `json:"success"`
}

// ProviderResult represents the result from a single DNS provider
type ProviderResult struct {
	IPv4  []string `json:"ipv4"`
	IPv6  []string `json:"ipv6"`
	Error string   `json:"error,omitempty"`
}

// DoHProvider represents a DNS over HTTPS provider
type DoHProvider struct {
	Name string
	URL  string
}

// DefaultDoHProviders returns the default list of DoH providers
var DefaultDoHProviders = []DoHProvider{
	{Name: "quad9", URL: "https://dns.quad9.net/dns-query"},
	{Name: "cloudflare", URL: "https://cloudflare-dns.com/dns-query"},
	{Name: "google", URL: "https://dns.google/dns-query"},
}

// ResolveAll performs DNS resolution using DoH providers and system DNS in parallel
func ResolveAll(domain string) (*DNSResult, error) {
	return ResolveAllWithTimeout(domain, 10*time.Second)
}

// ResolveAllWithTimeout performs DNS resolution with a custom timeout
func ResolveAllWithTimeout(domain string, timeout time.Duration) (*DNSResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := &DNSResult{
		Domain:    domain,
		Providers: make(map[string]ProviderResult),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Query system DNS
	wg.Add(1)
	go func() {
		defer wg.Done()
		pr := resolveSystem(ctx, domain)
		mu.Lock()
		result.Providers["system"] = pr
		mu.Unlock()
	}()

	// Query DoH providers
	for _, provider := range DefaultDoHProviders {
		wg.Add(1)
		go func(p DoHProvider) {
			defer wg.Done()
			pr := resolveDoH(ctx, domain, p)
			mu.Lock()
			result.Providers[p.Name] = pr
			mu.Unlock()
		}(provider)
	}

	wg.Wait()

	// Aggregate results
	allIPv4 := make(map[string]bool)
	allIPv6 := make(map[string]bool)
	hasSuccess := false

	for _, pr := range result.Providers {
		if pr.Error == "" {
			hasSuccess = true
			for _, ip := range pr.IPv4 {
				allIPv4[ip] = true
			}
			for _, ip := range pr.IPv6 {
				allIPv6[ip] = true
			}
		}
	}

	// Convert to slices
	for ip := range allIPv4 {
		result.IPv4 = append(result.IPv4, ip)
	}
	for ip := range allIPv6 {
		result.IPv6 = append(result.IPv6, ip)
	}

	result.Success = hasSuccess
	result.Tampering = detectTampering(result.Providers)

	return result, nil
}

// resolveSystem resolves using the system DNS resolver
func resolveSystem(ctx context.Context, domain string) ProviderResult {
	pr := ProviderResult{}

	resolver := net.Resolver{}

	// Resolve A records (IPv4)
	ips, err := resolver.LookupIPAddr(ctx, domain)
	if err != nil {
		pr.Error = err.Error()
		return pr
	}

	for _, ip := range ips {
		if ip.IP.To4() != nil {
			pr.IPv4 = append(pr.IPv4, ip.IP.String())
		} else {
			pr.IPv6 = append(pr.IPv6, ip.IP.String())
		}
	}

	return pr
}

// resolveDoH resolves using DNS over HTTPS
func resolveDoH(ctx context.Context, domain string, provider DoHProvider) ProviderResult {
	pr := ProviderResult{}

	// Create DoH client
	client := doh.NewClient(provider.URL)

	// Query A records (IPv4)
	msgA := new(dns.Msg)
	msgA.SetQuestion(dns.Fqdn(domain), dns.TypeA)

	respA, err := client.SendViaPost(ctx, msgA)
	if err != nil {
		pr.Error = err.Error()
		return pr
	}

	for _, ans := range respA.Answer {
		if a, ok := ans.(*dns.A); ok {
			pr.IPv4 = append(pr.IPv4, a.A.String())
		}
	}

	// Query AAAA records (IPv6)
	msgAAAA := new(dns.Msg)
	msgAAAA.SetQuestion(dns.Fqdn(domain), dns.TypeAAAA)

	respAAAA, err := client.SendViaPost(ctx, msgAAAA)
	if err == nil {
		for _, ans := range respAAAA.Answer {
			if aaaa, ok := ans.(*dns.AAAA); ok {
				pr.IPv6 = append(pr.IPv6, aaaa.AAAA.String())
			}
		}
	}

	return pr
}

// detectTampering checks if results differ significantly between providers
func detectTampering(providers map[string]ProviderResult) bool {
	var ipv4Sets []map[string]bool

	for _, pr := range providers {
		if pr.Error != "" {
			continue
		}

		ipSet := make(map[string]bool)
		for _, ip := range pr.IPv4 {
			ipSet[ip] = true
		}

		if len(ipSet) > 0 {
			ipv4Sets = append(ipv4Sets, ipSet)
		}
	}

	// If we have less than 2 successful results, can't detect tampering
	if len(ipv4Sets) < 2 {
		return false
	}

	// Check if all sets have at least one common IP
	firstSet := ipv4Sets[0]
	for i := 1; i < len(ipv4Sets); i++ {
		hasCommon := false
		for ip := range firstSet {
			if ipv4Sets[i][ip] {
				hasCommon = true
				break
			}
		}
		if !hasCommon {
			return true // Potential tampering detected
		}
	}

	return false
}
