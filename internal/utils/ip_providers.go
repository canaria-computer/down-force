package utils

import (
	"encoding/json"
	"strings"
)

// IPProvider defines the structure for an IP address provider.
type IPProvider struct {
	Name        string
	IPv4URL     string
	IPv6URL     string
	NeedsCurlUA bool
	ParseFunc   func([]byte) (string, error)
	Priority    int // Lower is higher priority
}

// GeoIPProvider defines the structure for a GeoIP information provider.
type GeoIPProvider struct {
	Name      string
	URL       string
	RateLimit string // For informational purposes
	ParseFunc func([]byte, string) (*GeoIPInfo, error)
	Priority  int
}

// IPProviders lists the supported public IP address providers.
var IPProviders = []IPProvider{
	{
		Name:        "ipify",
		IPv4URL:     "https://api.ipify.org?format=json",
		IPv6URL:     "https://api64.ipify.org?format=json",
		NeedsCurlUA: false,
		ParseFunc:   parseIPifyResponse,
		Priority:    1,
	},
	{
		Name:        "icanhazip",
		IPv4URL:     "https://ipv4.icanhazip.com",
		IPv6URL:     "https://ipv6.icanhazip.com",
		NeedsCurlUA: false,
		ParseFunc:   parsePlainTextResponse,
		Priority:    2,
	},
}

// GeoIPProviders lists the supported GeoIP information providers.
var GeoIPProviders = []GeoIPProvider{
	{
		Name:      "ip-api.com",
		URL:       "http://ip-api.com/json/%s",
		RateLimit: "45/minute (free)",
		ParseFunc: parseIPAPIResponse,
		Priority:  2,
	},
}

func parseIPifyResponse(body []byte) (string, error) {
	var result struct {
		IP string `json:"ip"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	return result.IP, nil
}

func parsePlainTextResponse(body []byte) (string, error) {
	return strings.TrimSpace(string(body)), nil
}

func parseIPAPIResponse(body []byte, ip string) (*GeoIPInfo, error) {
	var result struct {
		Status      string  `json:"status"`
		Message     string  `json:"message"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		Region      string  `json:"regionName"`
		City        string  `json:"city"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		Timezone    string  `json:"timezone"`
		ISP         string  `json:"isp"`
		Org         string  `json:"org"`
		AS          string  `json:"as"`
		Query       string  `json:"query"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Status == "fail" {
		return nil, &apiError{Provider: "ip-api.com", Message: result.Message}
	}

	asn, isp := parseASField(result.AS, result.ISP)

	return &GeoIPInfo{
		IP:      result.Query,
		Country: result.Country,
		City:    result.City,
		Region:  result.Region,
		ASN:     asn,
		ISP:     isp,
		Org:     result.Org,
	}, nil
}

// parseASField extracts the ASN number and combines the ISP info.
func parseASField(as, isp string) (string, string) {
	parts := strings.Fields(as)
	if len(parts) > 0 && strings.HasPrefix(parts[0], "AS") {
		return parts[0], isp
	}
	return as, isp
}
