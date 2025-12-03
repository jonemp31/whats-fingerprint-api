package models

import "time"

// DeviceFingerprint representa uma fingerprint completa de um dispositivo
type DeviceFingerprint struct {
	DeviceID           string       `json:"deviceId"`
	Platform           string       `json:"platform"` // android, ios, windows
	OSVersion          string       `json:"osVersion"`
	DeviceModel        string       `json:"deviceModel"`
	DeviceManufacturer string       `json:"deviceManufacturer"`
	DeviceBrand        string       `json:"deviceBrand"`
	Screen             Screen       `json:"screen"`
	Hardware           Hardware     `json:"hardware"`
	Browser            Browser      `json:"browser"`
	Language           Language     `json:"language"`
	Location           Location     `json:"location"`
	Network            Network      `json:"network"`
	Features           Features     `json:"features"`
	Fingerprints       Fingerprints `json:"fingerprints"`
	Plugins            []Plugin     `json:"plugins"`
	MediaDevices       MediaDevices `json:"mediaDevices"`
	GeneratedAt        time.Time    `json:"generatedAt"`
	SourceType         string       `json:"sourceType"` // real, generated
}

type Screen struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	PixelRatio  int    `json:"pixelRatio"`
	ColorDepth  int    `json:"colorDepth"`
	Orientation string `json:"orientation"`
	AvailWidth  int    `json:"availWidth,omitempty"`
	AvailHeight int    `json:"availHeight,omitempty"`
	WindowSize  string `json:"windowSize,omitempty"`
}

type Hardware struct {
	CPUCores            int    `json:"cpuCores"`
	Memory              int    `json:"memory"` // MB
	MaxTouchPoints      int    `json:"maxTouchPoints"`
	HardwareConcurrency int    `json:"hardwareConcurrency"`
	ProductSub          string `json:"productSub"`
	Vendor              string `json:"vendor"`
	MACAddress          string `json:"macAddress,omitempty"`
	GPU                 string `json:"gpu,omitempty"`
}

type Browser struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	UserAgent   string `json:"userAgent"`
	Vendor      string `json:"vendor"`
	AppCodeName string `json:"appCodeName"`
	AppName     string `json:"appName"`
	Product     string `json:"product"`
	Platform    string `json:"platform,omitempty"`
}

type Language struct {
	Languages      []string `json:"languages"`
	Timezone       string   `json:"timezone"`
	TimezoneOffset int      `json:"timezoneOffset"`
}

type Location struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	City        string  `json:"city"`
	Region      string  `json:"region,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ISP         string  `json:"isp,omitempty"`
}

type Network struct {
	IP            string `json:"ip"`
	WebRTC        string `json:"webRTC,omitempty"`
	DNS           string `json:"dns,omitempty"`
	Proxy         bool   `json:"proxy"`
	MobileConnect bool   `json:"mobileConnect"`
}

type Features struct {
	CookiesEnabled    bool `json:"cookiesEnabled"`
	DoNotTrack        bool `json:"doNotTrack"`
	JavaEnabled       bool `json:"javaEnabled"`
	PDFViewerEnabled  bool `json:"pdfViewerEnabled"`
	Webdriver         bool `json:"webdriver"`
	JavascriptEnabled bool `json:"javascriptEnabled"`
	FlashEnabled      bool `json:"flashEnabled"`
	ActiveXEnabled    bool `json:"activeXEnabled"`
}

type Fingerprints struct {
	Canvas      string `json:"canvas"`
	WebGL       string `json:"webGL"`
	Audio       string `json:"audio"`
	Fonts       string `json:"fonts"`
	ClientRects string `json:"clientRects"`
}

type Plugin struct {
	Name        string `json:"name"`
	Filename    string `json:"filename"`
	Description string `json:"description"`
}

type MediaDevices struct {
	AudioInput  int `json:"audioInput"`
	AudioOutput int `json:"audioOutput"`
	VideoInput  int `json:"videoInput"`
}

// FingerprintRequest representa uma requisição para gerar fingerprint
type FingerprintRequest struct {
	Platform   string `json:"platform" query:"platform"`     // android, ios, windows, random
	CustomPool bool   `json:"customPool" query:"customPool"` // usar pool customizado
}

// FingerprintResponse representa a resposta da API
type FingerprintResponse struct {
	Success     bool               `json:"success"`
	Fingerprint *DeviceFingerprint `json:"fingerprint,omitempty"`
	Message     string             `json:"message,omitempty"`
	Error       string             `json:"error,omitempty"`
}
