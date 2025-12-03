package services

import (
	"fmt"
	"math/rand"
	"strings"
)

// MAC Address OUI (Organizationally Unique Identifier) por fabricante
var manufacturerMACs = map[string][]string{
	"Samsung": {
		"D0-2D-BE", "E8-50-8B", "34-AA-8B", "78-1F-DB",
		"5C-3C-27", "00-15-B9", "00-1C-43", "7C-61-66",
		"B4-B6-76", "C0-BD-D1", "DC-71-44", "E4-92-FB",
	},
	"Motorola": {
		"64-BC-0C", "F8-E9-03", "00-26-BA", "00-1A-1B",
		"CC-C3-EA", "F0-D7-AA", "28-ED-6A", "A4-ED-4E",
	},
	"Xiaomi": {
		"3C-18-A0", "50-8F-4C", "78-11-DC", "34-CE-00",
		"64-09-80", "74-51-BA", "F8-84-F2", "28-6C-07",
		"2C-AB-EB", "50-64-2B", "68-DF-DD", "B0-E2-35",
	},
	"Apple": {
		"F0-18-98", "8C-85-90", "A4-D1-8C", "BC-92-6B",
		"D0-03-4B", "E0-AC-CB", "F4-F1-5A", "AC-BC-32",
		"10-41-7F", "38-0F-4A", "5C-95-AE", "78-7E-61",
	},
	"LG": {
		"10-68-3F", "54-33-CB", "68-EB-AE", "B0-E1-7E",
		"E8-5B-5B", "18-68-CB", "44-A7-CF", "64-BC-58",
	},
	"Huawei": {
		"00-E0-FC", "AC-85-3D", "C8-14-79", "E0-19-1D",
		"54-25-EA", "78-D7-52", "9C-28-EF", "B4-30-52",
	},
	"Oppo": {
		"28-5F-DB", "4C-79-BA", "68-3E-02", "84-FD-D1",
		"A4-50-46", "C8-09-A8", "E4-70-B8", "F0-79-59",
	},
	"Realme": {
		"10-2A-B3", "5C-86-C0", "A0-93-51", "C4-71-54",
	},
	"Asus": {
		"00-1F-C6", "08-60-6E", "2C-56-DC", "38-D5-47",
		"50-46-5D", "60-45-CB", "74-D0-2B", "AC-22-0B",
	},
	"Microsoft": {
		"00-50-F2", "28-18-78", "50-1A-C5", "7C-ED-8D",
		"8C-8A-6E", "90-78-41", "A4-C3-61", "D0-57-7B",
	},
	"Generic": {
		"00-50-56", "00-0C-29", "08-00-27", "52-54-00",
		"00-15-5D", "00-1C-42", "00-21-5D", "00-25-AE",
	},
}

// GenerateManufacturerMAC gera MAC Address compatível com o fabricante
func GenerateManufacturerMAC(manufacturer string) string {
	// Normaliza o nome do fabricante
	mfg := manufacturer
	if strings.Contains(strings.ToLower(manufacturer), "samsung") {
		mfg = "Samsung"
	} else if strings.Contains(strings.ToLower(manufacturer), "motorola") {
		mfg = "Motorola"
	} else if strings.Contains(strings.ToLower(manufacturer), "xiaomi") {
		mfg = "Xiaomi"
	} else if strings.Contains(strings.ToLower(manufacturer), "apple") {
		mfg = "Apple"
	} else if strings.Contains(strings.ToLower(manufacturer), "lg") {
		mfg = "LG"
	} else if strings.Contains(strings.ToLower(manufacturer), "huawei") {
		mfg = "Huawei"
	} else if strings.Contains(strings.ToLower(manufacturer), "oppo") {
		mfg = "Oppo"
	} else if strings.Contains(strings.ToLower(manufacturer), "realme") {
		mfg = "Realme"
	} else if strings.Contains(strings.ToLower(manufacturer), "asus") {
		mfg = "Asus"
	} else if strings.Contains(strings.ToLower(manufacturer), "microsoft") || 
	          strings.Contains(strings.ToLower(manufacturer), "windows") {
		mfg = "Microsoft"
	} else {
		mfg = "Generic"
	}

	// Pega lista de OUIs para o fabricante
	ouis, exists := manufacturerMACs[mfg]
	if !exists || len(ouis) == 0 {
		ouis = manufacturerMACs["Generic"]
	}

	// Seleciona OUI aleatório
	oui := ouis[rand.Intn(len(ouis))]

	// Gera os 3 últimos octetos aleatórios
	return fmt.Sprintf("%s-%02X-%02X-%02X",
		oui,
		rand.Intn(256),
		rand.Intn(256),
		rand.Intn(256),
	)
}

