package services

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"whats-fingerprint-api/models"
)

//
// ==========================
// MODELOS REAIS - BRASIL
// ==========================
//

// Xiaomi (23 modelos)
var XiaomiModels = []string{
	"Redmi Note 12", "Redmi Note 13", "Redmi Note 12 Pro", "Redmi Note 11", "Redmi Note 11S",
	"Redmi Note 10S", "Redmi Note 8", "Redmi Note 9", "Redmi 12", "Redmi 13C",
	"Redmi 9A", "Redmi 9C", "Redmi 10C", "POCO X5 Pro", "POCO X6 Pro", "POCO M6",
	"POCO F5", "POCO X3 Pro", "POCO X3 NFC", "POCO F3", "Xiaomi 12 Lite", "Xiaomi 11 Lite 5G NE",
}

// Samsung (23 modelos - mais vendidos no Brasil)
var SamsungModels = []string{
	"Galaxy S20 FE", "Galaxy S20 FE 5G", "Galaxy S21 FE", "Galaxy S22", "Galaxy S23", "Galaxy S23 FE",
	"Galaxy A54", "Galaxy A53 5G", "Galaxy A52s 5G", "Galaxy A34", "Galaxy A32", "Galaxy A24",
	"Galaxy A23", "Galaxy A14", "Galaxy A13", "Galaxy A04", "Galaxy A04e", "Galaxy A04s",
	"Galaxy A03 Core", "Galaxy A03", "Galaxy A01", "Galaxy A10s", "Galaxy M54", "Galaxy M14",
}

// Motorola (19 modelos - linha G e E populares)
var MotorolaModels = []string{
	"Moto G100", "Moto G84", "Moto G73", "Moto G72", "Moto G62", "Moto G60",
	"Moto G54", "Moto G53", "Moto G52", "Moto G42", "Moto G32", "Moto G30",
	"Moto G22", "Moto G9 Play", "Moto E22", "Moto E20", "Moto E40", "Moto E13",
	"Moto E7 Power", "Moto E6s", "Motorola Edge 30 Neo", "Motorola Edge 40",
}

// LG (10 modelos - série K popular)
var LGModels = []string{
	"LM-K520", "LM-Q630", "LG-K520", "LM-K510", "LG K41S", "LG K22+",
	"LG K22", "LG Velvet", "LG K40S", "LG K50S",
}

// Oppo (8 modelos)
var OppoModels = []string{
	"CPH2195", "CPH2457", "CPH2365", "CPH2239", "CPH2203", "CPH2363",
	"CPH2483", "Oppo A58", "Oppo A17", "Oppo Reno 10 5G", "Oppo A54", "Oppo A77",
}

// Realme (12 modelos)
var RealmeModels = []string{
	"RMX3511", "RMX3261", "RMX3085", "RMX3371", "Realme C55", "Realme C53",
	"Realme 11 Pro+", "Realme 12 Pro+", "Realme C67", "Realme 9i", "Realme 11x 5G", "Realme 7",
}

// Infinix (6 modelos - marca nova no Brasil)
var InfinixModels = []string{
	"Infinix Note 30 5G", "Infinix Hot 30i", "Infinix Note 12 Pro",
	"Infinix Hot 11S", "Infinix Smart 7", "Infinix Hot 20i",
}

// Asus (5 modelos)
var AsusModels = []string{
	"Zenfone 9", "Zenfone 8", "Zenfone Max Pro M2", "ROG Phone 5", "Zenfone Shot Plus",
}

// Positivo (1 modelo - marca brasileira)
var PositivoModels = []string{
	"Positivo Twist 4",
}

// Multilaser (2 modelos - marca brasileira)
var MultilaserModels = []string{
	"Multilaser G Max 2", "Multilaser F",
}

// iPhone (13 modelos - incluindo populares no Brasil)
var IPhoneModels = []string{
	"iPhone14,7", "iPhone14,8", "iPhone15,2", "iPhone15,3", "iPhone16,1", "iPhone16,2",
	"iPhone 11", "iPhone 12", "iPhone 13", "iPhone 13 Pro Max", "iPhone 15",
	"iPhone XR", "iPhone SE 3rd Gen",
}

//
// ==========================
// USER-AGENTS REAIS
// ==========================
//

