/*
Copyright © 2025 canaria-computer
*/
package whois

import (
	"strings"
	"time"

	"github.com/openrdap/rdap"
)

// DomainStatus represents the status of a domain.
type DomainStatus int

const (
	// StatusOK indicates the domain is active and operational.
	StatusOK DomainStatus = iota
	// StatusClientHold indicates the domain is on client hold.
	StatusClientHold
	// StatusServerHold indicates the domain is on server hold.
	StatusServerHold
	// StatusPendingDelete indicates the domain is pending deletion.
	StatusPendingDelete
	// StatusRedemptionPeriod indicates the domain is in redemption period.
	StatusRedemptionPeriod
	// StatusUnknown indicates an unknown domain status.
	StatusUnknown
)

// String returns a human-readable status description.
func (s DomainStatus) String() string {
	switch s {
	case StatusOK:
		return "OK"
	case StatusClientHold:
		return "clientHold"
	case StatusServerHold:
		return "serverHold"
	case StatusPendingDelete:
		return "pendingDelete"
	case StatusRedemptionPeriod:
		return "redemptionPeriod"
	default:
		return "unknown"
	}
}

// ShouldAbort returns true if the domain status indicates the site is already down.
func (s DomainStatus) ShouldAbort() bool {
	switch s {
	case StatusClientHold, StatusServerHold, StatusPendingDelete, StatusRedemptionPeriod:
		return true
	default:
		return false
	}
}

// RDAPDomainResult represents the result of an RDAP domain lookup.
type RDAPDomainResult struct {
	Domain      string     `json:"domain"`
	Status      []string   `json:"status"`
	Registrar   string     `json:"registrar,omitempty"`
	CreatedDate *time.Time `json:"created_date,omitempty"`
	ExpiresDate *time.Time `json:"expires_date,omitempty"`
	UpdatedDate *time.Time `json:"updated_date,omitempty"`
	AbuseEmails []string   `json:"abuse_emails"`
	NameServers []string   `json:"name_servers,omitempty"`
	Error       string     `json:"error,omitempty"`
}

// RDAPIPResult represents the result of an RDAP IP lookup.
type RDAPIPResult struct {
	IP          string   `json:"ip"`
	Network     string   `json:"network,omitempty"`
	Name        string   `json:"name,omitempty"`
	Country     string   `json:"country,omitempty"`
	AbuseEmails []string `json:"abuse_emails"`
	Error       string   `json:"error,omitempty"`
}

// LookupDomain performs RDAP lookup for a domain.
func LookupDomain(domain string) (*RDAPDomainResult, error) {
	result := &RDAPDomainResult{
		Domain: domain,
	}

	client := &rdap.Client{}
	domainResp, err := client.QueryDomain(domain)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}

	// Extract status
	result.Status = domainResp.Status

	// Extract registrar from entities
	for _, entity := range domainResp.Entities {
		for _, role := range entity.Roles {
			if role == "registrar" {
				if entity.VCard != nil {
					result.Registrar = extractVCardFN(entity.VCard)
				}
			}
		}
	}

	// Extract dates
	for _, event := range domainResp.Events {
		switch event.Action {
		case "registration":
			result.CreatedDate = parseRDAPDate(event.Date)
		case "expiration":
			result.ExpiresDate = parseRDAPDate(event.Date)
		case "last changed":
			result.UpdatedDate = parseRDAPDate(event.Date)
		}
	}

	// Extract nameservers
	for _, ns := range domainResp.Nameservers {
		result.NameServers = append(result.NameServers, ns.LDHName)
	}

	// Extract abuse emails from entities
	result.AbuseEmails = extractAbuseEmailsFromEntities(domainResp.Entities)

	return result, nil
}

// LookupIP performs RDAP lookup for an IP address.
func LookupIP(ip string) (*RDAPIPResult, error) {
	result := &RDAPIPResult{
		IP: ip,
	}

	client := &rdap.Client{}
	ipResp, err := client.QueryIP(ip)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}

	result.Name = ipResp.Name
	result.Country = ipResp.Country

	// Format network range
	if ipResp.StartAddress != "" && ipResp.EndAddress != "" {
		result.Network = ipResp.StartAddress + " - " + ipResp.EndAddress
	}

	// Extract abuse emails from entities
	result.AbuseEmails = extractAbuseEmailsFromEntities(ipResp.Entities)

	return result, nil
}

// CheckDomainStatus analyzes the domain status and returns the overall status.
func CheckDomainStatus(result *RDAPDomainResult) DomainStatus {
	for _, status := range result.Status {
		statusLower := strings.ToLower(status)

		if strings.Contains(statusLower, "clienthold") {
			return StatusClientHold
		}
		if strings.Contains(statusLower, "serverhold") {
			return StatusServerHold
		}
		if strings.Contains(statusLower, "pendingdelete") {
			return StatusPendingDelete
		}
		if strings.Contains(statusLower, "redemptionperiod") {
			return StatusRedemptionPeriod
		}
	}

	return StatusOK
}

// extractAbuseEmailsFromEntities extracts abuse contact emails from RDAP entities
func extractAbuseEmailsFromEntities(entities []rdap.Entity) []string {
	var emails []string
	seen := make(map[string]bool)

	var processEntity func(entity rdap.Entity)
	processEntity = func(entity rdap.Entity) {
		isAbuse := false
		for _, role := range entity.Roles {
			if strings.ToLower(role) == "abuse" {
				isAbuse = true
				break
			}
		}

		if isAbuse && entity.VCard != nil {
			email := extractVCardEmail(entity.VCard)
			if email != "" && !seen[email] {
				seen[email] = true
				emails = append(emails, email)
			}
		}

		for _, subEntity := range entity.Entities {
			processEntity(subEntity)
		}
	}

	for _, entity := range entities {
		processEntity(entity)
	}

	return emails
}

// extractVCardFN extracts the formatted name (FN) from a VCard
func extractVCardFN(vcard *rdap.VCard) string {
	if vcard == nil {
		return ""
	}

	// VCard is a wrapper around jCard format
	// Access the Properties field which contains the vCard properties
	for _, prop := range vcard.Properties {
		if prop.Name == "fn" {
			if v, ok := prop.Value.(string); ok {
				return v
			}
		}
	}

	return ""
}

// extractVCardEmail extracts email from a VCard
func extractVCardEmail(vcard *rdap.VCard) string {
	if vcard == nil {
		return ""
	}

	for _, prop := range vcard.Properties {
		if prop.Name == "email" {
			if v, ok := prop.Value.(string); ok {
				return v
			}
		}
	}

	return ""
}

// parseRDAPDate parses an RDAP date string
func parseRDAPDate(dateStr string) *time.Time {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return &t
		}
	}
	return nil
}
