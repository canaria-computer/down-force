/*
Copyright © 2025 canaria-computer
*/
package config

// UserAgentProfile represents a browser profile for testing
type UserAgentProfile struct {
	Name            string
	UserAgentString string
	Screen          *ScreenConfig
	Mobile          bool
	TouchSupport    bool
	// DefaultEnabled indicates if this UA should be selected by default (opt-out)
	// If false, user needs to explicitly select it (opt-in)
	DefaultEnabled bool
}

// BuiltinUserAgents contains pre-defined user agent profiles
// These can be referenced by name in evidence.yaml without specifying the full UA string
var BuiltinUserAgents = map[string]UserAgentProfile{
	// Desktop Browsers
	"Desktop_Chrome": {
		Name:            "Desktop_Chrome",
		UserAgentString: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		Screen: &ScreenConfig{
			Horizontal: ScreenSizeConfig{Width: 1920, Height: 1080},
			Vertical:   ScreenSizeConfig{Width: 1080, Height: 1920}, // Assuming pivot
		},
		Mobile:         false,
		DefaultEnabled: true, // opt-out
	},
	"Desktop_Firefox": {
		Name:            "Desktop_Firefox",
		UserAgentString: "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0",
		Screen: &ScreenConfig{
			Horizontal: ScreenSizeConfig{Width: 1920, Height: 1080},
			Vertical:   ScreenSizeConfig{Width: 1080, Height: 1920},
		},
		Mobile:         false,
		DefaultEnabled: false, // opt-in
	},
	"Desktop_Safari": {
		Name:            "Desktop_Safari",
		UserAgentString: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_7_2) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Safari/605.1.15",
		Screen: &ScreenConfig{
			Horizontal: ScreenSizeConfig{Width: 1920, Height: 1080},
			Vertical:   ScreenSizeConfig{Width: 1080, Height: 1920},
		},
		Mobile:         false,
		DefaultEnabled: false, // opt-in
	},

	// Mobile Browsers
	"Mobile_Chrome": {
		Name:            "Mobile_Chrome",
		UserAgentString: "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.135 Mobile Safari/537.36",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 412, Height: 915},
			Horizontal: ScreenSizeConfig{Width: 915, Height: 412},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: true, // opt-out
	},
	"Mobile_Safari": {
		Name:            "Mobile_Safari",
		UserAgentString: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.2 Mobile/15E148 Safari/604.1",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 390, Height: 844},
			Horizontal: ScreenSizeConfig{Width: 844, Height: 390},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: true, // opt-out
	},
	"Mobile_Firefox": {
		Name:            "Mobile_Firefox",
		UserAgentString: "Mozilla/5.0 (Android 14; Mobile; rv:133.0) Gecko/133.0 Firefox/133.0",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 412, Height: 915},
			Horizontal: ScreenSizeConfig{Width: 915, Height: 412},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: false, // opt-in
	},
	"Samsung_Internet": {
		Name:            "Samsung_Internet",
		UserAgentString: "Mozilla/5.0 (Linux; Android 14; SAMSUNG SM-S928B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 412, Height: 915},
			Horizontal: ScreenSizeConfig{Width: 915, Height: 412},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: true, // opt-out
	},

	// WebView Browsers
	"Android_Webview_Google": {
		Name:            "Android_Webview_Google",
		UserAgentString: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.6778.135 Mobile Safari/537.36",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 412, Height: 915},
			Horizontal: ScreenSizeConfig{Width: 915, Height: 412},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: true, // opt-out
	},
	"Android_Webview_LINE": {
		Name:            "Android_Webview_LINE",
		UserAgentString: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.6778.135 Mobile Safari/537.36 Line/14.21.0",
		Screen: &ScreenConfig{
			Vertical:   ScreenSizeConfig{Width: 412, Height: 915},
			Horizontal: ScreenSizeConfig{Width: 915, Height: 412},
		},
		Mobile:         true,
		TouchSupport:   true,
		DefaultEnabled: false, // opt-in (special use case)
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
