package main

import (
	"log"

	"github.com/baldomerocho/copafutbol/internal/api"
	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// @title Copafutbol API
// @version 1.0
// @description API for managing football tournaments.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8022
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer <token>" to authenticate.

func main() {
	// Initialize config
	config.LoadConfig()

	// Initialize database
	db.InitDB()
	db.Seed()

	// Initialize Notifications
	notifications.Init()

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Register routes
	api.RegisterRoutes(e)

	// Start server
	port := config.AppConfig.Port
	log.Printf("Server starting on port %s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
