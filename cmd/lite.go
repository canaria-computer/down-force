/*
Copyright © 2025 canaria-computer
*/

// Package cmd implements the CLI commands for down-force evidence collection tool.
package cmd

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/canaria-computer/down-force/internal/appconfig"
	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/report"
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/canaria-computer/down-force/internal/whois"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/log"
	"github.com/disintegration/imaging"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
	"github.com/miekg/dns"
	"github.com/spf13/cobra"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
	"golang.org/x/net/idna"
)

const (
	// Image dimensions and layout
	fixedImageWidth   = 1920
	headerTextMarginX = 10
	// headerTextMarginY = 10
	charWidth    = 8
	lineHeight   = 16
	headerStartY = 20

	// Countdown and timing
	defaultCountdownSeconds = 3

	// File permissions
	dirPermissions = 0755
	// filePermissions = 0600
)

var (
	interactiveMode bool
	configPath      string
	browserPath     string
	noComplete      bool
	noMiniReport    bool
	idleTimeout     int
	overallTimeout  int
)

var liteCmd = &cobra.Command{
	Use:   "lite",
	Short: "Lite version of evidence collection",
	Long: `Lite version for quick evidence collection.
Supports interactive mode for pages requiring manual interaction (e.g., CAPTCHA, login).`,
	Run: func(cmd *cobra.Command, args []string) {
		executeLiteCollection(configPath, interactiveMode, browserPath, noComplete)
	},
}

func executeLiteCollection(confPath string, isInteractive bool, browserPath string, noComplete bool) {
	cfg, modified, err := config.LoadAndCompleteConfig(confPath)
	if err != nil {
		log.Fatalf("Failed to load config from %s: %v\n💡 Tip: Run 'down-force init' to create a config file", confPath, err)
	}

	if modified {
		log.Info("Configuration augmented with builtin user agents")
		if !noComplete {
			if err := config.SaveConfig(confPath, cfg); err != nil {
				log.Warn("Failed to save completed config", "error", err)
				log.Info("Continuing with in-memory config...")
			} else {
				log.Infof("✅ Updated %s with complete user agent strings", confPath)
			}
		}
	}

	if err := performPreflightChecks(cfg.Target.URL, cfg.UserAgents); err != nil {
		log.Fatalf("❌ Preflight check failed: %v", err)
	}

	accessInfo, err := utils.GetAccessInfo(false)
	if err != nil {
		log.Warn("Failed to get access info", "error", err)
		log.Warn("Continuing without access info - reports will be incomplete")
	} else {
		log.Info("Access info retrieved", "ip", accessInfo.FromIPv4, "country", accessInfo.Country)
	}

	reportID := generateReportID(cfg.ReportID)
	reportDir := getReportDir(reportID)

	if err := os.MkdirAll(reportDir, dirPermissions); err != nil {
		log.Fatalf("Failed to create report directory: %v", err)
	}
	log.Info("Report directory created", "path", reportDir, "id", reportID)

	// Create evidence snapshot with report_id
	snapshotPath := filepath.Join(reportDir, "evidence.snapshot.yaml")
	if err := createEvidenceSnapshot(cfg, reportID, snapshotPath); err != nil {
		log.Warn("Failed to create evidence snapshot", "error", err)
	} else {
		log.Info("Created evidence snapshot", "path", snapshotPath)
	}

	processUserAgents(cfg.Target.URL, cfg.UserAgents, reportDir, isInteractive, browserPath, accessInfo)
	generateReport(reportDir, cfg, accessInfo, cfg.Target.URL, reportID)

	log.Info("All processing completed")
}

func performPreflightChecks(targetURL string, userAgents []config.UserAgentConfig) error {
	uPre, err := url.Parse(targetURL)
	if err == nil {
		host := uPre.Hostname()
		if net.ParseIP(host) == nil {
			log.Info("Performing pre-flight domain check...", "domain", host)
			res, err := whois.LookupDomain(host)
			if err != nil {
				log.Warn("Failed to lookup domain info (non-fatal)", "error", err)
			} else {
				status := whois.CheckDomainStatus(res)
				log.Info("Domain status verified", "status", status.String())

				if status.ShouldAbort() {
					return fmt.Errorf("critical domain status: %s. the domain is likely inactive", status.String())
				}
			}
		}
	}

	checkUA := "Mozilla/5.0 (compatible; DownForce/1.0)"
	if len(userAgents) > 0 {
		checkUA = userAgents[0].UserAgentString
	}

	if err := utils.CheckReachability(targetURL, checkUA); err != nil {
		return fmt.Errorf("target URL %s is unreachable. aborting", targetURL)
	}

	return nil
}

