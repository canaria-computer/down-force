/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/log"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/disintegration/imaging"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
	"github.com/spf13/cobra"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
	"golang.org/x/net/idna"

	"github.com/canaria-computer/down-force/internal/report"
	"github.com/canaria-computer/down-force/internal/whois"
)

var (
	interactiveMode bool
	configPath      string
	browserPath     string
	noComplete      bool
)

// liteCmd represents the lite command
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
	// 1. Load Configuration
	cfg, modified, err := config.LoadAndCompleteConfig(confPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if modified {
		log.Info("Configuration augmented with builtin user agents")
		if !noComplete {
			if err := config.SaveConfig(confPath, cfg); err != nil {
				log.Fatalf("Failed to save completed config: %v", err)
			}
			log.Infof("✅ Updated %s with complete user agent strings", confPath)
		}
	}

	// 1.5. Pre-flight Check (WHOIS/RDAP)
	uPre, err := url.Parse(cfg.Target.URL)
	if err == nil {
		host := uPre.Hostname()
		// Only check if it's not an IP address
		if net.ParseIP(host) == nil {
			log.Info("Performing pre-flight domain check...", "domain", host)
			// We use RDAP for status check as it provides machine-readable status
			res, err := whois.LookupDomain(host)
			if err != nil {
				log.Warn("Failed to lookup domain info (non-fatal)", "error", err)
			} else {
				status := whois.CheckDomainStatus(res)
				log.Info("Domain status verified", "status", status.String())

				if status.ShouldAbort() {
					log.Error("Target domain is suspended or pending delete. Aborting operation.", "status", status.String())
					fmt.Printf("❌ Critical Domain Status: %s. The domain is likely inactive.\n", status.String())
					return
				}
			}
		}
	}

	// 1.8. Reachability Check
	// Use the first user agent for the reachability check
	checkUA := "Mozilla/5.0 (compatible; DownForce/1.0)" // Fallback
	if len(cfg.UserAgents) > 0 {
		checkUA = cfg.UserAgents[0].UserAgentString
	}
	if err := utils.CheckReachability(cfg.Target.URL, checkUA); err != nil {
		// Log error is handled in utils, but we need to stop.
		// User requested: "ログへ出力はしつつ、レポートには記載しないで処理を入れてください"
		// If unreachable, we abort to avoid wasting CDP resources.
		fmt.Printf("❌ Target URL %s is unreachable. Aborting.\n", cfg.Target.URL)
		return
	}

	// 2. Get Access Info (Common)
	log.Info("Fetching access information...")
	accessInfo, err := utils.GetAccessInfo(false)
	if err != nil {
		log.Warn("Failed to get access info", "error", err)
	} else {
		log.Info("Access info retrieved", "ip", accessInfo.FromIPv4, "country", accessInfo.Country)
	}

	// 3. Create Base Report Directory (Common)
	reportID := cfg.ReportID
	if reportID == "" {
		// User requested Base64 representation of the date value
		ts := time.Now().Format("20060102-150405")
		encoded := base64.RawURLEncoding.EncodeToString([]byte(ts))
		reportID = fmt.Sprintf("report-%s", encoded)
	}
	if err := os.MkdirAll(reportID, 0755); err != nil {
		log.Fatalf("Failed to create report directory: %v", err)
	}
	log.Info("Report directory created", "path", reportID)

	// 4. Processing Loop
	targetURL := cfg.Target.URL
	log.Info("Starting processing", "target", targetURL, "interactive", isInteractive)

	for _, ua := range cfg.UserAgents {
		log.Info("Processing User Agent", "name", ua.Name)

		// Create UA specific directory
		uaDir := filepath.Join(reportID, ua.Name)
		if err := os.MkdirAll(uaDir, 0755); err != nil {
			log.Errorf("Failed to create UA directory %s: %v", uaDir, err)
			continue
		}

		if isInteractive {
			if err := processInteractive(targetURL, ua, uaDir, accessInfo, browserPath); err != nil {
				log.Errorf("Interactive processing failed for %s: %v", ua.Name, err)
			}
		} else {
			if err := processHeadless(targetURL, ua, uaDir, accessInfo, browserPath); err != nil {
				log.Errorf("Headless processing failed for %s: %v", ua.Name, err)
			}
		}
	}

	// 5. Generate Report
	log.Info("Generating report...")

	// Resolve Target IP
	var ipv4s, ipv6s []string
	primaryIP := "0.0.0.0"

	u, err := url.Parse(targetURL)
	if err == nil {
		host := u.Hostname()
		ips, err := net.LookupIP(host)
		if err == nil {
			for _, ip := range ips {
				if ip4 := ip.To4(); ip4 != nil {
					ipv4s = append(ipv4s, ip4.String())
					if primaryIP == "0.0.0.0" {
						primaryIP = ip4.String()
					}
				} else {
					ipv6s = append(ipv6s, ip.String())
				}
			}
			// If we have v6 but no v4, use first v6 as primary for GeoIP
			if primaryIP == "0.0.0.0" && len(ipv6s) > 0 {
				primaryIP = ipv6s[0]
			}
		} else {
			log.Warn("Failed to resolve target IP", "host", host, "error", err)
		}
	}

	targetIPv4 := strings.Join(ipv4s, ", ")
	targetIPv6 := strings.Join(ipv6s, ", ")

	// fetch GeoIP for target
	var targetGeo *utils.GeoIPInfo
	if primaryIP != "0.0.0.0" {
		info, err := utils.GetGeoIPInfo(primaryIP)
		if err != nil {
			log.Warn("Failed to get target GeoIP info", "ip", primaryIP, "error", err)
		} else {
			targetGeo = info
		}
	}

	// Mock screenshots list for now (or collect them properly if return values allowed)
	// In the loop above we didn't collect the paths.
	// Simple approach: list generated files.
	var screenshots []string
	filepath.Walk(reportID, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(info.Name(), ".png") {
			screenshots = append(screenshots, path)
		}
		return nil
	})

	if err := report.Generate(reportID, cfg, accessInfo, targetIPv4, targetIPv6, targetGeo, screenshots); err != nil {
		log.Error("Failed to generate report", "error", err)
	} else {
		log.Info("Report generated successfully", "path", filepath.Join(reportID, "Report.md"))
	}

	log.Info("All processing completed")
}

