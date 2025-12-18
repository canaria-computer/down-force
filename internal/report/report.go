package report

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
)

// ReportTemplate is the markdown template for the report
const ReportTemplate = `# Phishing Report

{{if .ReportID}}**Report ID:** {{.ReportID}}
{{end}}**Created At:** {{.GeneratedAt}}

---

## Takedown Request

Dear Abuse Team,

I am reporting a phishing site that is impersonating  [{{.Brand}}] ({{.LegitimateURL}}) in an attempt to steal credentials.
Could you please review this case and take appropriate action?

## Target Information

- **Impersonated Brand:** {{.Brand}}
- **Legitimate Domain:** {{.LegitimateDomain}}
- **Legitimate URL:** {{.LegitimateURL}}
- **Phishing URL:** {{.PhishingURL}}

## Access Details

- **Access From IPv4:** {{.AccessIPv4}}
{{if .AccessIPv6}}- **Access From IPv6:** {{.AccessIPv6}}
{{end}}- **Location:** {{.AccessLocation}}
- **ASN / ISP:** {{.AccessASN}} / {{.AccessISP}}
- **Timestamp:** {{.AccessTimestamp}}
- **User Agents Tested:** {{.UACount}} different browsers

## Phishing Site Infrastructure

### IP Addresses
- **IPv4:** {{.PhishingIPv4}}
{{if .PhishingIPv6}}- **IPv6:** {{.PhishingIPv6}}
{{end}}
### Hosting Information
- **ASN:** {{.HostingASN}}
- **ISP:** {{.HostingISP}}
- **Country:** {{.HostingCountry}}

## Redirect Chain

{{.RedirectChainDetails}}

## Evidence

- **Screenshots:** {{.ScreenshotCount}} files captured
{{if .HARCount}}- **HAR Files:** {{.HARCount}} network traces available
{{end}}{{if .HTMLCount}}- **Initial HTML:** {{.HTMLCount}} source files preserved
{{end}}
All evidence files are included in this report package.


{{if .Notes}}
## Notes

{{.Notes}}
{{end}}
{{if .AbuseContactsList}}## Abuse Contacts


{{.AbuseContactsList}}
{{end}}
---

**Note:**
Report ID: {{.ReportID}}
`

// ReportData holds the data for the report template
type ReportData struct {
	ReportID             string
	GeneratedAt          string
	Brand                string
	LegitimateDomain     string
	LegitimateURL        string
	PhishingURL          string
	AccessIPv4           string
	AccessIPv6           string
	AccessLocation       string
	AccessASN            string
	AccessISP            string
	AccessTimestamp      string
	UACount              int
	PhishingIPv4         string
	PhishingIPv6         string
	HostingASN           string
	HostingISP           string
	HostingCountry       string
	RedirectChainDetails string
	ScreenshotCount      int
	HARCount             int
	HTMLCount            int
	AbuseContactsList    string
	Notes                string
}

// Generate creates the Report.md file
func Generate(reportID string, cfg *config.EvidenceConfig, accessInfo *utils.AccessInfo, targetIPv4, targetIPv6 string, targetGeo *utils.GeoIPInfo, screenshots []string) error {
	// Format timestamp as "Local (Zone) / UTC (ISO 8601)"
	now := time.Now()
	localTime := now.Format("2006-01-02 15:04:05 (MST)")
	utcTime := now.UTC().Format(time.RFC3339)
	generatedAt := fmt.Sprintf("%s / %s", localTime, utcTime)

	accessTimestamp := accessInfo.Timestamp.Format("2006-01-02 15:04:05 (MST)") + " / " + accessInfo.Timestamp.UTC().Format(time.RFC3339)

	data := ReportData{
		ReportID:             reportID,
		GeneratedAt:          generatedAt,
		Brand:                cfg.Target.Brand,
		LegitimateDomain:     cfg.Target.LegitimateDomain,
		LegitimateURL:        cfg.Target.LegitimateURL,
		PhishingURL:          cfg.Target.URL,
		AccessIPv4:           accessInfo.FromIPv4,
		AccessIPv6:           accessInfo.FromIPv6,
		AccessLocation:       accessInfo.Country, // Country only
		AccessASN:            accessInfo.ASN,
		AccessISP:            accessInfo.ISP,
		AccessTimestamp:      accessTimestamp,
		UACount:              len(cfg.UserAgents),
		PhishingIPv4:         targetIPv4,
		PhishingIPv6:         targetIPv6,
		RedirectChainDetails: "", // Empty so it shows nothing (User requested to keep header but "don't display None")
		ScreenshotCount:      len(screenshots),
		HARCount:             0,
		HTMLCount:            0,
		AbuseContactsList:    "", // Empty, section will be hidden
		Notes:                cfg.Notes,
	}

	if targetGeo != nil {
		data.HostingASN = targetGeo.ASN
		data.HostingISP = targetGeo.ISP
		data.HostingCountry = targetGeo.Country
	} else {
		data.HostingASN = "Unknown"
		data.HostingISP = "Unknown"
		data.HostingCountry = "Unknown"
	}

	// Create report file
	reportPath := filepath.Join(reportID, "Report.md")
	f, err := os.Create(reportPath)
	if err != nil {
		return fmt.Errorf("failed to create report file: %w", err)
	}
	defer f.Close()

	tmpl, err := template.New("report").Parse(ReportTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse report template: %w", err)
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("failed to execute report template: %w", err)
	}

	return nil
}
