package main

import (
	"gin-future/config"
	"gin-future/routes"

	"gin-future/middleware"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	config.ConnectDB()
	router := gin.Default()

	//cors middleware
	router.Use(middleware.CorsMiddleware())
	routes.SetupRoutes(router)

	router.Run("10.3.1.248:3000")
}
