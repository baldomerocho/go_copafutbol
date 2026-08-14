package dtos

import (
	"time"

	"github.com/baldomerocho/copafutbol/internal/models"
)

// User DTOs
type UserResponse struct {
	ID    uint            `json:"id" example:"1"`
	Name  string          `json:"name" example:"John Doe"`
	Email string          `json:"email" example:"john@example.com"`
	Role  models.UserRole `json:"role" example:"manager"`
}

type UserCreateRequest struct {
	Name     string          `json:"name" example:"John Doe" validate:"required"`
	Email    string          `json:"email" example:"john@example.com" validate:"required,email"`
	Password string          `json:"password" example:"secret123" validate:"required,min=6"`
	Role     models.UserRole `json:"role" example:"manager" validate:"required"`
}

type UserUpdateRequest struct {
	Name     string           `json:"name" example:"John Doe"`
	Email    string           `json:"email" example:"john@example.com"`
	Password string           `json:"password" example:"secret123"`
	Role     *models.UserRole `json:"role" example:"manager"`
}

type UserUpdateProfileRequest struct {
	Name  string `json:"name" example:"John Doe"`
	Email string `json:"email" example:"john@example.com"`
}

type UserUpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password" example:"oldsecret123" validate:"required"`
	NewPassword     string `json:"new_password" example:"newsecret123" validate:"required,min=6"`
}

type UserUpdateRoleRequest struct {
	Role models.UserRole `json:"role" example:"manager"`
}

// Auth DTOs
type LoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// Tournament DTOs
type TournamentRequest struct {
	Name        string `json:"name" example:"Summer Cup 2026" validate:"required"`
	Season      string `json:"season" example:"2026"`
	Description string `json:"description" example:"The annual summer football tournament"`
	Location    string `json:"location" example:"Madrid Sports Complex"`
	LogoURL     string `json:"logo_url" example:"https://example.com/cup.png"`

	StartDate time.Time               `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate   time.Time               `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status    models.TournamentStatus `json:"status" example:"upcoming"`
	Type      models.TournamentType   `json:"type" example:"league"`

	DoubleRound     bool `json:"double_round" example:"false"`
	AdvancingCount  int  `json:"advancing_count" example:"2"`
	KnockoutLegs    int  `json:"knockout_legs" example:"1"`
	ThirdPlaceMatch bool `json:"third_place_match" example:"false"`

	PointsWin   int    `json:"points_win" example:"3"`
	PointsDraw  int    `json:"points_draw" example:"1"`
	PointsLoss  int    `json:"points_loss" example:"0"`
	Tiebreakers string `json:"tiebreakers" example:"goal_difference,goals_for"`

	FairPlayEnabled       bool `json:"fair_play_enabled" example:"true"`
	FairPlayYellowPenalty int  `json:"fair_play_yellow_penalty" example:"1"`
	FairPlayRedPenalty    int  `json:"fair_play_red_penalty" example:"3"`
	YellowCardThreshold   int  `json:"yellow_card_threshold" example:"3"`
	YellowSuspensionGames int  `json:"yellow_suspension_games" example:"1"`
	RedSuspensionGames    int  `json:"red_suspension_games" example:"1"`

	MinPlayersPerTeam int `json:"min_players_per_team" example:"7"`
	MaxPlayersPerTeam int `json:"max_players_per_team" example:"25"`

	SchedulingDay        int `json:"scheduling_day" example:"0"`
	SchedulingStartHour  int `json:"scheduling_start_hour" example:"9"`
	MatchDurationMinutes int `json:"match_duration_minutes" example:"90"`
	SlotIntervalMinutes  int `json:"slot_interval_minutes" example:"120"`
	DaysBetweenRounds    int `json:"days_between_rounds" example:"7"`

	RegistrationOpen bool                          `json:"registration_open" example:"true"`
	EnrollmentPrice  float64                       `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                           `json:"max_teams" example:"16"`
	AllowLatePayment bool                          `json:"allow_late_payment" example:"true"`
	PaymentDeadline  *time.Time                    `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	ExtraPrices      []TournamentExtraPriceRequest `json:"extra_prices"`
}

