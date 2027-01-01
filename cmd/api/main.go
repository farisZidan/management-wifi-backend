package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/ORG/management-wifi-backend/internal/modules/customer"
	"github.com/ORG/management-wifi-backend/internal/platform/eventbus"
)

func main() {
	_ = godotenv.Load() // baca file .env jika ada (development)

	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		slog.Error("gagal konek database", "err", err)
		os.Exit(1)
	}
	bus := eventbus.New()

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	api := r.Group("/api/v1")

	// Daftarkan modul di sini: 1 baris per modul.
	customer.New(db, bus).RegisterRoutes(api)
	// billing.New(db, bus).RegisterRoutes(api)     // Orang 2
	// workorder.New(db, bus).RegisterRoutes(api)   // Orang 1
	// supervision.New(db, bus, ...).RegisterRoutes(api) // Orang 3

	addr := ":" + getenv("APP_PORT", "8080")
	slog.Info("API berjalan", "addr", addr)
	if err := r.Run(addr); err != nil {
		slog.Error("server berhenti", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
