package services

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"whats-fingerprint-api/models"

	_ "github.com/mattn/go-sqlite3"
)

const (
	MaxPoolSize  = 10000 // Limite máximo de fingerprints no pool
	CooldownDays = 90    // Dias antes de poder reusar uma fingerprint
	CleanupDays  = 180   // Apaga fingerprints não usadas há 180 dias (se pool > MaxPoolSize)
)

// SQLiteStore gerencia o banco de dados SQLite
type SQLiteStore struct {
	db *sql.DB
}

// InitSQLite inicializa a conexão com SQLite e cria as tabelas
func InitSQLite() (*SQLiteStore, error) {
	// Cria pasta data/ se não existir (Docker-ready: será um volume)
	if err := os.MkdirAll("./data", 0755); err != nil {
		return nil, fmt.Errorf("erro ao criar pasta data: %w", err)
	}

	// Conecta ao SQLite (cria arquivo se não existir)
	dbPath := "./data/fingerprints.db"
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco: %w", err)
	}

	// Testa conexão
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao conectar no banco: %w", err)
	}

	store := &SQLiteStore{db: db}

	// Cria tabelas se não existirem
	if err := store.createTables(); err != nil {
		return nil, err
	}

	log.Printf("✅ SQLite conectado: %s", dbPath)
	return store, nil
}

