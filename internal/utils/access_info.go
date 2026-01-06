package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/log"
)

const (
	// CacheValidityDuration defines how long cached access info is valid.
	CacheValidityDuration = 6 * time.Hour
	// CacheFileName is the name of the cache file.
	CacheFileName = "access_info_cache.json"
	// maxConcurrentProviders limits parallel API requests.
	maxConcurrentProviders = 3
	// providerTimeout is the timeout for individual provider requests.
	providerTimeout = 10 * time.Second
	// clientTimeout is the HTTP client timeout.
	clientTimeout = 5 * time.Second
	// filePermissions defines the permission bits for created files.
	filePermissions = 0600
	// dirPermissions defines the permission bits for created directories.
	dirPermissions = 0700
)

// AccessInfo is the final, user-facing structure for access information.
type AccessInfo struct {
	FromIPv4  string    `json:"from_ipv4"`
	FromIPv6  string    `json:"from_ipv6,omitempty"`
	Country   string    `json:"country,omitempty"`
	City      string    `json:"city,omitempty"`
	Location  string    `json:"location,omitempty"`
	ASN       string    `json:"asn,omitempty"`
	ISP       string    `json:"isp,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// GeoIPInfo holds information from a GeoIP provider.
type GeoIPInfo struct {
	IP      string
	Country string
	City    string
	Region  string
	ASN     string
	ISP     string
	Org     string
}

// CachedAccessInfo is the structure stored in the cache file.
type CachedAccessInfo struct {
	Data      AccessInfo `json:"data"`
	CachedAt  time.Time  `json:"cached_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	CacheKey  string     `json:"cache_key"`
}

// AccessInfoResult holds the intermediate results during fetching.
type AccessInfoResult struct {
	IPv4    string
	IPv6    string
	GeoInfo *GeoIPInfo
}

// InconsistentIPError indicates that different providers returned different IPs.
type InconsistentIPError struct {
	Message string
	Results map[string]string
}

func (e *InconsistentIPError) Error() string {
	var providers []string
	for provider, ip := range e.Results {
		providers = append(providers, fmt.Sprintf("%s: %s", provider, ip))
	}
	return fmt.Sprintf("%s. Results: %s", e.Message, strings.Join(providers, ", "))
}

// apiError represents an error from an API provider.
type apiError struct {
	Provider string
	Message  string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("api error from %s: %s", e.Provider, e.Message)
}

// GetGeoIPInfo fetches GeoIP information for a specific IP.
func GetGeoIPInfo(ip string) (*GeoIPInfo, error) {
	return fetchGeoIPFromMultipleSources(ip)
}

// GetAccessInfo fetches access information, using a cache if available and valid.
func GetAccessInfo(forceRefresh bool) (*AccessInfo, error) {
	if !forceRefresh {
		if cached, ok := loadCache(); ok {
			log.Debug("Using cached access info")
			return &cached.Data, nil
		}
	}

	result, err := fetchAccessInfo()
	if err != nil {
		return nil, err
	}

	finalInfo := &AccessInfo{
		FromIPv4:  result.IPv4,
		FromIPv6:  result.IPv6,
		Timestamp: time.Now(),
	}
	if result.GeoInfo != nil {
		finalInfo.Country = result.GeoInfo.Country
		finalInfo.City = result.GeoInfo.City
		finalInfo.Location = formatLocation(result.GeoInfo)
		finalInfo.ASN = result.GeoInfo.ASN
		finalInfo.ISP = result.GeoInfo.ISP
	}

	if err := saveCache(finalInfo); err != nil {
		log.Warn("Warning: failed to cache access info: %v", err)
	}

	return finalInfo, nil
}

// GetCacheDir returns the directory path for cache storage.
func GetCacheDir() string {
	return filepath.Join(os.TempDir(), "down-force-cache")
}

// GetCachePath returns the full path to the cache file.
func GetCachePath() string {
	return filepath.Join(GetCacheDir(), CacheFileName)
}

func generateCacheKey() string {
	now := time.Now()
	rounded := now.Truncate(CacheValidityDuration)
	return rounded.Format("2006-01-02T15")
}

func loadCache() (*CachedAccessInfo, bool) {
	path := GetCachePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}

	var cached CachedAccessInfo
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, false
	}

	if cached.CacheKey != generateCacheKey() || time.Now().After(cached.ExpiresAt) {
		return nil, false
	}

	return &cached, true
}

func saveCache(info *AccessInfo) error {
	dir := GetCacheDir()
	if err := os.MkdirAll(dir, dirPermissions); err != nil {
		return err
	}

	now := time.Now()
	cached := CachedAccessInfo{
		Data:      *info,
		CachedAt:  now,
		ExpiresAt: now.Add(CacheValidityDuration),
		CacheKey:  generateCacheKey(),
	}

	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(GetCachePath(), data, filePermissions)
}