// generateReportID creates a unique report ID from config or UNIX timestamp.
// If configReportID is empty, returns "report-{timestamp}" format.
// If configReportID is provided, returns it as-is.
func generateReportID(configReportID string) string {
	if configReportID != "" {
		// Use the specified report_id as-is
		return configReportID
	}

	// Generate report-{timestamp} format for default case
	ts := time.Now().Unix()
	tsBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(tsBytes, uint64(ts))
	return fmt.Sprintf("report-%s", base58Encode(tsBytes))
}

// getReportDir returns the directory name directly
// (reportID is already in the correct format)
func getReportDir(reportID string) string {
	return reportID
}

// base58Encode encodes bytes to Base58 string
func base58Encode(data []byte) string {
	// Simple Base58 encoding using Bitcoin alphabet
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

	// Convert to big integer
	var num uint64
	for _, b := range data {
		num = num*256 + uint64(b)
	}

	if num == 0 {
		return string(alphabet[0])
	}

	// Encode
	var encoded []byte
	for num > 0 {
		encoded = append([]byte{alphabet[num%58]}, encoded...)
		num /= 58
	}

	return string(encoded)
}

func processUserAgents(targetURL string, userAgents []config.UserAgentConfig, reportDir string, isInteractive bool, browserPath string, accessInfo *utils.AccessInfo) {
	log.Info("Starting processing", "target", targetURL, "interactive", isInteractive)

	var successCount int
	var failureCount int

	for _, ua := range userAgents {
		log.Info("Processing User Agent", "name", ua.Name)

		uaDir := filepath.Join(reportDir, ua.Name)
		if err := os.MkdirAll(uaDir, dirPermissions); err != nil {
			log.Errorf("Failed to create UA directory %s: %v", uaDir, err)
			failureCount++
			continue
		}

		var err error
		if isInteractive {
			err = processInteractive(targetURL, ua, uaDir, accessInfo, browserPath)
		} else {
			err = processHeadless(targetURL, ua, uaDir, accessInfo, browserPath)
		}

		if err != nil {
			log.Errorf("Processing failed for %s: %v", ua.Name, err)
			failureCount++
		} else {
			successCount++
		}
	}

	log.Info("Processing completed", "success", successCount, "failed", failureCount, "total", len(userAgents))

	if successCount == 0 {
		log.Fatalf("All user agents failed to process")
	}
}

func processInteractive(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo, browserPath string) error {
	browser, page, err := initializeBrowser(browserPath, false)
	if err != nil {
		return err
	}
	defer func() {
		if err := browser.Close(); err != nil {
			log.Warn("Failed to close browser", "error", err)
		}
	}()

	if err := navigateAndSetup(page, targetURL, ua, true); err != nil {
		return err
	}

	if err := setInputBlocked(page, true); err != nil {
		return err
	}

	if err := setInputBlocked(page, false); err != nil {
		return err
	}

	confirmed, err := promptUserForCapture()
	if err != nil {
		return err
	}

	if !confirmed {
		log.Info("Screenshot cancelled by user")
		return nil
	}

	if err := setInputBlocked(page, true); err != nil {
		return err
	}

	performCountdown(defaultCountdownSeconds)

	log.Info("Capturing screenshot...")
	screenshotBytes, err := page.Screenshot(true, nil)
	if err != nil {
		return fmt.Errorf("screenshot failed: %w", err)
	}

	return saveScreenshot(screenshotBytes, targetURL, ua.UserAgentString, outputDir, accessInfo)
}

func processHeadless(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo, browserPath string) error {
	browser, page, err := initializeBrowser(browserPath, true)
	if err != nil {
		return err
	}
	defer func() {
		if err := browser.Close(); err != nil {
			log.Warn("Failed to close browser", "error", err)
		}
	}()

	if err := navigateAndSetup(page, targetURL, ua, false); err != nil {
		return err
	}

	screenshotBytes, err := page.Screenshot(true, nil)
	if err != nil {
		return fmt.Errorf("screenshot failed: %w", err)
	}

	return saveScreenshot(screenshotBytes, targetURL, ua.UserAgentString, outputDir, accessInfo)
}