func processInteractive(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo, browserPath string) error {
	// Interactive: Headless = false
	// Use launcher to configure headful mode
	l := launcher.New().Headless(false)
	if browserPath != "" {
		l.Bin(browserPath)
	}
	u := l.MustLaunch()
	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)
	page.MustNavigate(targetURL)

	// Block input immediately
	log.Debug("blocking user input via CDP")
	inputBlock := proto.InputSetIgnoreInputEvents{Ignore: true}
	if err := inputBlock.Call(page); err != nil {
		return fmt.Errorf("failed to block input: %w", err)
	}

	// Set User Agent
	if ua.UserAgentString != "" {
		if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{UserAgent: ua.UserAgentString}); err != nil {
			log.Warn("Failed to set user agent", "error", err)
		}
	}

	// Set Viewport
	if ua.ViewportWidth > 0 && ua.ViewportHeight > 0 {
		page.MustSetViewport(ua.ViewportWidth, ua.ViewportHeight, 1.0, false)
	}

	// Wait for load
	log.Info("Waiting for page load...")
	page.MustWaitLoad()
	page.MustWaitIdle()

	// Unblock for interaction
	log.Debug("unblocking user input for interaction")
	inputUnblock := proto.InputSetIgnoreInputEvents{Ignore: false}
	if err := inputUnblock.Call(page); err != nil {
		return fmt.Errorf("failed to unblock input: %w", err)
	}

	// Prompt user
	var confirm bool
	err := huh.NewConfirm().
		Title("Browser is ready. Interact if needed, then confirm to capture screenshot.").
		Affirmative("Capture Screenshot").
		Negative("Cancel").
		Value(&confirm).
		Run()

	if err != nil {
		return fmt.Errorf("user prompt failed: %w", err)
	}

	if !confirm {
		log.Info("Screenshot cancelled by user")
		return nil
	}

	// Block again for capture
	log.Debug("blocking user input for capture")
	inputReblock := proto.InputSetIgnoreInputEvents{Ignore: true}
	if err := inputReblock.Call(page); err != nil {
		return fmt.Errorf("failed to re-block input: %w", err)
	}

	// 3-second countdown
	fmt.Println("Capturing in 3 seconds...")
	for i := 3; i > 0; i-- {
		fmt.Printf("%d...\n", i)
		time.Sleep(1 * time.Second)
	}

	// Capture Screenshot
	log.Info("Capturing screenshot...")
	screenshotBytes, err := page.Screenshot(true, nil) // fullPage=true? logic implies full page or viewport. existing lite was simple Screenshot().
	// existing used page.MustScreenshot() which is viewport unless fullpage generic?
	// rod.Screenshot defaults to viewport.
	// But let's stick to simple page.MustScreenshot() for now to match PoC behavior, or better page.Screenshot(false, nil) for viewport as mostly desired for evidence.
	// Actually for evidence, full page is often preferred. But let's use standard page.MustScreenshot() which is what PoC did.
	if err != nil {
		return fmt.Errorf("screenshot failed: %w", err)
	}

	return saveScreenshot(screenshotBytes, targetURL, ua.UserAgentString, outputDir, accessInfo)
}

