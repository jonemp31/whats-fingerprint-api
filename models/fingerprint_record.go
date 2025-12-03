package models

import "time"

// FingerprintRecord representa um registro de fingerprint no banco SQLite
type FingerprintRecord struct {
	ID                  int64     `json:"id"`
	DeviceID            string    `json:"device_id"`
	UserAgent           string    `json:"user_agent"`
	Platform            string    `json:"platform"` // android, ios, windows
	DeviceModel         string    `json:"device_model"`
	DeviceManufacturer  string    `json:"device_manufacturer"`
	OSVersion           string    `json:"os_version"`
	BrowserVersion      string    `json:"browser_version"`
	DeviceType          string    `json:"device_type"` // notebook, desktop (apenas para Windows)
	CreatedAt           time.Time `json:"created_at"`
	LastUsed            time.Time `json:"last_used"`
	UsageCount          int       `json:"usage_count"`
}

// PoolStats representa estatísticas do pool de fingerprints
type PoolStats struct {
	Total           int                    `json:"total"`
	ByPlatform      map[string]int         `json:"by_platform"`
	ByManufacturer  map[string]int         `json:"by_manufacturer"`
	ByDeviceType    map[string]int         `json:"by_device_type"` // notebook vs desktop
	OldestRecord    *time.Time             `json:"oldest_record,omitempty"`
	NewestRecord    *time.Time             `json:"newest_record,omitempty"`
	AvailableSlots  int                    `json:"available_slots"` // 10000 - total
	NeverUsed       int                    `json:"never_used"`
	ReusableAfter   int                    `json:"reusable_after_90_days"`
}
