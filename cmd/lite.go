/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"net/url"
	"time"

	"github.com/charmbracelet/log"

	"github.com/canaria-computer/down-force/internal/utils"
	"github.com/disintegration/imaging"
	"github.com/go-rod/rod"
	"github.com/spf13/cobra"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
	"golang.org/x/net/idna"
)

// liteCmd represents the lite command
var liteCmd = &cobra.Command{
	Use:   "lite",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("lite called")
		// PoC implementation
		targetURL := "https://www.example.com/very/long/url/with/some/unicode/?param=value012345678901234567890123456787901234567890123456789&other=value#fragment"
		fmt.Printf("Target URL: %s\n", targetURL)

		// Get Access Info
		accessInfo, err := utils.GetAccessInfo(false)
		if err != nil {
			log.Info("Warning: Failed to get access info: %v", err)
		}

		browser := rod.New().MustConnect()
		defer browser.MustClose()

		page := browser.MustPage(targetURL)
		page.MustWaitLoad()

		// Get User-Agent from browser using function form
		userAgent := page.MustEval(`()=>window.navigator.userAgent`).String()

		screenshotBytes := page.MustScreenshot()

		// Decode screenshot bytes into an image
		screenshotImg, err := imaging.Decode(bytes.NewReader(screenshotBytes))
		if err != nil {
			log.Fatalf("Failed to decode screenshot: %v", err)
		}

		finalImage := screenshotImg
		// Add header if access info is available
		if accessInfo != nil {
			finalImage, err = addHeaderToImage(screenshotImg, accessInfo, &targetURL, userAgent)
			if err != nil {
				log.Fatalf("Failed to add header to image: %v", err)
			}
		}

		screenshotPath := "screenshot.png"
		err = imaging.Save(finalImage, screenshotPath)
		if err != nil {
			log.Fatalf("Failed to save final image: %v", err)
		}

		log.Info("Screenshot saved to", "path", screenshotPath)
	},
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
	lines = append(lines, "User-Agent:   "+uaLines[0])
	for i := 1; i < len(uaLines); i++ {
		lines = append(lines, "              "+uaLines[i]) // Indent continuation lines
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

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// liteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// liteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