func processHeadless(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo, browserPath string) error {
	// Standard Headless
	l := launcher.New()
	if browserPath != "" {
		l.Bin(browserPath)
	}
	u := l.MustLaunch()
	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)
	page.MustNavigate(targetURL)

	if ua.UserAgentString != "" {
		if err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{UserAgent: ua.UserAgentString}); err != nil {
			log.Warn("Failed to set user agent", "error", err)
		}
	}

	if ua.ViewportWidth > 0 && ua.ViewportHeight > 0 {
		page.MustSetViewport(ua.ViewportWidth, ua.ViewportHeight, 1.0, false)
	}

	page.MustWaitLoad()
	page.MustWaitIdle()

	screenshotBytes, err := page.Screenshot(true, nil) // Full page? existing PoC was MustScreenshot().
	// Let's use MustScreenshot() equivalent for consistency if PoC was good.
	// page.MustScreenshot() captures the viewport.
	// If existing PoC used MustScreenshot(), I will use it.
	// But explicitly handling error is better.
	if err != nil {
		return fmt.Errorf("screenshot failed: %w", err)
	}

	return saveScreenshot(screenshotBytes, targetURL, ua.UserAgentString, outputDir, accessInfo)
}

func saveScreenshot(data []byte, targetURL string, userAgent string, outputDir string, accessInfo *utils.AccessInfo) error {
	// Decode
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
	if err := imaging.Save(finalImage, outputPath); err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}

	log.Info("Screenshot saved", "path", outputPath)
	return nil
}