func fetchAccessInfo() (*AccessInfoResult, error) {
	result := &AccessInfoResult{}

	// 1. Fetch IPv4 from multiple sources and verify
	ipv4Results, err := fetchIPFromMultipleSources(false) // false for IPv4
	if err != nil {
		return nil, fmt.Errorf("failed to get IPv4: %w", err)
	}
	ipv4, consistent := verifyConsistency(ipv4Results)
	if !consistent {
		return nil, &InconsistentIPError{
			Message: "IPv4 addresses from different providers do not match",
			Results: ipv4Results,
		}
	}
	result.IPv4 = ipv4

	// 2. Fetch IPv6 (optional)
	ipv6Results, _ := fetchIPFromMultipleSources(true) // true for IPv6
	if len(ipv6Results) > 0 {
		ipv6, _ := verifyConsistency(ipv6Results) // Ignore inconsistency for IPv6
		result.IPv6 = ipv6
	}

	// 3. Fetch GeoIP info
	if result.IPv4 != "" {
		geoInfo, err := fetchGeoIPFromMultipleSources(result.IPv4)
		if err != nil {
			log.Warn("Warning: failed to get GeoIP info: %v", err)
		} else {
			result.GeoInfo = geoInfo // For now, just take the first successful one
		}
	}

	return result, nil
}

func fetchIPFromMultipleSources(isIPv6 bool) (map[string]string, error) {
	type result struct {
		provider string
		ip       string
		err      error
	}

	providers := make([]IPProvider, len(IPProviders))
	copy(providers, IPProviders)
	sort.Slice(providers, func(i, j int) bool { return providers[i].Priority < providers[j].Priority })

	maxConcurrent := min(maxConcurrentProviders, len(providers))
	results := make(chan result, maxConcurrent)
	ctx, cancel := context.WithTimeout(context.Background(), providerTimeout)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < maxConcurrent; i++ {
		wg.Add(1)
		provider := providers[i]
		go func(p IPProvider) {
			defer wg.Done()
			url := p.IPv4URL
			if isIPv6 {
				url = p.IPv6URL
				if url == "" {
					return
				}
			}
			ip, err := fetchIP(ctx, url, p.NeedsCurlUA, p.ParseFunc)
			results <- result{provider: p.Name, ip: ip, err: err}
		}(provider)
	}

	wg.Wait()
	close(results)

	ipMap := make(map[string]string)
	for res := range results {
		if res.err == nil {
			// If fetching IPv6, verify the result is actually an IPv6 address
			if isIPv6 {
				// IPv6 addresses contain colons (:)
				if !strings.Contains(res.ip, ":") {
					log.Warn("Warning: IP provider %s returned IPv4 address when IPv6 was requested: %s", res.provider, res.ip)
					continue
				}
			}
			ipMap[res.provider] = res.ip
		} else {
			log.Warn("Warning: IP provider %s failed: %v", res.provider, res.err)
		}
	}

	if len(ipMap) == 0 && !isIPv6 { // Only error out if all IPv4 providers fail
		return nil, errors.New("all IP providers failed")
	}

	return ipMap, nil
}

func fetchIP(ctx context.Context, url string, needsCurlUA bool, parse func([]byte) (string, error)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	if needsCurlUA {
		req.Header.Set("User-Agent", "curl/7.88.1")
	}

	client := &http.Client{Timeout: clientTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Warn("Failed to close response body", "error", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return parse(body)
}

func fetchGeoIPFromMultipleSources(ip string) (*GeoIPInfo, error) {
	// For PoC, just use the first provider. A more robust implementation would query multiple.
	if len(GeoIPProviders) == 0 {
		return nil, errors.New("no GeoIP providers defined")
	}

	provider := GeoIPProviders[0] // Using the first one based on priority
	ctx, cancel := context.WithTimeout(context.Background(), providerTimeout)
	defer cancel()

	url := fmt.Sprintf(provider.URL, ip)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: clientTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Warn("Failed to close response body", "error", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return provider.ParseFunc(body, ip)
}

func verifyConsistency(results map[string]string) (string, bool) {
	if len(results) == 0 {
		return "", false
	}
	var firstIP string
	for _, ip := range results {
		if firstIP == "" {
			firstIP = ip
		}
		if ip != firstIP {
			return "", false
		}
	}
	return firstIP, true
}

func formatLocation(geo *GeoIPInfo) string {
	if geo.City != "" && geo.Country != "" {
		return fmt.Sprintf("%s, %s", geo.City, geo.Country)
	}
	if geo.Country != "" {
		return geo.Country
	}
	return "Unknown"
}
