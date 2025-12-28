package customdevices

import (
	"github.com/go-rod/rod/lib/devices"
)

var registry = make(map[string]devices.Device)

func register(name string, device devices.Device) devices.Device {
	registry[name] = device
	return device
}

func GetAllDevices() map[string]devices.Device {
	result := make(map[string]devices.Device, len(registry))
	for k, v := range registry {
		result[k] = v
	}
	return result
}

var (
	IPhone14_JP = register("iPhone 14", devices.Device{
		Title:          "iPhone 14",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/99.0.4844.47 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 844, Height: 390},
			Vertical:         devices.ScreenSize{Width: 390, Height: 844},
		},
	})

	IPhone14Plus_JP = register("iPhone 14 Plus", devices.Device{
		Title:          "iPhone 14 Plus",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/99.0.4844.47 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 926, Height: 428},
			Vertical:         devices.ScreenSize{Width: 428, Height: 926},
		},
	})

	IPhone14Pro_JP = register("iPhone 14 Pro", devices.Device{
		Title:          "iPhone 14 Pro",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/99.0.4844.47 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 852, Height: 393},
			Vertical:         devices.ScreenSize{Width: 393, Height: 852},
		},
	})

	IPhone14ProMax_JP = register("iPhone 14 Pro Max", devices.Device{
		Title:          "iPhone 14 Pro Max",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/99.0.4844.47 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 932, Height: 430},
			Vertical:         devices.ScreenSize{Width: 430, Height: 932},
		},
	})

	IPhone13ProMax_JP = register("iPhone 13 Pro Max", devices.Device{
		Title:          "iPhone 13 Pro Max",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 926, Height: 428},
			Vertical:         devices.ScreenSize{Width: 428, Height: 926},
		},
	})

	IPhone13Pro_JP = register("iPhone 13 Pro", devices.Device{
		Title:          "iPhone 13 Pro",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 844, Height: 390},
			Vertical:         devices.ScreenSize{Width: 390, Height: 844},
		},
	})

	IPhone13_JP = register("iPhone 13", devices.Device{
		Title:          "iPhone 13",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 844, Height: 390},
			Vertical:         devices.ScreenSize{Width: 390, Height: 844},
		},
	})

	IPhone13Mini_JP = register("iPhone 13 mini", devices.Device{
		Title:          "iPhone 13 mini",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 812, Height: 375},
			Vertical:         devices.ScreenSize{Width: 375, Height: 812},
		},
	})

	IPhone12ProMax_JP = register("iPhone 12 Pro Max", devices.Device{
		Title:          "iPhone 12 Pro Max",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 926, Height: 428},
			Vertical:         devices.ScreenSize{Width: 428, Height: 926},
		},
	})

	IPhone12Pro_JP = register("iPhone 12 Pro", devices.Device{
		Title:          "iPhone 12 Pro",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 844, Height: 390},
			Vertical:         devices.ScreenSize{Width: 390, Height: 844},
		},
	})

	IPhone12_JP = register("iPhone 12", devices.Device{
		Title:          "iPhone 12",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 844, Height: 390},
			Vertical:         devices.ScreenSize{Width: 390, Height: 844},
		},
	})

	IPhone12Mini_JP = register("iPhone 12 mini", devices.Device{
		Title:          "iPhone 12 mini",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 15_0_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/11.2 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 780, Height: 360},
			Vertical:         devices.ScreenSize{Width: 360, Height: 780},
		},
	})

	IPhone11_JP = register("iPhone 11", devices.Device{
		Title:          "iPhone 11",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.4 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2,
			Horizontal:       devices.ScreenSize{Width: 896, Height: 414},
			Vertical:         devices.ScreenSize{Width: 414, Height: 896},
		},
	})

	IPhone11Pro_JP = register("iPhone 11 Pro", devices.Device{
		Title:          "iPhone 11 Pro",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.4 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 812, Height: 375},
			Vertical:         devices.ScreenSize{Width: 375, Height: 812},
		},
	})

	IPhone11ProMax_JP = register("iPhone 11 Pro Max", devices.Device{
		Title:          "iPhone 11 Pro Max",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 896, Height: 414},
			Vertical:         devices.ScreenSize{Width: 414, Height: 896},
		},
	})

	IPad10_2_2019_JP = register("iPad 10.2\" (2019)", devices.Device{
		Title:          "iPad 10.2\" (2019)",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Safari/605.1.15",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2,
			Horizontal:       devices.ScreenSize{Width: 1080, Height: 810},
			Vertical:         devices.ScreenSize{Width: 810, Height: 1080},
		},
	})

	IPhoneXs_JP = register("iPhone Xs", devices.Device{
		Title:          "iPhone Xs",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 12_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/12.0 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 812, Height: 375},
			Vertical:         devices.ScreenSize{Width: 375, Height: 812},
		},
	})

	IPhoneXsMax_JP = register("iPhone Xs Max", devices.Device{
		Title:          "iPhone Xs Max",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 12_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/12.0 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 896, Height: 414},
			Vertical:         devices.ScreenSize{Width: 414, Height: 896},
		},
	})

	IPhoneXR_JP = register("iPhone XR", devices.Device{
		Title:          "iPhone XR",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 12_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/12.0 Mobile/15E148 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2,
			Horizontal:       devices.ScreenSize{Width: 896, Height: 414},
			Vertical:         devices.ScreenSize{Width: 414, Height: 896},
		},
	})

	IPhoneX_JP = register("iPhone X", devices.Device{
		Title:          "iPhone X",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (iPhone; CPU iPhone OS 11_1 like Mac OS X) AppleWebKit/604.3.5 (KHTML, like Gecko) Version/11.0 Mobile/15B93 Safari/604.1",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 812, Height: 375},
			Vertical:         devices.ScreenSize{Width: 375, Height: 812},
		},
	})

	SamsungGalaxyS22Ultra_JP = register("Samsung Galaxy S22 Ultra", devices.Device{
		Title:          "Samsung Galaxy S22 Ultra",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 13; SM-S906U Build/TP1A.220624.014; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/108.0.5359.61 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3.33,
			Horizontal:       devices.ScreenSize{Width: 927, Height: 432},
			Vertical:         devices.ScreenSize{Width: 432, Height: 927},
		},
	})

	SamsungGalaxyS22Plus_JP = register("Samsung Galaxy S22+", devices.Device{
		Title:          "Samsung Galaxy S22+",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 13; SM-S906U Build/TP1A.220624.014; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/108.0.5359.61 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2.62,
			Horizontal:       devices.ScreenSize{Width: 893, Height: 412},
			Vertical:         devices.ScreenSize{Width: 412, Height: 893},
		},
	})

	SamsungGalaxyS22_JP = register("Samsung Galaxy S22", devices.Device{
		Title:          "Samsung Galaxy S22",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 12; SM-S906B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/104.0.5112.69 Crosswalk/104.0.5112.69 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2.83,
			Horizontal:       devices.ScreenSize{Width: 827, Height: 382},
			Vertical:         devices.ScreenSize{Width: 382, Height: 827},
		},
	})

	SamsungGalaxyS8_JP = register("Samsung Galaxy S8", devices.Device{
		Title:          "Samsung Galaxy S8",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 7.0; SM-G950U Build/NRD90M) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/62.0.3202.84 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3,
			Horizontal:       devices.ScreenSize{Width: 740, Height: 360},
			Vertical:         devices.ScreenSize{Width: 360, Height: 740},
		},
	})

	GooglePixel7Pro_JP = register("Google Pixel 7 Pro", devices.Device{
		Title:          "Google Pixel 7 Pro",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 13; Pixel 7 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 3.41,
			Horizontal:       devices.ScreenSize{Width: 914, Height: 422},
			Vertical:         devices.ScreenSize{Width: 422, Height: 914},
		},
	})

	GooglePixel7_JP = register("Google Pixel 7", devices.Device{
		Title:          "Google Pixel 7",
		Capabilities:   []string{"touch", "mobile"},
		UserAgent:      "Mozilla/5.0 (Linux; Android 12; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/96.0.4664.30 Mobile Safari/537.36",
		AcceptLanguage: "ja-JP,ja;q=0.9,en-US;q=0.8,en;q=0.7",
		Screen: devices.Screen{
			DevicePixelRatio: 2.74,
			Horizontal:       devices.ScreenSize{Width: 875, Height: 394},
			Vertical:         devices.ScreenSize{Width: 394, Height: 875},
		},
	})
)