func initializeBrowser(browserPath string, headless bool) (*rod.Browser, *rod.Page, error) {

	l := launcher.New().Headless(headless)
	if browserPath != "" {
		l.Bin(browserPath)
	}

	u, err := l.Launch()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	browser := rod.New().ControlURL(u)
	if err := browser.Connect(); err != nil {
		return nil, nil, fmt.Errorf("failed to connect to browser: %w", err)
	}

	page, err := stealth.Page(browser)
	if err != nil {
		if closeErr := browser.Close(); closeErr != nil {
			log.Warnf("failed to close browser during cleanup: %v", closeErr)
		}
		return nil, nil, fmt.Errorf("failed to create stealth page: %w", err)
	}

	return browser, page, nil
}

func navigateAndSetup(page *rod.Page, targetURL string, ua config.UserAgentConfig, isInteractive bool) error {
	appCfg := appconfig.GetConfig()

	if err := page.Navigate(targetURL); err != nil {
		return fmt.Errorf("failed to navigate to URL: %w", err)
	}

	// Use Emulate to set User-Agent, Viewport, and other device settings consistently
	if err := page.Emulate(ua.ToDeviceEmulation()); err != nil {
		return fmt.Errorf("failed to emulate device: %w", err)
	}

	// Double check user agent if it was overridden in config but not in device profile
	// (ToDeviceEmulation should handle this, but explicit check ensures config precedence if needed,
	// though ToDeviceEmulation implementation already prefers UA string from config)

	log.Info("Waiting for page load...")

	// Determine timeouts
	idleDuration := time.Duration(appCfg.Browser.IdleTimeout) * time.Second
	if idleTimeout >= 0 {
		idleDuration = time.Duration(idleTimeout) * time.Second
	}

	totalTimeout := time.Duration(appCfg.Browser.PageLoadTimeout) * time.Second
	if overallTimeout >= 0 {
		totalTimeout = time.Duration(overallTimeout) * time.Second
	}

	page = page.Timeout(totalTimeout)
	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("failed to wait for page load: %w", err)
	}

	if !isInteractive {
		log.Infof("Waiting for network idle (idle: %s, timeout: %s)...", idleDuration, totalTimeout)

		ctx, cancel := context.WithTimeout(context.Background(), totalTimeout)
		defer cancel()

		timeoutPage := page.Context(ctx)
		restore := page.EnableDomain(&proto.NetworkEnable{})
		defer restore()

		wait := timeoutPage.WaitRequestIdle(
			idleDuration,
			[]string{".*"},
			nil,
			[]proto.NetworkResourceType{
				proto.NetworkResourceTypeWebSocket,
				proto.NetworkResourceTypeEventSource,
			},
		)
		wait()

		if err := ctx.Err(); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Warn("Page did not resolve all network requests within timeout. Proceeding with capture...", "timeout", totalTimeout)
			} else {
				log.Warn("Error waiting for idle (proceeding)", "error", err)
			}
		}
	}

	return nil
}

func setInputBlocked(page *rod.Page, blocked bool) error {
	action := "blocking"
	if !blocked {
		action = "unblocking"
	}
	log.Debug(action + " user input via CDP")

	input := proto.InputSetIgnoreInputEvents{Ignore: blocked}
	if err := input.Call(page); err != nil {
		return fmt.Errorf("failed to %s input: %w", action, err)
	}
	return nil
}

func promptUserForCapture() (bool, error) {
	var confirm bool
	err := huh.NewConfirm().
		Title("Browser is ready. Interact if needed, then confirm to capture screenshot.").
		Affirmative("Capture Screenshot").
		Negative("Cancel").
		Value(&confirm).
		Run()

	if err != nil {
		return false, fmt.Errorf("user prompt failed: %w", err)
	}

	return confirm, nil
}

// performCountdown displays a countdown before taking action.
func performCountdown(seconds int) {
	fmt.Printf("Capturing in %d seconds...\n", seconds)
	for i := seconds; i > 0; i-- {
		fmt.Printf("%d...\n", i)
		time.Sleep(time.Second)
	}
}

