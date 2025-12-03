package handlers

import (
	"net/http"

	"whats-fingerprint-api/models"
	"whats-fingerprint-api/services"

	"github.com/labstack/echo/v4"
)

type FingerprintHandler struct {
	generator        *services.Generator
	dynamicGenerator *services.DynamicFingerprintGenerator
	pool             *services.FingerprintPool
}

// NewFingerprintHandler cria uma nova instância do handler
func NewFingerprintHandler() *FingerprintHandler {
	return &FingerprintHandler{
		generator:        services.NewGenerator(),
		dynamicGenerator: services.NewDynamicGenerator(),
		pool:             nil, // Será setado pelo main.go
	}
}

// SetPool configura o pool de fingerprints
func (h *FingerprintHandler) SetPool(pool *services.FingerprintPool) {
	h.pool = pool
}

// GetRandomFingerprint retorna uma fingerprint aleatória gerada dinamicamente
// GET /api/v1/fingerprint/random?platform=android
func (h *FingerprintHandler) GetRandomFingerprint(c echo.Context) error {
	platform := c.QueryParam("platform")
	if platform == "" {
		platform = "android"
	}

	// Usa gerador dinâmico - gera em tempo real
	fingerprint := h.dynamicGenerator.GenerateRandomFingerprint(platform)

	return c.JSON(http.StatusOK, models.FingerprintResponse{
		Success:     true,
		Fingerprint: &fingerprint,
		Message:     "Fingerprint generated successfully",
	})
}

// GenerateFingerprint gera uma fingerprint customizada
// GET /api/v1/fingerprint/generate?platform=android
func (h *FingerprintHandler) GenerateFingerprint(c echo.Context) error {
	platform := c.QueryParam("platform")
	if platform == "" {
		platform = "android"
	}

	fingerprint, err := h.generator.GenerateFingerprint(platform)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.FingerprintResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, models.FingerprintResponse{
		Success:     true,
		Fingerprint: fingerprint,
		Message:     "Fingerprint generated successfully",
	})
}

// GetRealisticFingerprint retorna uma fingerprint altamente realista
// GET /api/v1/fingerprint/realistic?platform=android
func (h *FingerprintHandler) GetRealisticFingerprint(c echo.Context) error {
	platform := c.QueryParam("platform")
	if platform == "" {
		platform = "android"
	}

	fingerprint, err := h.generator.GetRealisticFingerprint(platform)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.FingerprintResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, models.FingerprintResponse{
		Success:     true,
		Fingerprint: fingerprint,
		Message:     "Realistic fingerprint retrieved successfully",
	})
}

// GetPoolStats retorna estatísticas do pool
// GET /api/v1/fingerprint/stats
func (h *FingerprintHandler) GetPoolStats(c echo.Context) error {
	// Compatibilidade com pool antigo (se existir)
	if h.pool == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"stats": map[string]interface{}{
				"total":   0,
				"message": "Pool not initialized - using legacy mode",
			},
		})
	}

	stats, err := h.pool.GetStats()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"stats":   stats,
		"message": "Pool statistics retrieved successfully",
	})
}

// ValidateFingerprint valida uma fingerprint enviada
// POST /api/v1/fingerprint/validate
func (h *FingerprintHandler) ValidateFingerprint(c echo.Context) error {
	var fingerprint models.DeviceFingerprint
	if err := c.Bind(&fingerprint); err != nil {
		return c.JSON(http.StatusBadRequest, models.FingerprintResponse{
			Success: false,
			Error:   "Invalid fingerprint format",
		})
	}

	if err := h.generator.ValidateFingerprint(&fingerprint); err != nil {
		return c.JSON(http.StatusBadRequest, models.FingerprintResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, models.FingerprintResponse{
		Success: true,
		Message: "Fingerprint is valid",
	})
}

// HealthCheck retorna o status da API
// GET /health
func (h *FingerprintHandler) HealthCheck(c echo.Context) error {
	healthData := map[string]interface{}{
		"status":  "healthy",
		"service": "whats-fingerprint-api",
		"version": "2.0.0 - Pool Managed",
	}

	// Se pool estiver configurado, adiciona stats
	if h.pool != nil {
		stats, err := h.pool.GetStats()
		if err == nil {
			healthData["pool"] = map[string]interface{}{
				"total":              stats.Total,
				"available_slots":    stats.AvailableSlots,
				"by_platform":        stats.ByPlatform,
				"by_device_type":     stats.ByDeviceType,
				"never_used":         stats.NeverUsed,
				"reusable_after_90d": stats.ReusableAfter,
			}
		}
	}

	return c.JSON(http.StatusOK, healthData)
}

// GetAutoFingerprint retorna fingerprint do pool com distribuição automática
// GET /api/v1/fingerprint/auto
func (h *FingerprintHandler) GetAutoFingerprint(c echo.Context) error {
	if h.pool == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "Pool not initialized",
		})
	}

	fingerprint, record, reused, err := h.pool.GetOrCreateFingerprint()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success":     true,
		"fingerprint": fingerprint,
		"pool_info": map[string]interface{}{
			"record_id":   record.ID,
			"reused":      reused,
			"usage_count": record.UsageCount,
			"created_at":  record.CreatedAt,
			"last_used":   record.LastUsed,
		},
		"message": "Fingerprint retrieved from managed pool",
	})
}

// GetPoolStatsDetailed retorna estatísticas detalhadas do pool
// GET /api/v1/fingerprint/pool/stats
func (h *FingerprintHandler) GetPoolStatsDetailed(c echo.Context) error {
	if h.pool == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "Pool not initialized",
		})
	}

	stats, err := h.pool.GetStats()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"stats":   stats,
		"config": map[string]interface{}{
			"max_pool_size": services.MaxPoolSize,
			"cooldown_days": services.CooldownDays,
			"cleanup_days":  services.CleanupDays,
		},
		"distribution": map[string]string{
			"android":          "40%",
			"ios":              "10%",
			"windows_notebook": "35%",
			"windows_desktop":  "15%",
		},
		"message": "Detailed pool statistics retrieved successfully",
	})
}

// GetRecentFingerprints retorna as N fingerprints mais recentes do pool
// GET /api/v1/fingerprint/recent?limit=10
func (h *FingerprintHandler) GetRecentFingerprints(c echo.Context) error {
	if h.pool == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"error":   "Pool not initialized",
		})
	}

	// Parse limit parameter (default: 10, max: 100)
	limit := 10
	if limitParam := c.QueryParam("limit"); limitParam != "" {
		var parsedLimit int
		if err := echo.QueryParamsBinder(c).Int("limit", &parsedLimit).BindError(); err == nil {
			limit = parsedLimit
			if limit > 100 {
				limit = 100
			} else if limit < 1 {
				limit = 10
			}
		}
	}

	// Get recent records from database via pool's GetStats method
	records, err := h.pool.GetRecentRecords(limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success":      true,
		"fingerprints": records,
		"count":        len(records),
		"message":      "Recent fingerprints retrieved successfully",
	})
}