type TournamentExtraPriceRequest struct {
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"25.50"`
}

type TournamentResponse struct {
	ID          uint   `json:"id" example:"1"`
	Name        string `json:"name" example:"Summer Cup 2026"`
	Season      string `json:"season" example:"2026"`
	Description string `json:"description" example:"The annual summer football tournament"`
	Location    string `json:"location" example:"Madrid Sports Complex"`
	LogoURL     string `json:"logo_url"`

	StartDate time.Time               `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate   time.Time               `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status    models.TournamentStatus `json:"status" example:"upcoming"`
	Type      models.TournamentType   `json:"type" example:"league"`

	DoubleRound     bool `json:"double_round"`
	AdvancingCount  int  `json:"advancing_count"`
	KnockoutLegs    int  `json:"knockout_legs"`
	ThirdPlaceMatch bool `json:"third_place_match"`

	PointsWin   int    `json:"points_win"`
	PointsDraw  int    `json:"points_draw"`
	PointsLoss  int    `json:"points_loss"`
	Tiebreakers string `json:"tiebreakers"`

	FairPlayEnabled       bool `json:"fair_play_enabled"`
	FairPlayYellowPenalty int  `json:"fair_play_yellow_penalty"`
	FairPlayRedPenalty    int  `json:"fair_play_red_penalty"`
	YellowCardThreshold   int  `json:"yellow_card_threshold"`
	YellowSuspensionGames int  `json:"yellow_suspension_games"`
	RedSuspensionGames    int  `json:"red_suspension_games"`

	MinPlayersPerTeam int `json:"min_players_per_team"`
	MaxPlayersPerTeam int `json:"max_players_per_team"`

	SchedulingDay        int `json:"scheduling_day"`
	SchedulingStartHour  int `json:"scheduling_start_hour"`
	MatchDurationMinutes int `json:"match_duration_minutes"`
	SlotIntervalMinutes  int `json:"slot_interval_minutes"`
	DaysBetweenRounds    int `json:"days_between_rounds"`

	RegistrationOpen bool                           `json:"registration_open"`
	EnrollmentPrice  float64                        `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                            `json:"max_teams" example:"16"`
	AllowLatePayment bool                           `json:"allow_late_payment"`
	PaymentDeadline  *time.Time                     `json:"payment_deadline"`
	ExtraPrices      []TournamentExtraPriceResponse `json:"extra_prices"`

	TeamCount int       `json:"team_count"`
	CreatedAt time.Time `json:"created_at"`
}

type TournamentExtraPriceResponse struct {
	ID     uint    `json:"id" example:"1"`
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"25.50"`
}

// Team DTOs
type TeamRequest struct {
	Name         string `json:"name" example:"Real Madrid CF" validate:"required"`
	TournamentID *uint  `json:"tournament_id,omitempty" example:"1"`
	ManagerID    uint   `json:"manager_id" example:"1" validate:"required"`
}

type TeamResponse struct {
	ID           uint             `json:"id" example:"1"`
	Name         string           `json:"name" example:"Real Madrid CF"`
	ManagerID    uint             `json:"manager_id" example:"1"`
	TournamentID *uint            `json:"tournament_id,omitempty" example:"1"`
	Manager      *UserResponse    `json:"manager,omitempty"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
	Players      []PlayerResponse `json:"players"`
	Tournament   SimpleRelation   `json:"tournament,omitempty"`
}

// Player DTOs
type PlayerRequest struct {
	Name   string `json:"name" example:"Cristiano Ronaldo" validate:"required"`
	Number int    `json:"number" example:"7"`
}

type PlayerResponse struct {
	ID        uint      `json:"id" example:"1"`
	Name      string    `json:"name" example:"Cristiano Ronaldo"`
	TeamID    uint      `json:"team_id" example:"1"`
	Number    int       `json:"number" example:"7"`
	CreatedAt time.Time `json:"created_at"`
}

// Payment DTOs
type PaymentRequest struct {
	TeamID       uint               `json:"team_id" example:"1" validate:"required"`
	TournamentID uint               `json:"tournament_id" example:"1" validate:"required"`
	Amount       float64            `json:"amount" example:"150.0" validate:"required"`
	ExternalID   string             `json:"external_id" example:"PAY-123456"`
	Type         models.PaymentType `json:"type" example:"enrollment" validate:"required"`
	MatchEventID *uint              `json:"match_event_id,omitempty"`
}

type PaymentResponse struct {
	ID           uint                 `json:"id" example:"1"`
	ManagerID    uint                 `json:"manager_id" example:"1"`
	TeamID       uint                 `json:"team_id" example:"1"`
	TournamentID uint                 `json:"tournament_id" example:"1"`
	Amount       float64              `json:"amount" example:"150.0"`
	ExternalID   string               `json:"external_id" example:"PAY-123456"`
	Status       models.PaymentStatus `json:"status" example:"approved"`
	Type         models.PaymentType   `json:"type" example:"enrollment"`
	MatchEventID *uint                `json:"match_event_id,omitempty"`
	CreatedAt    time.Time            `json:"created_at"`
	Team         SimpleRelation       `json:"team"`
	Tournament   SimpleRelation       `json:"tournament"`
}

