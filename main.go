package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"whats-fingerprint-api/handlers"
	"whats-fingerprint-api/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Inicializa SQLite
	sqliteStore, err := services.InitSQLite()
	if err != nil {
		log.Fatalf("❌ Erro ao inicializar SQLite: %v", err)
	}
	defer sqliteStore.Close()

	// Inicializa FingerprintPool
	fingerprintPool := services.NewFingerprintPool(sqliteStore)

	// Goroutine de limpeza automática (180 dias, roda diariamente às 3h)
	go func() {
		// Espera 1 hora após startup para primeira limpeza
		time.Sleep(1 * time.Hour)

		// Primeira limpeza
		cleanupFingerprints(sqliteStore)

		// Depois executa diariamente
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			cleanupFingerprints(sqliteStore)
		}
	}()

	// Cria instância do Echo
	e := echo.New()

	// Middlewares
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Remove banner
	e.HideBanner = true

	// Handler (agora recebe o pool)
	fingerprintHandler := handlers.NewFingerprintHandler()
	fingerprintHandler.SetPool(fingerprintPool) // Passa pool para handler

	// Serve static files (dashboard)
	e.Static("/", "static")

	// Rotas
	e.GET("/health", fingerprintHandler.HealthCheck)

	api := e.Group("/api/v1")
	{
		fingerprint := api.Group("/fingerprint")
		{
			fingerprint.GET("/random", fingerprintHandler.GetRandomFingerprint)
			fingerprint.GET("/generate", fingerprintHandler.GenerateFingerprint)
			fingerprint.GET("/realistic", fingerprintHandler.GetRealisticFingerprint)
			fingerprint.GET("/auto", fingerprintHandler.GetAutoFingerprint)      // Pool gerenciado
			fingerprint.GET("/recent", fingerprintHandler.GetRecentFingerprints) // NOVO - Dashboard
			fingerprint.GET("/stats", fingerprintHandler.GetPoolStats)
			fingerprint.GET("/pool/stats", fingerprintHandler.GetPoolStatsDetailed)
			fingerprint.POST("/validate", fingerprintHandler.ValidateFingerprint)
		}
	} // Porta
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Inicia servidor
	fmt.Printf("🚀 Whats Fingerprint API running on port %s\n", port)
	fmt.Println("📌 Endpoints:")
	fmt.Println("   GET  /                      (Dashboard)")
	fmt.Println("   GET  /health")
	fmt.Println("   GET  /api/v1/fingerprint/random?platform=android|ios|windows")
	fmt.Println("   GET  /api/v1/fingerprint/generate?platform=android|ios|windows")
	fmt.Println("   GET  /api/v1/fingerprint/realistic?platform=android|ios|windows")
	fmt.Println("   GET  /api/v1/fingerprint/auto  (Pool com distribuição 40/10/35/15)")
	fmt.Println("   GET  /api/v1/fingerprint/recent?limit=10  (Dashboard)")
	fmt.Println("   GET  /api/v1/fingerprint/stats")
	fmt.Println("   GET  /api/v1/fingerprint/pool/stats  (Estatísticas do pool)")
	fmt.Println("   POST /api/v1/fingerprint/validate")

	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}

// cleanupFingerprints executa limpeza automática de fingerprints antigas
func cleanupFingerprints(store *services.SQLiteStore) {
	log.Println("🧹 Iniciando limpeza automática de fingerprints...")

	deleted, err := store.CleanupOld()
	if err != nil {
		log.Printf("❌ Erro na limpeza: %v", err)
		return
	}

	if deleted > 0 {
		log.Printf("✅ Limpeza concluída: %d fingerprints removidas", deleted)
	}
}