func chromeAndroidUA(model, androidVersion string) string {
	m := strings.ReplaceAll(model, " ", "_")
	major := rand.Intn(40) + 120    // Chrome 120-160
	minor := rand.Intn(5000) + 4000 // Build 4000-9000
	patch := rand.Intn(300) + 100   // Patch 100-400

	return fmt.Sprintf(
		"Mozilla/5.0 (Linux; Android %s; %s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.%d.%d Mobile Safari/537.36",
		androidVersion, m, major, minor, patch,
	)
}

func safariIOSUA(ios string) string {
	return fmt.Sprintf(
		"Mozilla/5.0 (iPhone; CPU iPhone OS %s like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/%s Mobile/15E148 Safari/604.1",
		ios, strings.ReplaceAll(ios, "_", "."),
	)
}

func chromeWindowsUA() string {
	major := rand.Intn(40) + 120
	minor := rand.Intn(5000) + 4000
	patch := rand.Intn(300) + 100

	return fmt.Sprintf(
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.%d.%d Safari/537.36",
		major, minor, patch,
	)
}

//
// ==========================
// GENERATOR
// ==========================
//

type DynamicFingerprintGenerator struct{}

func NewDynamicGenerator() *DynamicFingerprintGenerator {
	rand.Seed(time.Now().UnixNano())
	return &DynamicFingerprintGenerator{}
}

func (g *DynamicFingerprintGenerator) GenerateRandomFingerprint(platform string) models.DeviceFingerprint {
	switch strings.ToLower(platform) {
	case "android":
		return g.generateAndroidDevice()
	case "ios":
		return g.generateIOSDevice()
	case "windows":
		return g.generateWindowsDevice()
	default:
		return g.generateAndroidDevice()
	}
}

//
// ==========================
// ANDROID
// ==========================
//

func (g *DynamicFingerprintGenerator) generateAndroidDevice() models.DeviceFingerprint {
	manufacturers := []struct {
		name   string
		brand  string
		models []string
	}{
		{"Xiaomi", "Xiaomi", XiaomiModels},
		{"Samsung", "Samsung", SamsungModels},
		{"Motorola", "Motorola", MotorolaModels},
		{"LG", "LG", LGModels},
		{"Oppo", "Oppo", OppoModels},
		{"Realme", "Realme", RealmeModels},
		{"Infinix", "Infinix", InfinixModels},
		{"Asus", "Asus", AsusModels},
		{"Positivo", "Positivo", PositivoModels},
		{"Multilaser", "Multilaser", MultilaserModels},
	}

	manufacturer := manufacturers[rand.Intn(len(manufacturers))]
	model := manufacturer.models[rand.Intn(len(manufacturer.models))]
	androidVersion := fmt.Sprint(rand.Intn(5) + 10) // Android 10-14

	userAgent := chromeAndroidUA(model, androidVersion)

	return models.DeviceFingerprint{
		DeviceID:           fmt.Sprintf("android-%d", time.Now().UnixNano()),
		Platform:           "android",
		OSVersion:          androidVersion,
		DeviceModel:        model,
		DeviceManufacturer: manufacturer.name,
		DeviceBrand:        manufacturer.brand,
		Browser: models.Browser{
			Name:        "Chrome",
			Version:     fmt.Sprintf("%d.0", rand.Intn(40)+120),
			UserAgent:   userAgent,
			Vendor:      "Google Inc.",
			AppCodeName: "Mozilla",
			AppName:     "Netscape",
			Product:     "Gecko",
			Platform:    "Linux armv8l",
		},
		Language: models.Language{
			Languages:      []string{"pt-BR", "pt", "en-US", "en"},
			Timezone:       "America/Sao_Paulo",
			TimezoneOffset: -180,
		},
		// Campos opcionais (não usados pelo WhatsApp mas mantidos para compatibilidade)
		Screen: models.Screen{
			Width:       1080,
			Height:      2400,
			PixelRatio:  2,
			ColorDepth:  24,
			Orientation: "portrait",
		},
		Hardware: models.Hardware{
			CPUCores:            rand.Intn(5) + 4, // 4-8 cores
			Memory:              rand.Intn(9)*1024 + 4096,
			MaxTouchPoints:      10,
			HardwareConcurrency: rand.Intn(5) + 4,
			ProductSub:          "20030107",
			Vendor:              "",
		},
		Location: models.Location{
			Country:     "BR",
			CountryCode: "BR",
		},
		Network: models.Network{
			IP:            g.generateRandomIP(),
			Proxy:         false,
			MobileConnect: true,
		},
		Features: models.Features{
			CookiesEnabled:    true,
			DoNotTrack:        false,
			JavaEnabled:       false,
			PDFViewerEnabled:  true,
			Webdriver:         false,
			JavascriptEnabled: true,
		},
		Fingerprints: models.Fingerprints{
			Canvas:      generateRandomHash(),
			WebGL:       generateRandomHash(),
			Audio:       generateRandomHash(),
			Fonts:       generateRandomHash(),
			ClientRects: generateRandomHash(),
		},
		Plugins: []models.Plugin{
			{Name: "PDF Viewer", Filename: "internal-pdf-viewer", Description: "Portable Document Format"},
		},
		MediaDevices: models.MediaDevices{
			AudioInput:  1,
			AudioOutput: 1,
			VideoInput:  2,
		},
		GeneratedAt: time.Now(),
		SourceType:  "dynamic-essentials",
	}
}

