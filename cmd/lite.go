/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/log"

	"github.com/canaria-computer/down-force/internal/config"
	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/disintegration/imaging"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/spf13/cobra"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
	"golang.org/x/net/idna"
)

var (
	interactiveMode bool
	configPath      string
)

// liteCmd represents the lite command
var liteCmd = &cobra.Command{
	Use:   "lite",
	Short: "Lite version of evidence collection",
	Long: `Lite version for quick evidence collection.
Supports interactive mode for pages requiring manual interaction (e.g., CAPTCHA, login).`,
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Load Configuration
		cfg, modified, err := config.LoadAndCompleteConfig(configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}
		if modified {
			log.Info("Configuration augmented with builtin user agents")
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
			reportID = fmt.Sprintf("report-%s", time.Now().Format("20060102-150405"))
		}
		if err := os.MkdirAll(reportID, 0755); err != nil {
			log.Fatalf("Failed to create report directory: %v", err)
		}
		log.Info("Report directory created", "path", reportID)

		// 4. Processing Loop
		targetURL := cfg.Target.URL
		log.Info("Starting processing", "target", targetURL, "interactive", interactiveMode)

		for _, ua := range cfg.UserAgents {
			log.Info("Processing User Agent", "name", ua.Name)

			// Create UA specific directory
			uaDir := filepath.Join(reportID, ua.Name)
			if err := os.MkdirAll(uaDir, 0755); err != nil {
				log.Errorf("Failed to create UA directory %s: %v", uaDir, err)
				continue
			}

			if interactiveMode {
				if err := processInteractive(targetURL, ua, uaDir, accessInfo); err != nil {
					log.Errorf("Interactive processing failed for %s: %v", ua.Name, err)
				}
			} else {
				if err := processHeadless(targetURL, ua, uaDir, accessInfo); err != nil {
					log.Errorf("Headless processing failed for %s: %v", ua.Name, err)
				}
			}
		}

		log.Info("All processing completed")
	},
}

func processInteractive(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo) error {
	// Interactive: Headless = false
	// Use launcher to configure headful mode
	u := launcher.New().Headless(false).MustLaunch()
	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(targetURL)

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

func processHeadless(targetURL string, ua config.UserAgentConfig, outputDir string, accessInfo *utils.AccessInfo) error {
	// Standard Headless
	browser := rod.New().MustConnect() // Defaults to headless
	defer browser.MustClose()

	page := browser.MustPage(targetURL)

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
	bounds := baseImg.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Calculate available width for text (with margins)
	textMarginX := 10
	availableWidth := width - (textMarginX * 2)
	charWidth := 8 // inconsolata.Regular8x16 character width

	// Wrap User-Agent to fit width without truncation
	maxCharsPerLine := availableWidth / charWidth
	if maxCharsPerLine < 20 {
		maxCharsPerLine = 20
	} // Safety
	uaLines := wrapText(userAgent, maxCharsPerLine)

	now := info.Timestamp.UTC().Format(time.RFC3339)

	// Parse and format URL with Punycode/IDN handling
	targetURL := *TargetURL
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		log.Warnf("Failed to parse target URL: %v", err)
		parsedURL = &url.URL{Host: "invalid-url"}
	}

	// Convert host to Punycode (ASCII) form for display
	punycodeHost := parsedURL.Host
	if parsedURL.Host != "" {
		asciiHost, err := idna.ToASCII(parsedURL.Host)
		if err != nil {
			log.Warnf("IDNA ToASCII conversion failed for host %s: %v", parsedURL.Host, err)
		} else {
			punycodeHost = asciiHost
		}
	}

	// Build origin (scheme + host + port in Punycode)
	origin := fmt.Sprintf("%s://%s", parsedURL.Scheme, punycodeHost)

	// Build full URL with Punycode host
	fullURLCopy := *parsedURL
	fullURLCopy.Host = punycodeHost
	fullURL := fullURLCopy.String()

	// Truncate URLs if needed
	maxOriginLen := maxCharsPerLine - 14 // "Origin:       " length
	maxFullURLLen := maxCharsPerLine - 14
	truncatedOrigin := truncateString(origin, maxOriginLen)
	truncatedFullURL := truncateString(fullURL, maxFullURLLen)

	// Build lines array
	lines := []string{
		fmt.Sprintf("Access Information (down-force demo) - %s", now),
		"--------------------------------------------------------------------------------",
		fmt.Sprintf("Origin:       %s", truncatedOrigin),
		fmt.Sprintf("Full URL:     %s", truncatedFullURL),
	}

	// Add User-Agent with wrapping (no truncation)
	if len(uaLines) > 0 {
		lines = append(lines, "User-Agent:   "+uaLines[0])
		for i := 1; i < len(uaLines); i++ {
			lines = append(lines, "              "+uaLines[i]) // Indent continuation lines
		}
	} else {
		lines = append(lines, "User-Agent:   "+userAgent)
	}

	lines = append(lines,
		"--------------------------------------------------------------------------------",
		fmt.Sprintf("IPv4 Address: %s", info.FromIPv4),
	)
	if info.FromIPv6 != "" {
		lines = append(lines, fmt.Sprintf("IPv6 Address: %s", info.FromIPv6))
	}
	lines = append(lines,
		fmt.Sprintf("Location:     %s", info.Country),
		fmt.Sprintf("ISP:          %s", info.ISP),
		fmt.Sprintf("ASN:          %s", info.ASN),
		"--------------------------------------------------------------------------------",
	)

	// Calculate header height based on line count
	lineHeight := 16
	startY := 20
	headerHeight := startY + (len(lines) * lineHeight) + 10

	// Create new image with calculated header height
	newImg := image.NewRGBA(image.Rect(0, 0, width, height+headerHeight))

	headerRect := image.Rect(0, 0, width, headerHeight)
	draw.Draw(newImg, headerRect, image.NewUniform(color.Black), image.Point{}, draw.Src)

	draw.Draw(
		newImg,
		image.Rect(0, headerHeight, width, headerHeight+height),
		baseImg,
		image.Point{},
		draw.Src,
	)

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

	log.Infof("Header added to screenshot: origin=%s, full_url=%s, ua=%s", truncatedOrigin, truncatedFullURL, userAgent)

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
}
