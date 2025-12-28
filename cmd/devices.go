/*
Copyright © 2025 canaria-computer
*/
package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/canaria-computer/down-force/internal/customdevices"
	"github.com/charmbracelet/log"
	"github.com/go-rod/rod/lib/devices"
	"github.com/lithammer/fuzzysearch/fuzzy"
	"github.com/spf13/cobra"
)

var (
	deviceName string
)

// devicesCmd represents the devices command
var devicesCmd = &cobra.Command{
	Use:   "devices",
	Short: "List available preset device profiles",
	Long: `List available preset device profiles for evidence collection.

Device profiles contain predefined User-Agent strings, viewport sizes,
and device characteristics for common browsers and devices.

Examples:
  # List all available devices
  down-force devices

  # Search for devices by name (fuzzy search)
  down-force devices --name chrome
  down-force devices --name iphone
  down-force devices --name samsung`,
	Run: runDevices,
}

func init() {
	rootCmd.AddCommand(devicesCmd)
	devicesCmd.Flags().StringVarP(&deviceName, "name", "n", "", "Filter devices by name (fuzzy search)")
}

// DeviceInfo holds device information with its variable name
type DeviceInfo struct {
	Name         string
	VariableName string
	Device       devices.Device
}

func runDevices(cmd *cobra.Command, args []string) {
	allDevices := loadAllDevices()

	if deviceName != "" {
		filtered := searchDevices(allDevices, deviceName)
		if len(filtered) == 0 {
			log.Warnf("No devices found matching '%s'", deviceName)
			return
		}
		allDevices = filtered
	}

	sortDevicesByName(allDevices)
	displayDevices(allDevices)
}

// loadAllDevices retrieves all registered devices from customdevices package
func loadAllDevices() []DeviceInfo {
	deviceMap := customdevices.GetAllDevices()
	devices := make([]DeviceInfo, 0, len(deviceMap))

	for varName, device := range deviceMap {
		devices = append(devices, DeviceInfo{
			Name:         device.Title,
			VariableName: varName,
			Device:       device,
		})
	}

	return devices
}

// searchDevices performs fuzzy search on device names
func searchDevices(devices []DeviceInfo, query string) []DeviceInfo {
	exactMatches := findExactMatches(devices, query)
	if len(exactMatches) > 0 {
		return exactMatches
	}

	return findFuzzyMatches(devices, query)
}

// findExactMatches returns devices with exact name matches (case-insensitive)
func findExactMatches(devices []DeviceInfo, query string) []DeviceInfo {
	queryLower := strings.ToLower(query)
	var matches []DeviceInfo

	for _, dev := range devices {
		nameLower := strings.ToLower(dev.Name)
		varNameLower := strings.ToLower(dev.VariableName)

		if nameLower == queryLower || varNameLower == queryLower {
			matches = append(matches, dev)
		}
	}

	return matches
}

// findFuzzyMatches returns up to 5 devices with best fuzzy match scores
func findFuzzyMatches(devices []DeviceInfo, query string) []DeviceInfo {
	type scoredDevice struct {
		device DeviceInfo
		score  int
	}

	scored := make([]scoredDevice, 0, len(devices))

	for _, dev := range devices {
		nameScore := fuzzy.RankMatchFold(query, dev.Name)
		varScore := fuzzy.RankMatchFold(query, dev.VariableName)

		bestScore := nameScore
		if varScore > bestScore {
			bestScore = varScore
		}

		if bestScore > 0 {
			scored = append(scored, scoredDevice{
				device: dev,
				score:  bestScore,
			})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	maxResults := 5
	if len(scored) < maxResults {
		maxResults = len(scored)
	}

	matches := make([]DeviceInfo, maxResults)
	for i := 0; i < maxResults; i++ {
		matches[i] = scored[i].device
	}

	return matches
}

// sortDevicesByName sorts devices alphabetically by name
func sortDevicesByName(devices []DeviceInfo) {
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].Name < devices[j].Name
	})
}

// displayDevices prints device information to stdout
func displayDevices(devices []DeviceInfo) {
	fmt.Printf("Available devices: %d\n\n", len(devices))

	for _, dev := range devices {
		printDeviceDetails(dev)
	}
}

// printDeviceDetails prints detailed information for a single device
func printDeviceDetails(dev DeviceInfo) {
	log.Info("📱 Device: ",
		"name", dev.Name,
		"screen", fmt.Sprintf("%dx%d (DPR: %.2f)",
			dev.Device.Screen.Vertical.Width,
			dev.Device.Screen.Vertical.Height,
			dev.Device.Screen.DevicePixelRatio),
		"user_agent", truncateString(dev.Device.UserAgent, 80),
		"language", dev.Device.AcceptLanguage,
	)
}