// createTables cria as tabelas necessárias
func (s *SQLiteStore) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS fingerprints (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		device_id TEXT UNIQUE NOT NULL,
		user_agent TEXT NOT NULL,
		platform TEXT NOT NULL,
		device_model TEXT,
		device_manufacturer TEXT,
		os_version TEXT,
		browser_version TEXT,
		device_type TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		last_used TIMESTAMP,
		usage_count INTEGER DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_created_at ON fingerprints(created_at);
	CREATE INDEX IF NOT EXISTS idx_last_used ON fingerprints(last_used);
	CREATE INDEX IF NOT EXISTS idx_user_agent ON fingerprints(user_agent);
	CREATE INDEX IF NOT EXISTS idx_platform ON fingerprints(platform);
	CREATE INDEX IF NOT EXISTS idx_device_type ON fingerprints(device_type);
	`

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("erro ao criar tabelas: %w", err)
	}

	return nil
}

// SaveFingerprint salva uma nova fingerprint no banco
func (s *SQLiteStore) SaveFingerprint(record *models.FingerprintRecord) error {
	query := `
		INSERT INTO fingerprints (
			device_id, user_agent, platform, device_model, 
			device_manufacturer, os_version, browser_version, device_type,
			created_at, last_used, usage_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(
		query,
		record.DeviceID,
		record.UserAgent,
		record.Platform,
		record.DeviceModel,
		record.DeviceManufacturer,
		record.OSVersion,
		record.BrowserVersion,
		record.DeviceType,
		record.CreatedAt,
		record.LastUsed,
		record.UsageCount,
	)

	if err != nil {
		return fmt.Errorf("erro ao salvar fingerprint: %w", err)
	}

	id, _ := result.LastInsertId()
	record.ID = id

	return nil
}

// GetNeverUsed retorna uma fingerprint que nunca foi usada
func (s *SQLiteStore) GetNeverUsed() (*models.FingerprintRecord, error) {
	query := `
		SELECT id, device_id, user_agent, platform, device_model, 
		       device_manufacturer, os_version, browser_version, device_type,
		       created_at, last_used, usage_count
		FROM fingerprints
		WHERE usage_count = 0
		ORDER BY RANDOM()
		LIMIT 1
	`

	record := &models.FingerprintRecord{}
	err := s.db.QueryRow(query).Scan(
		&record.ID,
		&record.DeviceID,
		&record.UserAgent,
		&record.Platform,
		&record.DeviceModel,
		&record.DeviceManufacturer,
		&record.OSVersion,
		&record.BrowserVersion,
		&record.DeviceType,
		&record.CreatedAt,
		&record.LastUsed,
		&record.UsageCount,
	)

	if err == sql.ErrNoRows {
		return nil, nil // Nenhuma encontrada
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar fingerprint não usada: %w", err)
	}

	return record, nil
}

// GetOlderThan retorna uma fingerprint não usada há X tempo
func (s *SQLiteStore) GetOlderThan(duration time.Duration) (*models.FingerprintRecord, error) {
	cutoff := time.Now().Add(-duration)

	query := `
		SELECT id, device_id, user_agent, platform, device_model, 
		       device_manufacturer, os_version, browser_version, device_type,
		       created_at, last_used, usage_count
		FROM fingerprints
		WHERE last_used < ?
		ORDER BY last_used ASC
		LIMIT 1
	`

	record := &models.FingerprintRecord{}
	err := s.db.QueryRow(query, cutoff).Scan(
		&record.ID,
		&record.DeviceID,
		&record.UserAgent,
		&record.Platform,
		&record.DeviceModel,
		&record.DeviceManufacturer,
		&record.OSVersion,
		&record.BrowserVersion,
		&record.DeviceType,
		&record.CreatedAt,
		&record.LastUsed,
		&record.UsageCount,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar fingerprint antiga: %w", err)
	}

	return record, nil
}

// GetRecent retorna as N fingerprints mais recentes
func (s *SQLiteStore) GetRecent(limit int) ([]models.FingerprintRecord, error) {
	query := `
		SELECT id, device_id, user_agent, platform, device_model, 
		       device_manufacturer, os_version, browser_version, device_type,
		       created_at, last_used, usage_count
		FROM fingerprints
		ORDER BY created_at DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar fingerprints recentes: %w", err)
	}
	defer rows.Close()

	records := []models.FingerprintRecord{}
	for rows.Next() {
		record := models.FingerprintRecord{}
		err := rows.Scan(
			&record.ID,
			&record.DeviceID,
			&record.UserAgent,
			&record.Platform,
			&record.DeviceModel,
			&record.DeviceManufacturer,
			&record.OSVersion,
			&record.BrowserVersion,
			&record.DeviceType,
			&record.CreatedAt,
			&record.LastUsed,
			&record.UsageCount,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler fingerprint: %w", err)
		}
		records = append(records, record)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar fingerprints: %w", err)
	}

	return records, nil
}

// UpdateUsage atualiza last_used e usage_count
func (s *SQLiteStore) UpdateUsage(id int64) error {
	query := `
		UPDATE fingerprints 
		SET last_used = ?, usage_count = usage_count + 1
		WHERE id = ?
	`

	_, err := s.db.Exec(query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("erro ao atualizar usage: %w", err)
	}

	return nil
}

// Count retorna o total de fingerprints no pool
func (s *SQLiteStore) Count() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM fingerprints").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("erro ao contar fingerprints: %w", err)
	}
	return count, nil
}

// GetStats retorna estatísticas do pool
func (s *SQLiteStore) GetStats() (*models.PoolStats, error) {
	stats := &models.PoolStats{
		ByPlatform:     make(map[string]int),
		ByManufacturer: make(map[string]int),
		ByDeviceType:   make(map[string]int),
	}

	// Total
	total, err := s.Count()
	if err != nil {
		return nil, err
	}
	stats.Total = total
	stats.AvailableSlots = MaxPoolSize - total

	// Por plataforma
	rows, err := s.db.Query(`
		SELECT platform, COUNT(*) 
		FROM fingerprints 
		GROUP BY platform
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var platform string
		var count int
		if err := rows.Scan(&platform, &count); err != nil {
			return nil, err
		}
		stats.ByPlatform[platform] = count
	}

	// Por fabricante (Android e iOS)
	rows, err = s.db.Query(`
		SELECT device_manufacturer, COUNT(*) 
		FROM fingerprints 
		WHERE device_manufacturer != ''
		GROUP BY device_manufacturer
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var manufacturer string
		var count int
		if err := rows.Scan(&manufacturer, &count); err != nil {
			return nil, err
		}
		stats.ByManufacturer[manufacturer] = count
	}

	// Por tipo de dispositivo Windows
	rows, err = s.db.Query(`
		SELECT device_type, COUNT(*) 
		FROM fingerprints 
		WHERE platform = 'windows' AND device_type != ''
		GROUP BY device_type
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var deviceType string
		var count int
		if err := rows.Scan(&deviceType, &count); err != nil {
			return nil, err
		}
		stats.ByDeviceType[deviceType] = count
	}

	// Oldest/Newest
	var oldest, newest time.Time
	err = s.db.QueryRow("SELECT MIN(created_at), MAX(created_at) FROM fingerprints").Scan(&oldest, &newest)
	if err == nil {
		stats.OldestRecord = &oldest
		stats.NewestRecord = &newest
	}

	// Nunca usadas
	var neverUsed int
	err = s.db.QueryRow("SELECT COUNT(*) FROM fingerprints WHERE usage_count = 0").Scan(&neverUsed)
	if err == nil {
		stats.NeverUsed = neverUsed
	}

	// Reusáveis após 90 dias
	cutoff := time.Now().Add(-CooldownDays * 24 * time.Hour)
	var reusable int
	err = s.db.QueryRow("SELECT COUNT(*) FROM fingerprints WHERE last_used < ?", cutoff).Scan(&reusable)
	if err == nil {
		stats.ReusableAfter = reusable
	}

	return stats, nil
}

// CleanupOld apaga fingerprints antigas (não usadas há 180+ dias)
// Só executa se o pool estiver acima do limite
func (s *SQLiteStore) CleanupOld() (int, error) {
	count, err := s.Count()
	if err != nil {
		return 0, err
	}

	// Só limpa se estiver acima do limite
	if count <= MaxPoolSize {
		log.Printf("🟢 Pool dentro do limite (%d/%d), limpeza não necessária", count, MaxPoolSize)
		return 0, nil
	}

	cutoff := time.Now().Add(-CleanupDays * 24 * time.Hour)

	result, err := s.db.Exec(`
		DELETE FROM fingerprints 
		WHERE id IN (
			SELECT id FROM fingerprints 
			WHERE last_used < ?
			ORDER BY last_used ASC
			LIMIT 1000
		)
	`, cutoff)

	if err != nil {
		return 0, fmt.Errorf("erro ao limpar fingerprints antigas: %w", err)
	}

	deleted, _ := result.RowsAffected()
	return int(deleted), nil
}

// Close fecha a conexão com o banco
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
