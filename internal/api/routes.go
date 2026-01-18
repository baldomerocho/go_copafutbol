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
	teamHandler := &handlers.TeamHandler{}
	paymentHandler := &handlers.PaymentHandler{}

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Public Routes
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	// Public Tournament Routes
	e.GET("/tournaments", tournamentHandler.GetAll)
	e.GET("/tournaments/:id", tournamentHandler.GetByID)

	// Public Team/Player Routes
	e.GET("/teams/:id/players", teamHandler.GetPlayers)

	// Protected Routes (All authenticated users)
	protected := e.Group("")
	protected.Use(middleware.JWTMiddleware)

	// Manager Routes
	managerOnly := protected.Group("")
	managerOnly.Use(middleware.RoleMiddleware(models.RoleManager, models.RoleStaff, models.RoleAdmin))
	managerOnly.POST("/teams", teamHandler.Create)
	managerOnly.POST("/teams/:id/enroll", teamHandler.Enroll)
	managerOnly.POST("/teams/:id/players", teamHandler.AddPlayer)
	managerOnly.POST("/payments", paymentHandler.Create)
	managerOnly.GET("/payments", paymentHandler.GetAll)

	// Admin/Staff Routes
	adminStaff := protected.Group("")
	adminStaff.Use(middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff))
	adminStaff.POST("/tournaments", tournamentHandler.Create)
	adminStaff.PUT("/tournaments/:id", tournamentHandler.Update)
	adminStaff.PUT("/payments/:id/status", paymentHandler.UpdateStatus)
	adminStaff.GET("/teams/monitoring", teamHandler.GetMonitoring)

	// Admin Only Routes
	adminOnly := protected.Group("")
	adminOnly.Use(middleware.RoleMiddleware(models.RoleAdmin))
	adminOnly.DELETE("/tournaments/:id", tournamentHandler.Delete)
}