//
// ==========================
// iOS
// ==========================
//

func (g *DynamicFingerprintGenerator) generateIOSDevice() models.DeviceFingerprint {
	model := IPhoneModels[rand.Intn(len(IPhoneModels))]
	iosVersion := fmt.Sprintf("%d_%d", rand.Intn(4)+14, rand.Intn(4)) // iOS 14.0-17.3
	iosDisplay := strings.ReplaceAll(iosVersion, "_", ".")

	userAgent := safariIOSUA(iosVersion)

	return models.DeviceFingerprint{
		DeviceID:           fmt.Sprintf("ios-%d", time.Now().UnixNano()),
		Platform:           "ios",
		OSVersion:          iosDisplay,
		DeviceModel:        model,
		DeviceManufacturer: "Apple",
		DeviceBrand:        "Apple",
		Browser: models.Browser{
			Name:        "Safari",
			Version:     iosDisplay,
			UserAgent:   userAgent,
			Vendor:      "Apple",
			AppCodeName: "Mozilla",
			AppName:     "Netscape",
			Product:     "Gecko",
			Platform:    "iPhone",
		},
		Language: models.Language{
			Languages:      []string{"pt-BR", "pt", "en-US", "en"},
			Timezone:       "America/Sao_Paulo",
			TimezoneOffset: -180,
		},
		Screen: models.Screen{
			Width:       1170,
			Height:      2532,
			PixelRatio:  3,
			ColorDepth:  24,
			Orientation: "portrait",
		},
		Hardware: models.Hardware{
			CPUCores:            6,
			Memory:              6144,
			MaxTouchPoints:      10,
			HardwareConcurrency: 6,
			ProductSub:          "20030107",
			Vendor:              "Apple Computer, Inc.",
		},
		Location: models.Location{
			Country:     "BR",
			CountryCode: "BR",
		},
		Network: models.Network{
			IP:            g.generateRandomIP(),
			Proxy:         false,
			MobileConnect: true,
		},
		Features: models.Features{
			CookiesEnabled:    true,
			DoNotTrack:        false,
			JavaEnabled:       false,
			PDFViewerEnabled:  true,
			Webdriver:         false,
			JavascriptEnabled: true,
		},
		Fingerprints: models.Fingerprints{
			Canvas:      generateRandomHash(),
			WebGL:       generateRandomHash(),
			Audio:       generateRandomHash(),
			Fonts:       generateRandomHash(),
			ClientRects: generateRandomHash(),
		},
		Plugins: []models.Plugin{
			{Name: "PDF Viewer", Filename: "internal-pdf-viewer", Description: "Portable Document Format"},
		},
		MediaDevices: models.MediaDevices{
			AudioInput:  1,
			AudioOutput: 1,
			VideoInput:  1,
		},
		GeneratedAt: time.Now(),
		SourceType:  "dynamic-essentials",
	}
}

//
// ==========================
// WINDOWS
// ==========================
//

