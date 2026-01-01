/*
Copyright © 2025 canaria-computer
*/
package config

import (
	"strings"

	"github.com/canaria-computer/down-force/internal/customdevices"
	"github.com/go-rod/rod/lib/devices"
)

// GetPresetDeviceByName retrieves a preset device by exact name match (case-sensitive).
// Returns nil if not found.
func GetPresetDeviceByName(name string) *devices.Device {
	allDevices := customdevices.GetAllDevices()

	if device, ok := allDevices[name]; ok {
		// Return a copy to avoid unintended mutations
		return &device
	}

	return nil
}

// GetAllPresetDevices returns all available preset devices.
func GetAllPresetDevices() map[string]devices.Device {
	return customdevices.GetAllDevices()
}

// SearchPresetDevices performs a case-insensitive search for preset devices.
// Returns matching devices and their names.
func SearchPresetDevices(query string) map[string]devices.Device {
	allDevices := customdevices.GetAllDevices()
	result := make(map[string]devices.Device)
	queryLower := strings.ToLower(query)

	for name, device := range allDevices {
		if strings.Contains(strings.ToLower(name), queryLower) ||
			strings.Contains(strings.ToLower(device.Title), queryLower) {
			result[name] = device
		}
	}

	return result
}
