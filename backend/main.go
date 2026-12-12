package main

import (
	"backend-gin/config"
	"backend-gin/router"
	"log"
	"os"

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
		log.Println("Peringatan: file .env tidak ditemukan, membaca dari environment system")
	}

	db := config.ConnectDB()
	r := router.SetupRouter(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("server berjalan normal di http://localhost:" + port)
	r.Run(":" + port)
}