// ParseBrowserFromUA extrai informações reais do browser a partir do User-Agent
func ParseBrowserFromUA(userAgent string) (name, version, vendor, platform string) {
	ua := strings.ToLower(userAgent)

	// Detecta Silk (Amazon)
	if strings.Contains(ua, "silk/") {
		name = "Silk"
		vendor = "Amazon"
		if idx := strings.Index(ua, "silk/"); idx != -1 {
			versionStr := ua[idx+5:]
			if spaceIdx := strings.Index(versionStr, " "); spaceIdx != -1 {
				version = versionStr[:spaceIdx]
			}
		}
	} else if strings.Contains(ua, "safari/") && strings.Contains(ua, "version/") && 
	          (strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad")) {
		// Safari iOS
		name = "Safari"
		vendor = "Apple"
		if idx := strings.Index(ua, "version/"); idx != -1 {
			versionStr := ua[idx+8:]
			if spaceIdx := strings.Index(versionStr, " "); spaceIdx != -1 {
				version = versionStr[:spaceIdx]
			}
		}
	} else if strings.Contains(ua, "chrome/") && !strings.Contains(ua, "edg/") {
		// Chrome
		name = "Chrome"
		vendor = "Google Inc."
		if idx := strings.Index(ua, "chrome/"); idx != -1 {
			versionStr := ua[idx+7:]
			if spaceIdx := strings.Index(versionStr, " "); spaceIdx != -1 {
				version = versionStr[:spaceIdx]
			}
		}
	} else if strings.Contains(ua, "edg/") {
		// Edge
		name = "Edge"
		vendor = "Microsoft Corporation"
		if idx := strings.Index(ua, "edg/"); idx != -1 {
			versionStr := ua[idx+4:]
			if spaceIdx := strings.Index(versionStr, " "); spaceIdx != -1 {
				version = versionStr[:spaceIdx]
			}
		}
	} else if strings.Contains(ua, "firefox/") {
		// Firefox
		name = "Firefox"
		vendor = "Mozilla Foundation"
		if idx := strings.Index(ua, "firefox/"); idx != -1 {
			versionStr := ua[idx+8:]
			if spaceIdx := strings.Index(versionStr, " "); spaceIdx != -1 {
				version = versionStr[:spaceIdx]
			} else {
				version = versionStr
			}
		}
	}

	// Detecta plataforma
	if strings.Contains(ua, "android") {
		platform = "Linux armv8l"
	} else if strings.Contains(ua, "iphone") {
		platform = "iPhone"
	} else if strings.Contains(ua, "ipad") {
		platform = "iPad"
	} else if strings.Contains(ua, "windows") {
		platform = "Win32"
	} else if strings.Contains(ua, "macintosh") {
		platform = "MacIntel"
	} else if strings.Contains(ua, "linux") {
		platform = "Linux x86_64"
	}

	return
}

// ValidateDeviceManufacturer valida consistência entre modelo e fabricante
func ValidateDeviceManufacturer(model, manufacturer string) (validModel, validManufacturer, validBrand string) {
	modelUpper := strings.ToUpper(model)
	
	// Samsung
	if strings.HasPrefix(modelUpper, "SM-") || strings.HasPrefix(modelUpper, "GT-") {
		return model, "Samsung", "Samsung"
	}
	
	// Motorola
	if strings.Contains(strings.ToLower(model), "moto ") || 
	   strings.Contains(strings.ToLower(model), "motorola") {
		mfg := "Motorola"
		brand := "motorola"
		return model, mfg, brand
	}
	
	// Xiaomi/Redmi/POCO
	if strings.Contains(strings.ToLower(model), "redmi") || 
	   strings.Contains(strings.ToLower(model), "poco") ||
	   strings.Contains(strings.ToLower(model), "mi ") {
		return model, "Xiaomi", "Xiaomi"
	}
	
	// Apple
	if strings.HasPrefix(modelUpper, "IPHONE") || 
	   strings.HasPrefix(modelUpper, "IPAD") ||
	   strings.Contains(strings.ToLower(model), "iphone") {
		return model, "Apple", "Apple"
	}
	
	// Amazon Kindle
	if strings.HasPrefix(modelUpper, "KF") {
		return model, "Amazon", "Amazon"
	}
	
	// LG
	if strings.HasPrefix(modelUpper, "LG-") || 
	   strings.HasPrefix(modelUpper, "LM-") {
		return model, "LG", "LG"
	}
	
	// Huawei
	if strings.Contains(strings.ToLower(model), "huawei") ||
	   strings.HasPrefix(modelUpper, "HW-") ||
	   strings.Contains(strings.ToLower(model), "honor") {
		return model, "Huawei", "Huawei"
	}
	
	// Oppo
	if strings.Contains(strings.ToLower(model), "oppo") ||
	   strings.HasPrefix(modelUpper, "CPH") {
		return model, "Oppo", "Oppo"
	}
	
	// Realme
	if strings.Contains(strings.ToLower(model), "realme") ||
	   strings.HasPrefix(modelUpper, "RMX") {
		return model, "Realme", "Realme"
	}
	
	// Windows
	if strings.Contains(strings.ToLower(model), "windows") ||
	   strings.Contains(strings.ToLower(model), "pc") {
		return "Windows PC", "Generic", "Microsoft"
	}
	
	// Se chegou aqui, usa o que foi passado
	return model, manufacturer, manufacturer
}