// saveScreenshot saves the screenshot with header information to disk.
func saveScreenshot(data []byte, targetURL string, userAgent string, outputDir string, accessInfo *utils.AccessInfo) error {
	screenshotImg, err := imaging.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to decode screenshot: %w", err)
	}

	finalImage := screenshotImg
	if accessInfo != nil {
		finalImage, err = addHeaderToImage(screenshotImg, accessInfo, &targetURL, userAgent)
		if err != nil {
			return fmt.Errorf("failed to add header: %w", err)
		}

	}

	outputPath := filepath.Join(outputDir, "screenshot.png")
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	encoder := &png.Encoder{
		CompressionLevel: png.BestCompression,
	}
	if err := encoder.Encode(file, finalImage); err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}

	log.Info("Screenshot saved", "path", outputPath)
	return nil
}

// addHeaderToImage adds access information header to the screenshot.
func addHeaderToImage(baseImg image.Image, info *utils.AccessInfo, targetURL *string, userAgent string) (image.Image, error) {
	bounds := baseImg.Bounds()
	screenshotWidth := bounds.Dx()
	screenshotHeight := bounds.Dy()

	lines := buildHeaderLines(info, targetURL, userAgent)
	headerHeight := headerStartY + (len(lines) * lineHeight) + 10

	newImg := image.NewRGBA(image.Rect(0, 0, fixedImageWidth, headerHeight+screenshotHeight))

	draw.Draw(newImg, image.Rect(0, 0, fixedImageWidth, headerHeight), image.NewUniform(color.Black), image.Point{}, draw.Src)

	dstX := (fixedImageWidth - screenshotWidth) / 2
	screenshotRect := image.Rect(dstX, headerHeight, dstX+screenshotWidth, headerHeight+screenshotHeight)
	draw.Draw(newImg, screenshotRect, baseImg, image.Point{}, draw.Src)

	drawHeaderText(newImg, lines)

	return newImg, nil
}

// buildHeaderLines constructs the text lines for the screenshot header.
func buildHeaderLines(info *utils.AccessInfo, targetURL *string, userAgent string) []string {
	availableWidth := fixedImageWidth - (headerTextMarginX * 2)
	maxCharsPerLine := availableWidth / charWidth
	if maxCharsPerLine < 20 {
		maxCharsPerLine = 20
	}

	uaLines := wrapText(userAgent, maxCharsPerLine)
	now := info.Timestamp.UTC().Format(time.RFC3339)

	parsedURL, err := url.Parse(*targetURL)
	if err != nil {
		log.Warnf("Failed to parse target URL: %v", err)
		parsedURL = &url.URL{Host: "invalid-url"}
	}

	punycodeHost := parsedURL.Host
	if parsedURL.Host != "" {
		if asciiHost, err := idna.ToASCII(parsedURL.Host); err == nil {
			punycodeHost = asciiHost
		}
	}

	origin := fmt.Sprintf("%s://%s", parsedURL.Scheme, punycodeHost)
	fullURLCopy := *parsedURL
	fullURLCopy.Host = punycodeHost
	fullURL := fullURLCopy.String()

	maxOriginLen := maxCharsPerLine - 14
	maxFullURLLen := maxCharsPerLine - 14
	truncatedOrigin := truncateString(origin, maxOriginLen)
	truncatedFullURL := truncateString(fullURL, maxFullURLLen)

	lines := []string{
		fmt.Sprintf("Access Information - %s", now),
		string(bytes.Repeat([]byte("-"), maxCharsPerLine)),
		fmt.Sprintf("Origin:       %s", truncatedOrigin),
		fmt.Sprintf("Full URL:     %s", truncatedFullURL),
	}

	if len(uaLines) > 0 {
		lines = append(lines, "User-Agent:   "+uaLines[0])
		for i := 1; i < len(uaLines); i++ {
			lines = append(lines, "              "+uaLines[i])
		}
	} else {
		lines = append(lines, "User-Agent:   "+userAgent)
	}

	lines = append(lines, string(bytes.Repeat([]byte("-"), maxCharsPerLine)))

	wrapField := func(label, value string) {
		fullLine := fmt.Sprintf("%s%s", label, value)
		if len([]rune(fullLine)) <= maxCharsPerLine {
			lines = append(lines, fullLine)
		} else {
			lines = append(lines, wrapText(fullLine, maxCharsPerLine)...)
		}
	}

	wrapField("IPv4 Address: ", info.FromIPv4)
	if info.FromIPv6 != "" {
		wrapField("IPv6 Address: ", info.FromIPv6)
	}
	wrapField("Location:     ", info.Country)
	wrapField("ISP:          ", info.ISP)
	wrapField("ASN:          ", info.ASN)

	lines = append(lines, string(bytes.Repeat([]byte("-"), maxCharsPerLine)))

	return lines
}

