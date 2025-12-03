package services

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"

	"whats-fingerprint-api/models"
)

// Generator gera fingerprints customizadas
type Generator struct {
	dynamicGen *DynamicFingerprintGenerator
}

// NewGenerator cria uma nova instância do gerador
func NewGenerator() *Generator {
	return &Generator{
		dynamicGen: NewDynamicGenerator(),
	}
}

// GenerateFingerprint gera uma fingerprint baseada em um template dinâmico
func (g *Generator) GenerateFingerprint(platform string) (*models.DeviceFingerprint, error) {
	// Gera fingerprint dinâmica
	baseFingerprint := g.dynamicGen.GenerateRandomFingerprint(platform)

	// Randomiza alguns valores para tornar única
	g.randomizeFingerprint(&baseFingerprint)

	return &baseFingerprint, nil
}

// randomizeFingerprint adiciona variações aleatórias à fingerprint
func (g *Generator) randomizeFingerprint(fp *models.DeviceFingerprint) {
	rand.Seed(time.Now().UnixNano())

	// Randomiza fingerprints únicos
	fp.Fingerprints.Canvas = generateRandomHash()
	fp.Fingerprints.WebGL = generateRandomHash()
	fp.Fingerprints.Audio = generateRandomHash()
	fp.Fingerprints.Fonts = generateRandomHash()
	fp.Fingerprints.ClientRects = generateRandomHash()

	// Adiciona pequenas variações na memória (±512MB)
	memVariation := rand.Intn(1024) - 512
	newMem := fp.Hardware.Memory + memVariation
	if newMem < 2048 {
		newMem = 2048
	}
	if newMem > 16384 {
		newMem = 16384
	}
	fp.Hardware.Memory = newMem

	// Varia ligeiramente as dimensões da tela (alguns pixels)
	if fp.Platform != "windows" {
		fp.Screen.Width += rand.Intn(5) - 2
		fp.Screen.Height += rand.Intn(5) - 2
	}

	// Atualiza timestamp
	fp.GeneratedAt = time.Now()
	fp.SourceType = "generated"
	fp.DeviceID = fmt.Sprintf("%s-gen-%d", fp.Platform, time.Now().UnixNano())
}

// generateRandomHash gera um hash aleatório realista
func generateRandomHash() string {
	rand.Seed(time.Now().UnixNano())

	// Gera bytes aleatórios
	randomBytes := make([]byte, 16)
	for i := range randomBytes {
		randomBytes[i] = byte(rand.Intn(256))
	}

	// Cria hash SHA256
	hash := sha256.Sum256(randomBytes)
	return fmt.Sprintf("%x", hash[:8])
}

// ValidateFingerprint valida se uma fingerprint é válida
func (g *Generator) ValidateFingerprint(fp *models.DeviceFingerprint) error {
	if fp.Platform == "" {
		return fmt.Errorf("platform is required")
	}

	if fp.Platform != "android" && fp.Platform != "ios" && fp.Platform != "windows" {
		return fmt.Errorf("invalid platform: %s", fp.Platform)
	}

	if fp.OSVersion == "" {
		return fmt.Errorf("osVersion is required")
	}

	if fp.Browser.UserAgent == "" {
		return fmt.Errorf("userAgent is required")
	}

	// Valida combinações impossíveis
	if fp.Platform == "ios" && fp.Browser.Name != "Safari" {
		return fmt.Errorf("iOS devices should use Safari")
	}

	if fp.Platform == "android" && fp.Hardware.MaxTouchPoints == 0 {
		return fmt.Errorf("Android devices should have touchscreen")
	}

	if fp.Platform == "windows" && fp.Hardware.MaxTouchPoints > 10 {
		return fmt.Errorf("Invalid maxTouchPoints for Windows")
	}

	return nil
}

// GetRealisticFingerprint retorna uma fingerprint altamente realista
// Usa dispositivos reais como base e adiciona apenas pequenas variações
func (g *Generator) GetRealisticFingerprint(platform string) (*models.DeviceFingerprint, error) {
	// Gera fingerprint dinâmica realista
	fp := g.dynamicGen.GenerateRandomFingerprint(platform)

	// Apenas muda hashes únicos e timestamp
	fp.Fingerprints.Canvas = generateRandomHash()
	fp.Fingerprints.WebGL = generateRandomHash()
	fp.Fingerprints.Audio = generateRandomHash()
	fp.GeneratedAt = time.Now()
	fp.DeviceID = fmt.Sprintf("%s-realistic-%d", platform, time.Now().UnixNano())

	return &fp, nil
}
