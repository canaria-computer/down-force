/*
Copyright © 2025 canaria-computer
*/
package config

// UserAgentProfile represents a preset device profile for evidence collection
type UserAgentProfile struct {
	Name           string
	Mobile         bool
	DefaultEnabled bool
}

// BuiltinUserAgents contains references to preset device profiles from customdevices package
// These map preset device names directly to their configurations
var BuiltinUserAgents = map[string]UserAgentProfile{
	// Preset devices - use 'down-force devices' to view all available devices
	// All actual device configurations are defined in internal/customdevices/devices.go

	// iPhone devices
	"iPhone 14": {
		Name:           "iPhone 14",
		Mobile:         true,
		DefaultEnabled: false, // opt-in
	},
	"iPhone 14 Plus": {
		Name:           "iPhone 14 Plus",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 14 Pro": {
		Name:           "iPhone 14 Pro",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 14 Pro Max": {
		Name:           "iPhone 14 Pro Max",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 13 Pro Max": {
		Name:           "iPhone 13 Pro Max",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 13 Pro": {
		Name:           "iPhone 13 Pro",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 13": {
		Name:           "iPhone 13",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 13 mini": {
		Name:           "iPhone 13 mini",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 12 Pro Max": {
		Name:           "iPhone 12 Pro Max",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 12 Pro": {
		Name:           "iPhone 12 Pro",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 12": {
		Name:           "iPhone 12",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 12 mini": {
		Name:           "iPhone 12 mini",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 11": {
		Name:           "iPhone 11",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 11 Pro": {
		Name:           "iPhone 11 Pro",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone 11 Pro Max": {
		Name:           "iPhone 11 Pro Max",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone Xs": {
		Name:           "iPhone Xs",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone Xs Max": {
		Name:           "iPhone Xs Max",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone XR": {
		Name:           "iPhone XR",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"iPhone X": {
		Name:           "iPhone X",
		Mobile:         true,
		DefaultEnabled: false,
	},

	// iPad devices
	"iPad 10.2\" (2019)": {
		Name:           "iPad 10.2\" (2019)",
		Mobile:         true,
		DefaultEnabled: false,
	},

	// Samsung devices
	"Samsung Galaxy S22 Ultra": {
		Name:           "Samsung Galaxy S22 Ultra",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"Samsung Galaxy S22+": {
		Name:           "Samsung Galaxy S22+",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"Samsung Galaxy S22": {
		Name:           "Samsung Galaxy S22",
		Mobile:         true,
		DefaultEnabled: false,
	},
	"Samsung Galaxy S8": {
		Name:           "Samsung Galaxy S8",
		Mobile:         true,
		DefaultEnabled: false,
	},

	// Google Pixel devices
	"Google Pixel 7 Pro": {
		Name:           "Google Pixel 7 Pro",
		Mobile:         true,
		DefaultEnabled: true, // opt-out: new default device
	},
	"Google Pixel 7": {
		Name:           "Google Pixel 7",
		Mobile:         true,
		DefaultEnabled: false,
	},
}

// GetBuiltinUserAgentNames returns a slice of all builtin user agent names
func GetBuiltinUserAgentNames() []string {
	names := make([]string, 0, len(BuiltinUserAgents))
	for name := range BuiltinUserAgents {
		names = append(names, name)
	}
	return names
}

// GetDefaultUserAgentNames returns a slice of user agent names that are enabled by default (opt-out)
func GetDefaultUserAgentNames() []string {
	names := make([]string, 0)
	for name, ua := range BuiltinUserAgents {
		if ua.DefaultEnabled {
			names = append(names, name)
		}
	}
	return names
}

// GetBuiltinUserAgent returns a builtin user agent profile by name, or nil if not found
func GetBuiltinUserAgent(name string) *UserAgentProfile {
	if ua, ok := BuiltinUserAgents[name]; ok {
		return &ua
	}
	return nil
}

// IsDefaultEnabled returns true if the named user agent is enabled by default
func IsDefaultEnabled(name string) bool {
	if ua, ok := BuiltinUserAgents[name]; ok {
		return ua.DefaultEnabled
	}
	return false
}
