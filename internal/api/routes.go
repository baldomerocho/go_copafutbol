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

	// --- Auth Routes ---
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	// --- Public Routes ---
	public := e.Group("/public")
	{
		public.GET("/tournaments", tournamentHandler.GetAll)
		public.GET("/tournaments/:id", tournamentHandler.GetByID)
		public.GET("/tournaments/:id/standings", matchHandler.GetStandings)
		public.GET("/tournaments/:id/player-stats", matchHandler.GetPlayerStats)
		public.GET("/tournaments/:id/groups", groupHandler.List)
		public.GET("/matches/:id", matchHandler.GetByID)
		public.GET("/teams/:id/players", teamHandler.GetPlayers)
		public.GET("/fields", fieldHandler.GetAll)
		public.GET("/settings/app", settingHandler.GetAppConfig)
	}

	// Protected Base Group
	protected := e.Group("")
	protected.Use(middleware.JWTMiddleware)

	// --- Manager Routes (/manager) ---
	// Roles: Manager, Staff, Admin
	manager := protected.Group("/manager")
	manager.Use(middleware.RoleMiddleware(models.RoleManager, models.RoleStaff, models.RoleAdmin))
	{
		manager.GET("/teams", teamHandler.GetAllMyTeams)
		manager.POST("/teams", teamHandler.Create)
		manager.POST("/teams/:id/enroll", teamHandler.Enroll)
		manager.POST("/teams/:id/players", teamHandler.AddPlayer)
		manager.POST("/payments", paymentHandler.Create)
		manager.GET("/payments", paymentHandler.GetAll)
		manager.POST("/matches/:id/teams/:team_id/lineup", lineupHandler.SetPosition)
	}

	// --- Staff Routes (/staff) ---
	// Roles: Staff, Admin
	staff := protected.Group("/staff")
	staff.Use(middleware.RoleMiddleware(models.RoleStaff, models.RoleAdmin))
	{
		staff.PUT("/tournaments/:id", tournamentHandler.Update)
		staff.PUT("/payments/:id/status", paymentHandler.UpdateStatus)
		staff.GET("/teams/monitoring", teamHandler.GetMonitoring)
		staff.PATCH("/matches/:id", matchHandler.Update)
		staff.POST("/matches/:id/events", eventHandler.Create)
	}

	// --- Admin Routes (/admin) ---
	// Roles: Admin
	admin := protected.Group("/admin")
	admin.Use(middleware.RoleMiddleware(models.RoleAdmin))
	{
		admin.POST("/tournaments", tournamentHandler.Create)
		admin.DELETE("/tournaments/:id", tournamentHandler.Delete)
		admin.POST("/matches", matchHandler.Create)
		admin.POST("/tournaments/:id/generate-fixtures", matchHandler.GenerateFixtures)
		admin.POST("/tournaments/:id/generate-knockout", matchHandler.GenerateKnockout)
		admin.POST("/tournaments/:id/groups", groupHandler.Create)
		admin.POST("/fields", fieldHandler.Create)
		admin.GET("/audit-logs", auditHandler.GetAll)
		admin.GET("/settings", settingHandler.GetAll)
		admin.GET("/settings/:key", settingHandler.GetByKey)
		admin.POST("/settings", settingHandler.Upsert)
	}
}
