package report

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
)

//go:embed report.tmpl
var reportTemplate string

//go:embed report_mini.tmpl
var reportMiniTemplate string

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
	Notes                string
	HasConsentConfig     bool
	Disclosure           bool
	ShareWithThirdParties  bool
	IdentityToThirdParties bool
	ShareWithSiteOwner     bool
	IdentityToSiteOwner    bool
}

// Generate creates the Report.md file
func Generate(reportDir string, reportID string, cfg *config.EvidenceConfig, appCfg *appconfig.AppConfig, accessInfo *utils.AccessInfo, targetIPv4, targetIPv6 string, targetGeo *utils.GeoIPInfo, screenshots []string) error {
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
		AccessLocation:       accessInfo.Country,
		AccessASN:            accessInfo.ASN,
		AccessISP:            accessInfo.ISP,
		AccessTimestamp:      accessTimestamp,
		UACount:              len(cfg.UserAgents),
		SingleUA:             "",
		PhishingIPv4:         targetIPv4,
		PhishingIPv6:         targetIPv6,
		RedirectChainDetails: "",
		ScreenshotCount:      len(screenshots),
		HARCount:             0,
		HTMLCount:            0,
		Notes:                cfg.Notes,
	}

	if appCfg != nil {
		consent := appCfg.Reporter.Consent
		hasAnyConsent := consent.Disclosure || consent.ShareWithThirdParties || consent.IdentityToThirdParties || consent.ShareWithSiteOwner || consent.IdentityToSiteOwner
		data.HasConsentConfig = hasAnyConsent
		data.Disclosure = consent.Disclosure
		data.ShareWithThirdParties = consent.ShareWithThirdParties
		data.IdentityToThirdParties = consent.IdentityToThirdParties
		data.ShareWithSiteOwner = consent.ShareWithSiteOwner
		data.IdentityToSiteOwner = consent.IdentityToSiteOwner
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

// GenerateMini creates the Report_mini.md file
func GenerateMini(reportDir string, reportID string, cfg *config.EvidenceConfig, appCfg *appconfig.AppConfig, accessInfo *utils.AccessInfo) error {
	now := time.Now()
	localTime := now.Format(time.RFC3339)
	utcTime := now.UTC().Format(time.RFC3339)
	generatedAt := fmt.Sprintf("%s / %s", localTime, utcTime)

	accessTimestamp := accessInfo.Timestamp.Format(time.RFC3339) + " / " + accessInfo.Timestamp.UTC().Format(time.RFC3339)

	data := ReportData{
		ReportID:        reportID,
		GeneratedAt:     generatedAt,
		Brand:           cfg.Target.Brand,
		LegitimateURL:   cfg.Target.LegitimateURL,
		PhishingURL:     cfg.Target.URL,
		AccessTimestamp: accessTimestamp,
		Notes:           cfg.Notes,
	}

	// Create mini report file
	reportPath := filepath.Join(reportDir, "Report_mini.md")
	f, err := os.Create(reportPath)
	if err != nil {
		return fmt.Errorf("failed to create mini report file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && cerr != os.ErrClosed {
			err = errors.Join(err, cerr)
		}
	}()

	tmpl, err := template.New("report_mini").Parse(reportMiniTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse mini report template: %w", err)
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("failed to execute mini report template: %w", err)
	}

	return nil
}
