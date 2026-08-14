package main

import (
	"log"

	"github.com/baldomerocho/copafutbol/internal/api"
	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/seeder"
	"github.com/baldomerocho/copafutbol/internal/services/cache"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// @title Copa Fútbol API
// @version 1.0
// @description API for running amateur football championships: tournaments, teams,
// @description enrollment, payments, fixtures, live match events and standings.
// @description Every competition rule — points, tiebreakers, card thresholds,
// @description scheduling cadence — is configured per tournament.

// @contact.name Copa Fútbol
// @contact.email devmarvinlopez@gmail.com

// @host app-dev-clubfutbol.server.gt
// @schemes https http
// @BasePath /

// The name here must match the @Security annotation on the handlers, otherwise the
// Swagger UI Authorize button does not attach the header.
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer <token>" to authenticate.

func main() {
	// Initialize config
	config.LoadConfig()

	// The cache is picked before anything reads through it.
	cache.Init(config.AppConfig.RedisURL)

	// Initialize database
	db.InitDB()
	db.Seed()
	seeder.RunDemo()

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
