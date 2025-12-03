package services

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"whats-fingerprint-api/models"
)

// FingerprintPool gerencia o pool de fingerprints com cooldown e distribuição
type FingerprintPool struct {
	store     *SQLiteStore
	generator *DynamicFingerprintGenerator
}

// NewFingerprintPool cria um novo gerenciador de pool
func NewFingerprintPool(store *SQLiteStore) *FingerprintPool {
	return &FingerprintPool{
		store:     store,
		generator: NewDynamicGenerator(),
	}
}

// GetOrCreateFingerprint retorna uma fingerprint do pool ou cria nova
// Prioridade: 1) Nunca usada, 2) Cooldown expirado (90 dias), 3) Criar nova
func (p *FingerprintPool) GetOrCreateFingerprint() (*models.DeviceFingerprint, *models.FingerprintRecord, bool, error) {
	// Prioridade 1: Fingerprint nunca usada
	record, err := p.store.GetNeverUsed()
	if err != nil {
		return nil, nil, false, fmt.Errorf("erro ao buscar fingerprint não usada: %w", err)
	}

	if record != nil {
		// Atualiza uso
		if err := p.store.UpdateUsage(record.ID); err != nil {
			return nil, nil, false, err
		}

		fp := p.recordToFingerprint(record)
		log.Printf("♻️  Reusando fingerprint nunca usada: %s (%s)", record.DeviceModel, record.Platform)
		return fp, record, true, nil
	}

	// Prioridade 2: Fingerprint com cooldown expirado (90 dias)
	record, err = p.store.GetOlderThan(CooldownDays * 24 * time.Hour)
	if err != nil {
		return nil, nil, false, fmt.Errorf("erro ao buscar fingerprint antiga: %w", err)
	}

	if record != nil {
		// Atualiza uso
		if err := p.store.UpdateUsage(record.ID); err != nil {
			return nil, nil, false, err
		}

		fp := p.recordToFingerprint(record)
		log.Printf("♻️  Reusando fingerprint após cooldown: %s (%s) - última uso há %d dias",
			record.DeviceModel, record.Platform, int(time.Since(record.LastUsed).Hours()/24))
		return fp, record, true, nil
	}

	// Prioridade 3: Criar nova fingerprint (se pool < MaxPoolSize)
	count, err := p.store.Count()
	if err != nil {
		return nil, nil, false, err
	}

	if count >= MaxPoolSize {
		return nil, nil, false, fmt.Errorf("pool cheio (%d/%d) e nenhuma fingerprint disponível para reuso", count, MaxPoolSize)
	}

	// Gera nova fingerprint com distribuição automática
	fp := p.generateWithDistribution()
	record = p.fingerprintToRecord(fp)
	record.CreatedAt = time.Now()
	record.LastUsed = time.Now()
	record.UsageCount = 1

	if err := p.store.SaveFingerprint(record); err != nil {
		return nil, nil, false, fmt.Errorf("erro ao salvar nova fingerprint: %w", err)
	}

	log.Printf("✨ Nova fingerprint criada: %s (%s) - Pool: %d/%d", record.DeviceModel, record.Platform, count+1, MaxPoolSize)
	return fp, record, false, nil
}

// generateWithDistribution gera fingerprint seguindo distribuição:
// 40% Android, 10% iOS, 35% Windows Notebook, 15% Windows Desktop
func (p *FingerprintPool) generateWithDistribution() *models.DeviceFingerprint {
	r := rand.Float32()

	switch {
	case r < 0.40: // 40% Android
		return p.generator.GenerateAndroid()

	case r < 0.50: // 10% iOS (40% + 10%)
		return p.generator.GenerateIOS()

	case r < 0.85: // 35% Windows Notebook (50% + 35%)
		return p.generator.GenerateWindowsNotebook()

	default: // 15% Windows Desktop (85% + 15%)
		return p.generator.GenerateWindowsDesktop()
	}
}

// recordToFingerprint converte FingerprintRecord para DeviceFingerprint
func (p *FingerprintPool) recordToFingerprint(record *models.FingerprintRecord) *models.DeviceFingerprint {
	return &models.DeviceFingerprint{
		DeviceID:           record.DeviceID,
		Platform:           record.Platform,
		OSVersion:          record.OSVersion,
		DeviceModel:        record.DeviceModel,
		DeviceManufacturer: record.DeviceManufacturer,
		DeviceBrand:        record.DeviceManufacturer, // Mantém compatibilidade
		Browser: models.Browser{
			Name:      "Chrome", // Padrão (Android/Windows)
			Version:   record.BrowserVersion,
			UserAgent: record.UserAgent,
			Platform:  p.getPlatformString(record.Platform),
			Vendor:    "Google Inc.",
		},
		Language: models.Language{
			Languages:      []string{"pt-BR", "pt", "en-US", "en"},
			Timezone:       "America/Sao_Paulo",
			TimezoneOffset: -180,
		},
		SourceType: "pool-managed",
	}
}

// fingerprintToRecord converte DeviceFingerprint para FingerprintRecord
func (p *FingerprintPool) fingerprintToRecord(fp *models.DeviceFingerprint) *models.FingerprintRecord {
	deviceType := ""
	if fp.Platform == "windows" {
		// Detecta se é notebook ou desktop pelo DeviceModel interno
		deviceType = fp.DeviceModel // "notebook" ou "desktop"
	}

	return &models.FingerprintRecord{
		DeviceID:           fp.DeviceID,
		UserAgent:          fp.Browser.UserAgent,
		Platform:           fp.Platform,
		DeviceModel:        fp.DeviceModel,
		DeviceManufacturer: fp.DeviceManufacturer,
		OSVersion:          fp.OSVersion,
		BrowserVersion:     fp.Browser.Version,
		DeviceType:         deviceType,
	}
}

// getPlatformString retorna string da plataforma para o Browser
func (p *FingerprintPool) getPlatformString(platform string) string {
	switch platform {
	case "android":
		return "Linux armv8l"
	case "ios":
		return "iPhone"
	case "windows":
		return "Win32"
	default:
		return "Unknown"
	}
}

// GetStats retorna estatísticas do pool
func (p *FingerprintPool) GetStats() (*models.PoolStats, error) {
	return p.store.GetStats()
}

// GetRecentRecords retorna as N fingerprints mais recentes
func (p *FingerprintPool) GetRecentRecords(limit int) ([]models.FingerprintRecord, error) {
	return p.store.GetRecent(limit)
}