// drawHeaderText renders text lines onto the image.
func drawHeaderText(img *image.RGBA, lines []string) {
	face := inconsolata.Regular8x16
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.White),
		Face: face,
	}

	for i, line := range lines {
		d.Dot = fixed.Point26_6{
			X: fixed.I(headerTextMarginX),
			Y: fixed.I(headerStartY + i*lineHeight),
		}
		d.DrawString(line)
	}
}

// wrapText splits text into multiple lines based on character limit.
func wrapText(text string, maxCharsPerLine int) []string {
	runes := []rune(text)
	if len(runes) <= maxCharsPerLine {
		return []string{text}
	}

	var lines []string
	for len(runes) > 0 {
		if len(runes) <= maxCharsPerLine {
			lines = append(lines, string(runes))
			break
		}
		lines = append(lines, string(runes[:maxCharsPerLine]))
		runes = runes[maxCharsPerLine:]
	}

	return lines
}

// truncateString truncates a string to maxLen characters with ellipsis.
func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen < 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-3]) + "..."
}

// generateReport creates the final markdown report.
func generateReport(reportDir string, cfg *config.EvidenceConfig, accessInfo *utils.AccessInfo, targetURL string, reportID string) {
	log.Info("Generating report...")

	targetIPv4, targetIPv6, targetGeo := resolveTargetInfo(targetURL)

	var screenshots []string
	if err := filepath.Walk(reportDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			log.Warn("Error walking directory", "path", path, "error", err)
			return nil // Continue walking despite errors
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".png") {
			screenshots = append(screenshots, path)
		}
		return nil
	}); err != nil {
		log.Warn("Failed to scan screenshots", "error", err)
	}

	appCfg := appconfig.GetConfig()
	if err := report.Generate(reportDir, reportID, cfg, appCfg, accessInfo, targetIPv4, targetIPv6, targetGeo, screenshots); err != nil {
		log.Errorf("Failed to generate report: %v", err)
		log.Warn("Evidence collection completed but report generation failed")
	} else {
		log.Info("Report generated successfully", "path", filepath.Join(reportDir, "Report.md"))
	}

	if !noMiniReport {
		if err := report.GenerateMini(reportDir, reportID, cfg, appCfg, accessInfo); err != nil {
			log.Errorf("Failed to generate mini report: %v", err)
			log.Warn("Full report generated but mini report generation failed")
		} else {
			log.Info("Mini report generated successfully", "path", filepath.Join(reportDir, "Report_mini.md"))
		}
	}
}

// isPublicIP checks if the IP address is a public unicast address.
func isPublicIP(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	// Reject loopback, link-local, multicast, private ranges
	if addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsMulticast() || addr.IsPrivate() {
		return false
	}
	// IPv4: check for reserved ranges
	if addr.Is4() {
		return !addr.IsUnspecified()
	}
	// IPv6: check for global unicast
	if addr.Is6() {
		return addr.IsGlobalUnicast()
	}
	return false
}

// lookupAddresses performs DNS resolution including HTTPS/SVCB record support.
// It tries both A/AAAA and HTTPS records, deduplicates results, and returns all public addresses.
func lookupAddresses(ctx context.Context, host string) ([]netip.Addr, error) {
	var addrs []netip.Addr

	// Try standard A/AAAA lookup
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err == nil && len(ips) > 0 {
		for _, ip := range ips {
			if addr, err := netip.ParseAddr(ip.String()); err == nil && isPublicIP(addr) {
				if !slices.Contains(addrs, addr) {
					addrs = append(addrs, addr)
				}
			}
		}
	} else if err != nil {
		log.Debug("Failed to lookup A/AAAA records", "host", host, "error", err)
	}

	// Always try HTTPS/SVCB records for additional endpoints
	if err := lookupHTTPSRecord(ctx, host, &addrs); err != nil {
		log.Debug("Failed to lookup HTTPS record", "host", host, "error", err)
	}

	if len(addrs) == 0 {
		return nil, fmt.Errorf("no public addresses found for %s", host)
	}

	return addrs, nil
}

