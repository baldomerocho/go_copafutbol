package api

import (
	_ "github.com/baldomerocho/copafutbol/docs"
	"github.com/baldomerocho/copafutbol/internal/api/handlers"
	"github.com/baldomerocho/copafutbol/internal/middleware"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// groupSet lets one capability be mounted under several role prefixes at once.
// The frontend builds every URL as /<role-prefix>/<resource>, so an endpoint that
// staff and admin may both call has to exist under both prefixes — registering it
// once under /admin only is what produced silent 404s for staff.
type groupSet []*echo.Group

func (gs groupSet) GET(path string, h echo.HandlerFunc)    { gs.add("GET", path, h) }
func (gs groupSet) POST(path string, h echo.HandlerFunc)   { gs.add("POST", path, h) }
func (gs groupSet) PUT(path string, h echo.HandlerFunc)    { gs.add("PUT", path, h) }
func (gs groupSet) PATCH(path string, h echo.HandlerFunc)  { gs.add("PATCH", path, h) }
func (gs groupSet) DELETE(path string, h echo.HandlerFunc) { gs.add("DELETE", path, h) }

func (gs groupSet) add(method, path string, h echo.HandlerFunc) {
	for _, g := range gs {
		g.Add(method, path, h)
	}
}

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
	suspensionHandler := &handlers.SuspensionHandler{}
	clubHandler := &handlers.ClubHandler{}
	clubPoolHandler := &handlers.ClubPoolHandler{}
	waiverHandler := &handlers.WaiverHandler{}
	playerHandler := &handlers.PlayerHandler{}

	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.GET("/health", handlers.Health)

	// --- Auth ---
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	// --- Public (no authentication) ---
	public := e.Group("/public")
	{
		public.GET("/tournaments", tournamentHandler.GetAll)
		public.GET("/tournaments/:id", tournamentHandler.GetByID)
		public.GET("/tournaments/:id/standings", matchHandler.GetStandings)
		public.GET("/tournaments/:id/player-stats", matchHandler.GetPlayerStats)
		public.GET("/tournaments/:id/groups", groupHandler.List)
		public.GET("/tournaments/:id/matches", matchHandler.GetAll)
		public.GET("/tournaments/:id/teams", teamHandler.GetPublicTeams)
		public.GET("/tournaments/:id/suspensions", suspensionHandler.List)
		public.GET("/tournaments/:id/bracket", matchHandler.GetBracket)
		public.GET("/matches", matchHandler.GetAll)
		public.GET("/matches/:id", matchHandler.GetByID)
		public.GET("/clubs/:id", clubHandler.GetByID)
		public.GET("/players/:id", playerHandler.GetByID)
		public.GET("/players/:id/profile", playerHandler.Profile)
		public.GET("/teams/:id", teamHandler.GetPublicByID)
		public.GET("/teams/:id/players", teamHandler.GetPlayers)
		public.GET("/fields", fieldHandler.GetAll)
		public.GET("/fields/:id", fieldHandler.GetByID)
		public.GET("/settings/app", settingHandler.GetAppConfig)
		public.GET("/settings/catalogs", settingHandler.GetCatalogs)
	}

	// --- Authenticated base ---
	protected := e.Group("")
	protected.Use(middleware.JWTMiddleware)

	protected.GET("/profile", userHandler.GetProfile)
	protected.PUT("/profile", userHandler.UpdateProfile)
	protected.PUT("/profile/password", userHandler.UpdatePassword)

	manager := protected.Group("/manager")
	manager.Use(middleware.RoleMiddleware(models.RoleManager, models.RoleStaff, models.RoleAdmin))

	staff := protected.Group("/staff")
	staff.Use(middleware.RoleMiddleware(models.RoleStaff, models.RoleAdmin))

	admin := protected.Group("/admin")
	admin.Use(middleware.RoleMiddleware(models.RoleAdmin))

	// Capability sets, named after the lowest role that may use them. Handlers
	// still scope rows by role — see TeamHandler.scopeToOwnedTeams.
	everyone := groupSet{manager, staff, admin}
	organizers := groupSet{staff, admin}

	// --- Dashboards ---
	manager.GET("/dashboard", dashboardHandler.GetManagerStats)
	staff.GET("/dashboard", dashboardHandler.GetStaffStats)
	admin.GET("/dashboard", dashboardHandler.GetAdminStats)

	// --- Clubs ---
	everyone.GET("/clubs", clubHandler.GetAll)
	everyone.POST("/clubs", clubHandler.Create)
	everyone.GET("/clubs/:id", clubHandler.GetByID)
	everyone.PUT("/clubs/:id", clubHandler.Update)
	everyone.DELETE("/clubs/:id", clubHandler.Delete)

	// The club's books: the pool a tournament entry is drawn from.
	everyone.GET("/clubs/:id/players", clubPoolHandler.List)
	everyone.POST("/clubs/:id/players", clubPoolHandler.Add)
	everyone.PUT("/clubs/:id/players/:player_id", clubPoolHandler.Update)
	everyone.DELETE("/clubs/:id/players/:player_id", clubPoolHandler.Remove)
	// Registered before the :player_id routes so "copy" is not read as an id.
	everyone.POST("/clubs/:id/players/copy/:team_id", clubPoolHandler.CopyToTeam)

	// Authorisation requests: a delegate raises them by registering someone the
	// rules stop; only an organizer resolves them.
	everyone.GET("/waivers", waiverHandler.List)
	organizers.POST("/waivers/:id/approve", waiverHandler.Approve)
	organizers.POST("/waivers/:id/reject", waiverHandler.Reject)

	// --- Players (people, independent of any squad) ---
	everyone.GET("/players", playerHandler.Search)
	everyone.GET("/players/:id", playerHandler.GetByID)
	everyone.PUT("/players/:id", playerHandler.Update)

	// --- Teams and rosters ---
	everyone.GET("/teams", teamHandler.GetAll)
	everyone.POST("/teams", teamHandler.Create)
	everyone.GET("/teams/:id", teamHandler.GetByID)
	everyone.PUT("/teams/:id", teamHandler.Update)
	everyone.DELETE("/teams/:id", teamHandler.Delete)
	everyone.POST("/teams/:id/enroll", teamHandler.Enroll)
	everyone.POST("/teams/:id/players", teamHandler.AddPlayer)
	everyone.PUT("/teams/:id/players/:player_id", teamHandler.UpdatePlayer)
	everyone.DELETE("/teams/:id/players/:player_id", teamHandler.RemovePlayer)
	organizers.GET("/teams/monitoring", teamHandler.GetMonitoring)
	organizers.POST("/teams/:id/withdraw", teamHandler.Withdraw)

	// --- Payments ---
	everyone.GET("/payments", paymentHandler.GetAll)
	everyone.GET("/payments/summary", paymentHandler.Summary)
	everyone.POST("/payments", paymentHandler.Create)
	everyone.GET("/payments/:id", paymentHandler.GetByID)
	organizers.PUT("/payments/:id", paymentHandler.Update)
	organizers.PATCH("/payments/:id/status", paymentHandler.UpdateStatus)
	organizers.DELETE("/payments/:id", paymentHandler.Delete)

	// --- Tournaments ---
	organizers.POST("/tournaments", tournamentHandler.Create)
	organizers.PUT("/tournaments/:id", tournamentHandler.Update)
	organizers.POST("/tournaments/:id/generate-fixtures", matchHandler.GenerateFixtures)
	organizers.POST("/tournaments/:id/generate-knockout", matchHandler.GenerateKnockout)
	organizers.DELETE("/tournaments/:id/fixtures", matchHandler.ClearFixtures)
	admin.DELETE("/tournaments/:id", tournamentHandler.Delete)

	// --- Groups ---
	organizers.GET("/tournaments/:id/groups", groupHandler.List)
	organizers.POST("/tournaments/:id/groups", groupHandler.Create)
	organizers.PUT("/tournaments/:id/groups/:group_id", groupHandler.Update)
	organizers.DELETE("/tournaments/:id/groups/:group_id", groupHandler.Delete)
	organizers.PUT("/tournaments/:id/groups/:group_id/teams", groupHandler.SetTeams)
	organizers.POST("/tournaments/:id/groups/auto", groupHandler.AutoAssign)

	// --- Fields ---
	organizers.POST("/fields", fieldHandler.Create)
	organizers.PUT("/fields/:id", fieldHandler.Update)
	organizers.DELETE("/fields/:id", fieldHandler.Delete)

	// --- Matches ---
	organizers.POST("/matches", matchHandler.Create)
	organizers.PATCH("/matches/:id", matchHandler.Update)
	organizers.DELETE("/matches/:id", matchHandler.Delete)
	organizers.POST("/matches/:id/events", eventHandler.Create)
	organizers.DELETE("/matches/:id/events/:event_id", eventHandler.Delete)
	everyone.GET("/matches/:id/events", eventHandler.List)

	// --- Lineups ---
	everyone.GET("/matches/:id/teams/:team_id/lineup", lineupHandler.Get)
	everyone.POST("/matches/:id/teams/:team_id/lineup", lineupHandler.SetPosition)
	everyone.PUT("/matches/:id/teams/:team_id/lineup", lineupHandler.SetLineup)
	everyone.DELETE("/matches/:id/teams/:team_id/lineup/:player_id", lineupHandler.RemovePlayer)

	// --- Suspensions ---
	organizers.GET("/suspensions", suspensionHandler.List)
	organizers.PATCH("/suspensions/:id", suspensionHandler.Update)

	// --- Users ---
	staff.GET("/managers", userHandler.GetAll)
	staff.POST("/managers", userHandler.Create)
	staff.GET("/managers/:id", userHandler.GetByID)
	staff.PUT("/managers/:id", userHandler.Update)
	staff.DELETE("/managers/:id", userHandler.Delete)

	admin.GET("/users", userHandler.GetAll)
	admin.POST("/users", userHandler.Create)
	admin.GET("/users/:id", userHandler.GetByID)
	admin.PUT("/users/:id", userHandler.Update)
	admin.DELETE("/users/:id", userHandler.Delete)

	// --- Platform administration ---
	admin.GET("/audit-logs", auditHandler.GetAll)
	admin.GET("/settings", settingHandler.GetAll)
	admin.GET("/settings/:key", settingHandler.GetByKey)
	admin.POST("/settings", settingHandler.Upsert)
}
