package report

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
)

//go:embed report.tmpl
var reportTemplate string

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
	SingleUA             string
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
func Generate(reportDir string, reportID string, cfg *config.EvidenceConfig, accessInfo *utils.AccessInfo, targetIPv4, targetIPv6 string, targetGeo *utils.GeoIPInfo, screenshots []string) error {
	now := time.Now()
	localTime := now.Format(time.RFC3339)
	utcTime := now.UTC().Format(time.RFC3339)
	generatedAt := fmt.Sprintf("%s / %s", localTime, utcTime)

	accessTimestamp := accessInfo.Timestamp.Format(time.RFC3339) + " / " + accessInfo.Timestamp.UTC().Format(time.RFC3339)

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
		SingleUA:             "",
		PhishingIPv4:         targetIPv4,
		PhishingIPv6:         targetIPv6,
		RedirectChainDetails: "", // Empty so it shows nothing (User requested to keep header but "don't display None")
		ScreenshotCount:      len(screenshots),
		HARCount:             0,
		HTMLCount:            0,
		AbuseContactsList:    "", // Empty, section will be hidden
		Notes:                cfg.Notes,
	}

	if data.UACount == 1 {
		data.SingleUA = cfg.UserAgents[0].UserAgentString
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
	reportPath := filepath.Join(reportDir, "Report.md")
	f, err := os.Create(reportPath)
	if err != nil {
		return fmt.Errorf("failed to create report file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && cerr != os.ErrClosed {
			err = errors.Join(err, cerr)
		}
	}()

	tmpl, err := template.New("report").Parse(reportTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse report template: %w", err)
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("failed to execute report template: %w", err)
	}

	return nil
}