func (g *DynamicFingerprintGenerator) generateWindowsDevice() models.DeviceFingerprint {
	userAgent := chromeWindowsUA()

	return models.DeviceFingerprint{
		DeviceID:           fmt.Sprintf("windows-%d", time.Now().UnixNano()),
		Platform:           "windows",
		OSVersion:          "10.0",
		DeviceModel:        "Windows Desktop",
		DeviceManufacturer: "GenericPC",
		DeviceBrand:        "GenericPC",
		Browser: models.Browser{
			Name:        "Chrome",
			Version:     fmt.Sprintf("%d.0", rand.Intn(40)+120),
			UserAgent:   userAgent,
			Vendor:      "Google Inc.",
			AppCodeName: "Mozilla",
			AppName:     "Netscape",
			Product:     "Gecko",
			Platform:    "Win32",
		},
		Language: models.Language{
			Languages:      []string{"pt-BR", "pt", "en-US", "en"},
			Timezone:       "America/Sao_Paulo",
			TimezoneOffset: -180,
		},
		Screen: models.Screen{
			Width:       1920,
			Height:      1080,
			PixelRatio:  1,
			ColorDepth:  24,
			Orientation: "landscape",
		},
		Hardware: models.Hardware{
			CPUCores:            rand.Intn(13) + 4, // 4-16 cores
			Memory:              rand.Intn(57)*1024 + 8192,
			MaxTouchPoints:      0,
			HardwareConcurrency: rand.Intn(13) + 4,
			ProductSub:          "20030107",
			Vendor:              "Google Inc.",
		},
		Location: models.Location{
			Country:     "BR",
			CountryCode: "BR",
		},
		Network: models.Network{
			IP:            g.generateRandomIP(),
			Proxy:         false,
			MobileConnect: false,
		},
		Features: models.Features{
			CookiesEnabled:    true,
			DoNotTrack:        false,
			JavaEnabled:       false,
			PDFViewerEnabled:  true,
			Webdriver:         false,
			JavascriptEnabled: true,
		},
		Fingerprints: models.Fingerprints{
			Canvas:      generateRandomHash(),
			WebGL:       generateRandomHash(),
			Audio:       generateRandomHash(),
			Fonts:       generateRandomHash(),
			ClientRects: generateRandomHash(),
		},
		Plugins: []models.Plugin{
			{Name: "PDF Viewer", Filename: "internal-pdf-viewer", Description: "Portable Document Format"},
			{Name: "Chrome PDF Viewer", Filename: "internal-pdf-viewer", Description: "Portable Document Format"},
		},
		MediaDevices: models.MediaDevices{
			AudioInput:  2,
			AudioOutput: 2,
			VideoInput:  1,
		},
		GeneratedAt: time.Now(),
		SourceType:  "dynamic-essentials",
	}
}

//
// ==========================
// PUBLIC METHODS (Para FingerprintPool)
// ==========================
//

// GenerateAndroid gera fingerprint Android aleatória
func (g *DynamicFingerprintGenerator) GenerateAndroid() *models.DeviceFingerprint {
	device := g.generateAndroidDevice()
	return &device
}

// GenerateIOS gera fingerprint iOS aleatória
func (g *DynamicFingerprintGenerator) GenerateIOS() *models.DeviceFingerprint {
	device := g.generateIOSDevice()
	return &device
}

// GenerateWindowsNotebook gera fingerprint Windows Notebook
func (g *DynamicFingerprintGenerator) GenerateWindowsNotebook() *models.DeviceFingerprint {
	device := g.generateWindowsDevice()
	// Marca como notebook internamente (não aparece no UA)
	device.DeviceModel = "notebook"
	return &device
}

// GenerateWindowsDesktop gera fingerprint Windows Desktop
func (g *DynamicFingerprintGenerator) GenerateWindowsDesktop() *models.DeviceFingerprint {
	device := g.generateWindowsDevice()
	// Marca como desktop internamente (não aparece no UA)
	device.DeviceModel = "desktop"
	return &device
}

//
// ==========================
// HELPERS
// ==========================
//

func (g *DynamicFingerprintGenerator) generateRandomIP() string {
	ranges := []string{"177", "179", "187", "189", "191", "200", "201"}
	return fmt.Sprintf("%s.%d.%d.%d",
		ranges[rand.Intn(len(ranges))],
		rand.Intn(256),
		rand.Intn(256),
		rand.Intn(256),
	)
}