// Monitoring DTOs
type MonitoringTeamStatus struct {
	TeamID           uint             `json:"team_id" example:"1"`
	TeamName         string           `json:"team_name" example:"Real Madrid CF"`
	ManagerName      string           `json:"manager_name" example:"John Doe"`
	TournamentName   string           `json:"tournament_name" example:"Summer Cup"`
	TotalExpected    float64          `json:"total_expected" example:"200.0"`
	TotalPaid        float64          `json:"total_paid" example:"150.0"`
	StatusPercentage float64          `json:"status_percentage" example:"75.0"`
	MissingPayments  []MissingPayment `json:"missing_payments"`
	IsFullyPaid      bool             `json:"is_fully_paid" example:"false"`
}

type MissingPayment struct {
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"50.0"`
	Type   string  `json:"type" example:"extra"` // enrollment or extra
}

// Match DTOs
type MatchRequest struct {
	TournamentID       uint      `json:"tournament_id" example:"1" validate:"required"`
	HomeTeamID         uint      `json:"home_team_id" example:"1" validate:"required"`
	AwayTeamID         uint      `json:"away_team_id" example:"2" validate:"required"`
	FieldID            *uint     `json:"field_id,omitempty" example:"1"`
	GroupID            *uint     `json:"group_id,omitempty" example:"1"`
	Stage              string    `json:"stage" example:"group"`
	EstimatedStartTime time.Time `json:"estimated_start_time" example:"2026-06-01T15:00:00Z" validate:"required"`
}

// MatchUpdateRequest uses pointers so an omitted field keeps its stored value.
// Sending only {"status":"live"} must not reset the score to 0-0.
type MatchUpdateRequest struct {
	EstimatedStartTime *time.Time         `json:"estimated_start_time" example:"2026-06-01T15:00:00Z"`
	ActualStartTime    *time.Time         `json:"actual_start_time" example:"2026-06-01T15:05:00Z"`
	FieldID            *uint              `json:"field_id" example:"1"`
	ExtraMinutes       *int               `json:"extra_minutes" example:"5"`
	Status             models.MatchStatus `json:"status" example:"live"`
	HomeScore          *int               `json:"home_score" example:"1"`
	AwayScore          *int               `json:"away_score" example:"0"`
}

type MatchResponse struct {
	ID                 uint               `json:"id" example:"1"`
	TournamentID       uint               `json:"tournament_id" example:"1"`
	HomeTeamID         uint               `json:"home_team_id" example:"1"`
	AwayTeamID         uint               `json:"away_team_id" example:"2"`
	HomeTeamName       string             `json:"home_team_name" example:"Real Madrid CF"`
	AwayTeamName       string             `json:"away_team_name" example:"FC Barcelona"`
	FieldID            *uint              `json:"field_id,omitempty"`
	FieldName          string             `json:"field_name,omitempty" example:"Main Stadium"`
	GroupID            *uint              `json:"group_id,omitempty"`
	GroupName          string             `json:"group_name,omitempty" example:"Grupo A"`
	Stage              string             `json:"stage" example:"group"`
	Round              int                `json:"round" example:"1"`
	EstimatedStartTime time.Time          `json:"estimated_start_time" example:"2026-06-01T15:00:00Z"`
	ActualStartTime    *time.Time         `json:"actual_start_time" example:"2026-06-01T15:05:00Z"`
	ExtraMinutes       int                `json:"extra_minutes" example:"5"`
	Status             models.MatchStatus `json:"status" example:"scheduled"`
	HomeScore          int                `json:"home_score" example:"0"`
	AwayScore          int                `json:"away_score" example:"0"`
	CreatedAt          time.Time          `json:"created_at"`
}

type MatchDetailsResponse struct {
	Match   MatchResponse        `json:"match"`
	Events  []MatchEventResponse `json:"events"`
	Lineups []LineupResponse     `json:"lineups"`
}

// Match Event DTOs
type MatchEventRequest struct {
	TeamID      uint                  `json:"team_id" example:"1" validate:"required"`
	PlayerID    *uint                 `json:"player_id" example:"1"`
	Type        models.MatchEventType `json:"type" example:"goal" validate:"required"`
	Minute      int                   `json:"minute" example:"45" validate:"required"`
	Description string                `json:"description" example:"Goal scored by player 10"`
	FineAmount  float64               `json:"fine_amount" example:"50.0"`
}

type MatchEventResponse struct {
	ID          uint                  `json:"id" example:"201"`
	MatchID     uint                  `json:"match_id" example:"1"`
	TeamID      uint                  `json:"team_id" example:"1"`
	TeamName    string                `json:"team_name" example:"Real Madrid CF"`
	PlayerID    *uint                 `json:"player_id" example:"1"`
	PlayerName  string                `json:"player_name" example:"Cristiano Ronaldo"`
	Type        models.MatchEventType `json:"type" example:"goal"`
	Minute      int                   `json:"minute" example:"45"`
	Description string                `json:"description" example:"Gol de cabeza"`
	FineAmount  float64               `json:"fine_amount" example:"50.0"`
	IsPaid      bool                  `json:"is_paid" example:"false"`
	CreatedAt   time.Time             `json:"created_at"`
}

// Lineup DTOs
type LineupRequest struct {
	PlayerID uint   `json:"player_id" example:"1" validate:"required"`
	Position string `json:"position" example:"Portero" validate:"required"`
	Starter  bool   `json:"starter" example:"true"`
}

// LineupBulkRequest replaces a team's whole lineup for a match in one call.
type LineupBulkRequest struct {
	Players []LineupRequest `json:"players"`
}

type LineupResponse struct {
	ID           uint   `json:"id"`
	MatchID      uint   `json:"match_id"`
	PlayerID     uint   `json:"player_id" example:"1"`
	PlayerName   string `json:"player_name" example:"Cristiano Ronaldo"`
	PlayerNumber int    `json:"player_number" example:"7"`
	TeamID       uint   `json:"team_id" example:"1"`
	Position     string `json:"position" example:"Portero"`
	Starter      bool   `json:"starter" example:"true"`
	Suspended    bool   `json:"suspended" example:"false"`
}

// Standings DTOs
type StandingsResponse struct {
	TournamentID   uint                  `json:"tournament_id" example:"1"`
	TournamentName string                `json:"tournament_name" example:"Summer Cup"`
	Type           models.TournamentType `json:"type" example:"league"`
	Tiebreakers    []string              `json:"tiebreakers"`
	PointsWin      int                   `json:"points_win" example:"3"`
	PointsDraw     int                   `json:"points_draw" example:"1"`
	Groups         []GroupStandings      `json:"groups"`
}

type GroupStandings struct {
	GroupID   *uint            `json:"group_id"`
	GroupName string           `json:"group_name" example:"Grupo A"`
	Entries   []StandingsEntry `json:"entries"`
}

type StandingsEntry struct {
	Position       int    `json:"position" example:"1"`
	TeamID         uint   `json:"team_id" example:"1"`
	TeamName       string `json:"team_name" example:"Real Madrid CF"`
	MatchesPlayed  int    `json:"matches_played" example:"10"`
	Wins           int    `json:"wins" example:"7"`
	Draws          int    `json:"draws" example:"2"`
	Losses         int    `json:"losses" example:"1"`
	GoalsFor       int    `json:"goals_for" example:"25"`
	GoalsAgainst   int    `json:"goals_against" example:"10"`
	GoalDifference int    `json:"goal_difference" example:"15"`
	Points         int    `json:"points" example:"23"`
	YellowCards    int    `json:"yellow_cards" example:"5"`
	RedCards       int    `json:"red_cards" example:"1"`
	FairPlayScore  int    `json:"fair_play_score" example:"-8"` // Penalty points, lower is worse
	Form           string `json:"form" example:"WWDLW"`         // most recent results, newest last
	IsAdvancing    bool   `json:"is_advancing" example:"true"`
}

// BracketRound groups the matches of one knockout stage.
type BracketRound struct {
	Stage   string          `json:"stage" example:"semi-final"`
	Label   string          `json:"label" example:"Semifinal"`
	Matches []MatchResponse `json:"matches"`
}

// Field DTOs
type FieldRequest struct {
	Name     string `json:"name" example:"Main Stadium" validate:"required"`
	Location string `json:"location" example:"North Wing"`
	Capacity int    `json:"capacity" example:"500"`
}

type FieldResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	Capacity  int       `json:"capacity"`
	CreatedAt time.Time `json:"created_at"`
}

// Suspension DTOs
type SuspensionResponse struct {
	ID            uint       `json:"id"`
	PlayerID      uint       `json:"player_id"`
	PlayerName    string     `json:"player_name"`
	TeamID        uint       `json:"team_id"`
	TeamName      string     `json:"team_name"`
	TournamentID  uint       `json:"tournament_id"`
	MatchEventID  uint       `json:"match_event_id"`
	Reason        string     `json:"reason"`
	MatchesCount  int        `json:"matches_count"`
	MatchesServed int        `json:"matches_served"`
	IsActive      bool       `json:"is_active"`
	EndDate       *time.Time `json:"end_date"`
	CreatedAt     time.Time  `json:"created_at"`
}

// SuspensionUpdateRequest lets an organizer serve, extend or lift a sanction.
type SuspensionUpdateRequest struct {
	MatchesCount  *int  `json:"matches_count" example:"2"`
	MatchesServed *int  `json:"matches_served" example:"1"`
	IsActive      *bool `json:"is_active" example:"false"`
}

// Player Stats DTOs
type PlayerStatsResponse struct {
	PlayerID     uint   `json:"player_id"`
	PlayerName   string `json:"player_name"`
	PlayerNumber int    `json:"player_number"`
	TeamID       uint   `json:"team_id"`
	TeamName     string `json:"team_name"`
	Goals        int    `json:"goals"`
	Yellows      int    `json:"yellows"`
	Reds         int    `json:"reds"`
}

type SettingRequest struct {
	Key      string                 `json:"key" validate:"required" example:"app"`
	Metadata map[string]interface{} `json:"metadata" validate:"required" example:"{}"`
}

type SettingResponse struct {
	ID       uint                   `json:"id"`
	Key      string                 `json:"key"`
	Metadata map[string]interface{} `json:"metadata"`
}

type SettingAppPublicResponse struct {
	Metadata map[string]interface{} `json:"metadata"`
}

// Group DTOs
type TournamentGroupResponse struct {
	ID           uint           `json:"id"`
	TournamentID uint           `json:"tournament_id"`
	Name         string         `json:"name" example:"Group A"`
	Teams        []TeamResponse `json:"teams"`
	TeamCount    int            `json:"team_count"`
}

type TournamentGroupRequest struct {
	Name    string `json:"name" example:"Grupo A" validate:"required"`
	TeamIDs []uint `json:"team_ids"`
}

// GroupTeamsRequest replaces the full membership of a group in one call.
type GroupTeamsRequest struct {
	TeamIDs []uint `json:"team_ids"`
}

// AutoAssignGroupsRequest distributes every enrolled team across N groups.
type AutoAssignGroupsRequest struct {
	GroupCount int  `json:"group_count" example:"4" validate:"required"`
	Shuffle    bool `json:"shuffle" example:"true"`
}

// Audit Log DTOs
type AuditLogResponse struct {
	ID        uint      `json:"id"`
	UserEmail string    `json:"user_email"`
	Action    string    `json:"action"`
	Entity    string    `json:"entity"`
	EntityID  uint      `json:"entity_id"`
	OldValue  string    `json:"old_value"`
	NewValue  string    `json:"new_value"`
	Timestamp time.Time `json:"timestamp"`
}

// Dashboard DTOs
type AdminDashboardResponse struct {
	TotalTournaments int64   `json:"total_tournaments" example:"5"`
	TotalTeams       int64   `json:"total_teams" example:"40"`
	TotalUsers       int64   `json:"total_users" example:"100"`
	TotalRevenue     float64 `json:"total_revenue" example:"5000.0"`
	PendingPayments  int64   `json:"pending_payments" example:"10"`
	ActiveMatches    int64   `json:"active_matches" example:"4"`
}

type StaffDashboardResponse struct {
	ActiveTournaments int64 `json:"active_tournaments" example:"2"`
	UpcomingMatches   int64 `json:"upcoming_matches" example:"15"`
	PendingPayments   int64 `json:"pending_payments" example:"5"`
	RecentEvents      int64 `json:"recent_events" example:"20"`
}

type ManagerDashboardResponse struct {
	MyTeams         int64   `json:"my_teams" example:"2"`
	TotalPlayers    int64   `json:"total_players" example:"25"`
	UpcomingMatches int64   `json:"upcoming_matches" example:"3"`
	PaymentsStatus  float64 `json:"payments_status" example:"85.5"` // Percentage paid
}

type SimpleRelation struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
