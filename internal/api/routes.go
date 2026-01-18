package api

import (
	_ "github.com/baldomerocho/copafutbol/docs"
	"github.com/baldomerocho/copafutbol/internal/api/handlers"
	"github.com/baldomerocho/copafutbol/internal/middleware"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func RegisterRoutes(e *echo.Echo) {
	authHandler := &handlers.AuthHandler{}
	tournamentHandler := &handlers.TournamentHandler{}

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Public Routes
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	api := e.Group("/api")

	// Public Tournament Routes
	api.GET("/tournaments", tournamentHandler.GetAll)
	api.GET("/tournaments/:id", tournamentHandler.GetByID)

	// Protected Routes
	protected := api.Group("")
	protected.Use(middleware.JWTMiddleware)

	// Admin/Staff Routes
	adminStaff := protected.Group("")
	adminStaff.Use(middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff))
	adminStaff.POST("/tournaments", tournamentHandler.Create)
	adminStaff.PUT("/tournaments/:id", tournamentHandler.Update)

	// Admin Only Routes
	adminOnly := protected.Group("")
	adminOnly.Use(middleware.RoleMiddleware(models.RoleAdmin))
	adminOnly.DELETE("/tournaments/:id", tournamentHandler.Delete)
}