// lookupHTTPSRecord attempts to resolve HTTPS (type 65) and SVCB (type 64) records.
func lookupHTTPSRecord(ctx context.Context, host string, addrs *[]netip.Addr) error {
	c := &dns.Client{}
	m := &dns.Msg{}
	m.SetQuestion(dns.Fqdn(host), dns.TypeHTTPS)

	// Use system resolver
	r, _, err := c.ExchangeContext(ctx, m, net.JoinHostPort("8.8.8.8", "53"))
	if err != nil {
		return err
	}

	for _, ans := range r.Answer {
		if https, ok := ans.(*dns.HTTPS); ok {
			for _, sv := range https.Value {
				if ips, ok := sv.(*dns.SVCBIPv4Hint); ok {
					for _, ip := range ips.Hint {
						if addr, err := netip.ParseAddr(ip.String()); err == nil && isPublicIP(addr) {
							if !slices.Contains(*addrs, addr) {
								*addrs = append(*addrs, addr)
							}
						}
					}
				}
				if ips, ok := sv.(*dns.SVCBIPv6Hint); ok {
					for _, ip := range ips.Hint {
						if addr, err := netip.ParseAddr(ip.String()); err == nil && isPublicIP(addr) {
							if !slices.Contains(*addrs, addr) {
								*addrs = append(*addrs, addr)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// resolveTargetInfo resolves IP addresses and geo information for the target.
func resolveTargetInfo(targetURL string) (string, string, *utils.GeoIPInfo) {
	u, err := url.Parse(targetURL)
	if err != nil {
		log.Warn("Failed to parse target URL", "url", targetURL, "error", err)
		return "", "", nil
	}

	host := u.Hostname()
	if host == "" {
		log.Warn("No hostname in target URL", "url", targetURL)
		return "", "", nil
	}

	// Create context with timeout for DNS resolution
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Perform DNS resolution with public IP filtering
	addrs, err := lookupAddresses(ctx, host)
	if err != nil {
		log.Warn("Failed to resolve target addresses", "host", host, "error", err)
		return "", "", nil
	}

	var ipv4Strs, ipv6Strs []string
	var primaryIP netip.Addr

	for _, addr := range addrs {
		if !isPublicIP(addr) {
			log.Debug("Skipping non-public IP", "ip", addr.String())
			continue
		}

		if addr.Is4() && len(ipv4Strs) == 0 {
			primaryIP = addr
		}
		if addr.Is4() {
			ipv4Strs = append(ipv4Strs, addr.String())
		} else {
			ipv6Strs = append(ipv6Strs, addr.String())
		}
	}

	// Set primary IP if IPv4 not found but IPv6 exists
	if !primaryIP.IsValid() && len(ipv6Strs) > 0 {
		if addr, err := netip.ParseAddr(ipv6Strs[0]); err == nil {
			primaryIP = addr
		}
	}

	var targetGeo *utils.GeoIPInfo
	if primaryIP.IsValid() {
		info, err := utils.GetGeoIPInfo(primaryIP.String())
		if err != nil {
			log.Warn("Failed to get target GeoIP info", "ip", primaryIP.String(), "error", err)
		} else {
			targetGeo = info
		}
	}

	return strings.Join(ipv4Strs, ", "), strings.Join(ipv6Strs, ", "), targetGeo
}

func init() {
	rootCmd.AddCommand(liteCmd)

	liteCmd.Flags().BoolVarP(&interactiveMode, "interactive", "i", false, "Enable interactive mode (headful browser, manual trigger)")
	liteCmd.Flags().StringVarP(&configPath, "config", "c", "evidence.yaml", "Path to evidence.yaml config file")
	liteCmd.Flags().StringVarP(&browserPath, "browser", "b", "", "Path to browser executable")
	liteCmd.Flags().BoolVar(&noComplete, "no-complete", false, "Disable auto-completion of user agent strings in config file")
	liteCmd.Flags().BoolVar(&noMiniReport, "no-mini-report", false, "Disable mini report generation")
	liteCmd.Flags().IntVar(&idleTimeout, "idle-timeout", -1, "Idle timeout in seconds (overrides config)")
	liteCmd.Flags().IntVar(&overallTimeout, "timeout", -1, "Overall page load timeout in seconds (overrides config)")
}

// createEvidenceSnapshot creates a snapshot of the evidence config with report_id included
func createEvidenceSnapshot(cfg *config.EvidenceConfig, reportID string, snapshotPath string) error {
	// Create a copy of the config to modify
	snapshotCfg := *cfg

	// If report_id is not set in the original config, add the generated one
	if snapshotCfg.ReportID == "" {
		snapshotCfg.ReportID = reportID
	}

	// Save the snapshot config with report_id
	return config.SaveConfig(snapshotPath, &snapshotCfg)
}
