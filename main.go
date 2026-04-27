package main

import (
	"gin-future/config"
	"gin-future/logger"
	"gin-future/routes"
	"os"

	"gin-future/middleware"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// init logger - harus sebelum yang lain supaya log bisa dipakai di seluruh aplikasi
	logger.Init()
	defer logger.Log.Sync() // pastikan buffer log dibersihkan saat aplikasi selesai

	// ── RabbitMQ ──
	if err := logger.InitRabbitMQ(os.Getenv("RABBITMQ_URL")); err != nil {
		log.Printf("RabbitMQ not available: %v", err)
	}
	defer logger.CloseRabbitMQ() // pastikan koneksi RabbitMQ ditutup saat aplikasi berhenti

	config.ConnectDB()
	router := gin.Default()

	// middleware logger untuk mencatat semua request yang masuk
	router.Use(middleware.LoggerMiddleware())
	//cors middleware
	router.Use(middleware.CorsMiddleware())
	routes.SetupRoutes(router)

	logger.Info("server starting on " + os.Getenv("APP_IP") + ":" + os.Getenv("APP_PORT"))
	router.Run(os.Getenv("APP_IP") + ":" + os.Getenv("APP_PORT"))
}
