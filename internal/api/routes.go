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
	matchHandler := &handlers.MatchHandler{}
	eventHandler := &handlers.MatchEventHandler{}
	lineupHandler := &handlers.LineupHandler{}
	auditHandler := &handlers.AuditHandler{}
	groupHandler := &handlers.GroupHandler{}
	fieldHandler := &handlers.FieldHandler{}
	settingHandler := &handlers.SettingHandler{}

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Public Routes
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	// Public Tournament Routes
	e.GET("/tournaments", tournamentHandler.GetAll)
	e.GET("/tournaments/:id", tournamentHandler.GetByID)
	e.GET("/tournaments/:id/standings", matchHandler.GetStandings)
	e.GET("/tournaments/:id/player-stats", matchHandler.GetPlayerStats)
	e.GET("/tournaments/:id/groups", groupHandler.List)

	// Public Match Routes
	e.GET("/matches/:id", matchHandler.GetByID)

	// Public Team/Player Routes
	e.GET("/teams/:id/players", teamHandler.GetPlayers)

	// Public Field Routes
	e.GET("/fields", fieldHandler.GetAll)

	// Settings Group
	settingsGroup := e.Group("/settings")
	settingsGroup.GET("/app", settingHandler.GetAppConfig)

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
	managerOnly.POST("/matches/:id/teams/:team_id/lineup", lineupHandler.SetPosition)

	// Admin/Staff Routes
	adminStaff := protected.Group("")
	adminStaff.Use(middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff))
	adminStaff.POST("/tournaments", tournamentHandler.Create)
	adminStaff.PUT("/tournaments/:id", tournamentHandler.Update)
	adminStaff.PUT("/payments/:id/status", paymentHandler.UpdateStatus)
	adminStaff.GET("/teams/monitoring", teamHandler.GetMonitoring)
	adminStaff.POST("/matches", matchHandler.Create)
	adminStaff.PATCH("/matches/:id", matchHandler.Update)
	adminStaff.POST("/matches/:id/events", eventHandler.Create)
	adminStaff.POST("/tournaments/:id/generate-fixtures", matchHandler.GenerateFixtures)
	adminStaff.POST("/tournaments/:id/generate-knockout", matchHandler.GenerateKnockout)
	adminStaff.POST("/tournaments/:id/groups", groupHandler.Create)
	adminStaff.POST("/fields", fieldHandler.Create)

	// Admin Only Routes
	adminOnly := protected.Group("")
	adminOnly.Use(middleware.RoleMiddleware(models.RoleAdmin))
	adminOnly.DELETE("/tournaments/:id", tournamentHandler.Delete)
	adminOnly.GET("/audit-logs", auditHandler.GetAll)
	adminOnly.GET("/settings", settingHandler.GetAll)
	adminOnly.GET("/settings/:key", settingHandler.GetByKey)
	adminOnly.POST("/settings", settingHandler.Upsert)
}
