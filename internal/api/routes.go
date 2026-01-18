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
	userHandler := &handlers.UserHandler{}
	dashboardHandler := &handlers.DashboardHandler{}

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
		public.GET("/tournaments/:id/matches", matchHandler.GetAll)
		public.GET("/matches", matchHandler.GetAll)
		public.GET("/matches/live", matchHandler.GetLive)
		public.GET("/matches/finished", matchHandler.GetFinished)
		public.GET("/matches/upcoming", matchHandler.GetUpcoming)
		public.GET("/matches/canceled", matchHandler.GetCanceled)
		public.GET("/matches/:id", matchHandler.GetByID)
		public.GET("/teams/:id/players", teamHandler.GetPlayers)
		public.GET("/fields", fieldHandler.GetAll)
		public.GET("/settings/app", settingHandler.GetAppConfig)
		public.GET("/settings/catalogs", settingHandler.GetCatalogs)
	}

	// Protected Base Group
	protected := e.Group("")
	protected.Use(middleware.JWTMiddleware)

	protected.GET("/profile", userHandler.GetProfile)
	protected.PUT("/profile", userHandler.UpdateProfile)
	protected.PUT("/profile/password", userHandler.UpdatePassword)

	// --- Manager Routes (/manager) ---
	// Roles: Manager, Staff, Admin
	manager := protected.Group("/manager")
	manager.Use(middleware.RoleMiddleware(models.RoleManager, models.RoleStaff, models.RoleAdmin))
	{
		manager.GET("/dashboard", dashboardHandler.GetManagerStats)
		manager.GET("/teams", teamHandler.GetAll)
		manager.GET("/teams/:id", teamHandler.GetByID)
		manager.POST("/teams", teamHandler.Create)
		manager.PUT("/teams/:id", teamHandler.Update)
		manager.POST("/teams/:id/enroll", teamHandler.Enroll)
		manager.POST("/teams/:id/players", teamHandler.AddPlayer)
		manager.DELETE("/teams/:id/players/:player_id", teamHandler.RemovePlayer)
		manager.POST("/payments", paymentHandler.Create)
		manager.GET("/payments", paymentHandler.GetAll)
		manager.GET("/payments/:id", paymentHandler.GetByID)
		manager.POST("/matches/:id/teams/:team_id/lineup", lineupHandler.SetPosition)
	}

	// --- Staff Routes (/staff) ---
	// Roles: Staff, Admin
	staff := protected.Group("/staff")
	staff.Use(middleware.RoleMiddleware(models.RoleStaff, models.RoleAdmin))
	{
		staff.GET("/dashboard", dashboardHandler.GetStaffStats)
		staff.GET("/payments", paymentHandler.GetAll)
		staff.GET("/payments/:id", paymentHandler.GetByID)
		staff.PUT("/payments/:id", paymentHandler.Update)
		staff.PATCH("/payments/:id/status", paymentHandler.UpdateStatus)
		staff.POST("/payments", paymentHandler.Create)
		staff.DELETE("/payments/:id", paymentHandler.Delete)
		staff.PUT("/tournaments/:id", tournamentHandler.Update)
		staff.GET("/teams", teamHandler.GetAll)
		staff.GET("/teams/:id", teamHandler.GetByID)
		staff.POST("/teams/:id/players", teamHandler.AddPlayer)
		staff.DELETE("/teams/:id/players/:player_id", teamHandler.RemovePlayer)
		staff.PATCH("/matches/:id", matchHandler.Update)
		staff.POST("/matches", matchHandler.Create)
		staff.POST("/matches/:id/events", eventHandler.Create)
		staff.GET("/managers", userHandler.GetAll)
		staff.POST("/managers", userHandler.Create)
		staff.GET("/managers/:id", userHandler.GetByID)
		staff.PUT("/managers/:id", userHandler.Update)
		staff.DELETE("/managers/:id", userHandler.Delete)
	}

	// --- Admin Routes (/admin) ---
	// Roles: Admin
	admin := protected.Group("/admin")
	admin.Use(middleware.RoleMiddleware(models.RoleAdmin))
	{
		admin.GET("/dashboard", dashboardHandler.GetAdminStats)
		admin.GET("/payments", paymentHandler.GetAll)
		admin.GET("/payments/:id", paymentHandler.GetByID)
		admin.PATCH("/payments/:id/status", paymentHandler.UpdateStatus)
		admin.POST("/payments", paymentHandler.Create)
		admin.PUT("/payments/:id", paymentHandler.Update)
		admin.DELETE("/payments/:id", paymentHandler.Delete)
		admin.POST("/tournaments", tournamentHandler.Create)
		admin.DELETE("/tournaments/:id", tournamentHandler.Delete)
		admin.PUT("/tournaments/:id", tournamentHandler.Update)
		admin.POST("/tournaments/:id/generate-fixtures", matchHandler.GenerateFixtures)
		admin.POST("/tournaments/:id/generate-knockout", matchHandler.GenerateKnockout)
		admin.POST("/tournaments/:id/groups", groupHandler.Create)
		admin.GET("/teams", teamHandler.GetAll)
		admin.POST("/teams", teamHandler.Create)
		admin.GET("/teams/:id", teamHandler.GetByID)
		admin.PUT("/teams/:id", teamHandler.Update)
		admin.DELETE("/teams/:id", teamHandler.Delete)
		admin.POST("/teams/:id/players", teamHandler.AddPlayer)
		admin.DELETE("/teams/:id/players/:player_id", teamHandler.RemovePlayer)
		admin.POST("/fields", fieldHandler.Create)
		admin.GET("/audit-logs", auditHandler.GetAll)
		admin.GET("/settings", settingHandler.GetAll)
		admin.GET("/settings/:key", settingHandler.GetByKey)
		admin.POST("/settings", settingHandler.Upsert)
		admin.POST("/matches", matchHandler.Create)
		admin.POST("/matches/:id/events", eventHandler.Create)
		admin.PATCH("/matches/:id", matchHandler.Update)
		admin.GET("/users", userHandler.GetAll)
		admin.POST("/users", userHandler.Create)
		admin.GET("/users/:id", userHandler.GetByID)
		admin.PUT("/users/:id", userHandler.Update)
		admin.DELETE("/users/:id", userHandler.Delete)
	}
}