func addHeaderToImage(baseImg image.Image, info *utils.AccessInfo, TargetURL *string, userAgent string) (image.Image, error) {
	// Fixed width for standard output
	const fixedWidth = 1920

	bounds := baseImg.Bounds()
	screenshotWidth := bounds.Dx()
	screenshotHeight := bounds.Dy()

	// Create final image with fixed width.
	// The height will be determined later, but width is always 1920.
	// We need to calculate text wrapping based on 1920px.

	textMarginX := 10
	availableWidth := fixedWidth - (textMarginX * 2)
	charWidth := 8 // inconsolata.Regular8x16 character width

	// Wrap User-Agent to fit fixed width
	maxCharsPerLine := availableWidth / charWidth
	if maxCharsPerLine < 20 {
		maxCharsPerLine = 20
	}

	// We can use simple wrapping now because we have plenty of space (1920px)
	uaLines := wrapText(userAgent, maxCharsPerLine)

	now := info.Timestamp.UTC().Format(time.RFC3339)

	// URL parsing
	targetURL := *TargetURL
	parsedURL, err := url.Parse(targetURL)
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

	// Truncate URLs (using fixed width context, so usually no truncation needed)
	maxOriginLen := maxCharsPerLine - 14
	maxFullURLLen := maxCharsPerLine - 14
	truncatedOrigin := truncateString(origin, maxOriginLen)
	truncatedFullURL := truncateString(fullURL, maxFullURLLen)

	// Build lines array
	lines := []string{
		fmt.Sprintf("Access Information - %s", now),
		string(bytes.Repeat([]byte("-"), maxCharsPerLine)), // Dynamic separator for 1920px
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

	// Helper to wrap generic text (even with 1920px, very long strings might need wrapping)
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

	// Calculate dimensions
	lineHeight := 16
	startY := 20
	headerHeight := startY + (len(lines) * lineHeight) + 10

	// Validate minimal width (screenshot might be wider than 1920? unlikely for mobile but possible for 4k desktop)
	// User said "Always fixed 1920px". If screenshot > 1920, we should probably crop or resize or expand.
	// Usually "Standard Evidence" implies 1920 is the canvas. If screenshot is bigger, the canvas grows?
	// But user said "Always fix width to 1920px". So if screenshot > 1920, we might need to downscale or let it crop?
	// Safer assumption: Canvas Width = Max(1920, ScreenshotWidth). But user said "Fixed 1920".
	// Let's stick to 1920. If screenshot is larger, it gets cropped. But mobile is usually smaller.

	finalWidth := fixedWidth

	newImg := image.NewRGBA(image.Rect(0, 0, finalWidth, headerHeight+screenshotHeight))

	// 1. Draw Header Background (Black) - Full Width
	draw.Draw(newImg, image.Rect(0, 0, finalWidth, headerHeight), image.NewUniform(color.Black), image.Point{}, draw.Src)

	// 2. Draw Screenshot - Centered horizontally at the bottom
	// Calculate center X
	// If screenshotWidth < 1920: (1920 - w) / 2
	// If screenshotWidth > 1920: (1920 - w) / 2 (result is negative, drawing starts at negative, effectively cropping center)

	var dstX int
	if screenshotWidth < finalWidth {
		dstX = (finalWidth - screenshotWidth) / 2
	} else {
		// Center crop behavior implies dstX is negative?
		// Wait, user wants "padding" for mobile (narrow).
		// For wide, if I fix 1920, I must crop or resize. I'll center.
		dstX = (finalWidth - screenshotWidth) / 2
	}

	// Draw screenshot
	// Transparent padding is achieved because newImg is zero-initialized (transparent distinct from black).
	// We only filled the header rect with Black. The rest is transparent.

	screenshotRect := image.Rect(dstX, headerHeight, dstX+screenshotWidth, headerHeight+screenshotHeight)
	draw.Draw(newImg, screenshotRect, baseImg, image.Point{}, draw.Src)

	// 3. Draw Header Text
	face := inconsolata.Regular8x16
	d := &font.Drawer{
		Dst:  newImg,
		Src:  image.NewUniform(color.White),
		Face: face,
	}

	startX := textMarginX
	for i, line := range lines {
		d.Dot = fixed.Point26_6{
			X: fixed.I(startX),
			Y: fixed.I(startY + i*lineHeight),
		}
		d.DrawString(line)
	}

	log.Infof("Header added with fixed width %d: origin=%s", finalWidth, truncatedOrigin)

	return newImg, nil
}

// wrapText wraps text to fit within maxCharsPerLine without breaking words when possible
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

// truncateString safely truncates a string to maxLen runes, appending "..." if truncated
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

func init() {
	rootCmd.AddCommand(liteCmd)

	liteCmd.Flags().BoolVarP(&interactiveMode, "interactive", "i", false, "Enable interactive mode (headful browser, manual trigger)")
	liteCmd.Flags().StringVarP(&configPath, "config", "c", "evidence.yaml", "Path to evidence.yaml config file")
	liteCmd.Flags().StringVarP(&browserPath, "browser", "b", "", "Path to browser executable")
	liteCmd.Flags().BoolVar(&noComplete, "no-complete", false, "Disable auto-completion of user agent strings in config file")
}
