package main

import (
	"backend-gin/config"
	"backend-gin/router"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

// @title                       API Restoran + SmartMenu AI
// @version                     1.0
// @description                 REST API Manajemen Restoran & Rekomendasi Menu AI dengan Gin, GORM, dan Gemini
// @host                        localhost:8080
// @BasePath                    /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env lokal tidak ditemukan, membaca dari environment system")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("FATAL: JWT_SECRET belum diatur di environment")
	}

	db := config.ConnectDB()

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("FATAL: gagal mendapatkan instance sql.DB: %v", err)
	}
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	r := router.SetupRouter(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Server berjalan di http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("FATAL: server berhenti dengan error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Mematikan server dengan aman...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Peringatan saat shutdown HTTP server: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		log.Printf("Peringatan saat menutup koneksi database: %v", err)
	}

	log.Println("Server berhenti dengan bersih.")
}
