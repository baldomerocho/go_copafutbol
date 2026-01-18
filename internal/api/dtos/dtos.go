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
	Name                string                        `json:"name" example:"Summer Cup 2026" validate:"required"`
	Description         string                        `json:"description" example:"The annual summer football tournament"`
	Location            string                        `json:"location" example:"Madrid Sports Complex"`
	StartDate           time.Time                     `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate             time.Time                     `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status              string                        `json:"status" example:"upcoming"`
	Type                models.TournamentType         `json:"type" example:"league"`
	FairPlayEnabled     bool                          `json:"fair_play_enabled" example:"true"`
	SchedulingDay       int                           `json:"scheduling_day" example:"0"`
	SchedulingStartHour int                           `json:"scheduling_start_hour" example:"9"`
	EnrollmentPrice     float64                       `json:"enrollment_price" example:"150.00"`
	MaxTeams            int                           `json:"max_teams" example:"16"`
	AllowLatePayment    bool                          `json:"allow_late_payment" example:"true"`
	PaymentDeadline     *time.Time                    `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	YellowCardThreshold int                           `json:"yellow_card_threshold" example:"3"`
	AdvancingCount      int                           `json:"advancing_count" example:"2"`
	ExtraPrices         []TournamentExtraPriceRequest `json:"extra_prices"`
}

type TournamentExtraPriceRequest struct {
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"25.50"`
}

type TournamentResponse struct {
	ID                  uint                           `json:"id" example:"1"`
	Name                string                         `json:"name" example:"Summer Cup 2026"`
	Description         string                         `json:"description" example:"The annual summer football tournament"`
	Location            string                         `json:"location" example:"Madrid Sports Complex"`
	StartDate           time.Time                      `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate             time.Time                      `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status              string                         `json:"status" example:"upcoming"`
	Type                models.TournamentType          `json:"type" example:"league"`
	FairPlayEnabled     bool                           `json:"fair_play_enabled"`
	SchedulingDay       int                            `json:"scheduling_day"`
	SchedulingStartHour int                            `json:"scheduling_start_hour"`
	EnrollmentPrice     float64                        `json:"enrollment_price" example:"150.00"`
	MaxTeams            int                            `json:"max_teams" example:"16"`
	AllowLatePayment    bool                           `json:"allow_late_payment"`
	PaymentDeadline     *time.Time                     `json:"payment_deadline"`
	YellowCardThreshold int                            `json:"yellow_card_threshold"`
	AdvancingCount      int                            `json:"advancing_count"`
	ExtraPrices         []TournamentExtraPriceResponse `json:"extra_prices"`
	CreatedAt           time.Time                      `json:"created_at"`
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

type MatchUpdateRequest struct {
	ActualStartTime *time.Time         `json:"actual_start_time" example:"2026-06-01T15:05:00Z"`
	ExtraMinutes    int                `json:"extra_minutes" example:"5"`
	Status          models.MatchStatus `json:"status" example:"live"`
	HomeScore       int                `json:"home_score" example:"1"`
	AwayScore       int                `json:"away_score" example:"0"`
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
	Stage              string             `json:"stage" example:"group"`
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
	TeamID      uint                  `json:"team_id" example:"1"`
	TeamName    string                `json:"team_name" example:"Real Madrid CF"`
	PlayerID    *uint                 `json:"player_id" example:"1"`
	PlayerName  string                `json:"player_name" example:"Cristiano Ronaldo"`
	Type        models.MatchEventType `json:"type" example:"goal"`
	Minute      int                   `json:"minute" example:"45"`
	Description string                `json:"description" example:"Goal scored by player 10"`
	FineAmount  float64               `json:"fine_amount" example:"50.0"`
}

// Lineup DTOs
type LineupRequest struct {
	PlayerID uint   `json:"player_id" example:"1" validate:"required"`
	Position string `json:"position" example:"Goalkeeper" validate:"required"`
}

type LineupResponse struct {
	PlayerID   uint   `json:"player_id" example:"1"`
	PlayerName string `json:"player_name" example:"Cristiano Ronaldo"`
	TeamID     uint   `json:"team_id" example:"1"`
	Position   string `json:"position" example:"Goalkeeper"`
}

// Standings DTOs
type StandingsResponse struct {
	TournamentID   uint             `json:"tournament_id" example:"1"`
	TournamentName string           `json:"tournament_name" example:"Summer Cup"`
	Groups         []GroupStandings `json:"groups"`
}

type GroupStandings struct {
	GroupName string           `json:"group_name" example:"Group A"`
	Entries   []StandingsEntry `json:"entries"`
}

type StandingsEntry struct {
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
	FairPlayScore  int    `json:"fair_play_score" example:"-8"` // Penalty points
	Suspended      bool   `json:"suspended" example:"false"`
	IsAdvancing    bool   `json:"is_advancing" example:"true"`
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
	ID            uint      `json:"id"`
	PlayerName    string    `json:"player_name"`
	Reason        string    `json:"reason"`
	MatchesCount  int       `json:"matches_count"`
	MatchesServed int       `json:"matches_served"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

// Player Stats DTOs
type PlayerStatsResponse struct {
	PlayerID   uint   `json:"player_id"`
	PlayerName string `json:"player_name"`
	TeamName   string `json:"team_name"`
	Goals      int    `json:"goals"`
	Yellows    int    `json:"yellows"`
	Reds       int    `json:"reds"`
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
	ID    uint           `json:"id"`
	Name  string         `json:"name" example:"Group A"`
	Teams []TeamResponse `json:"teams"`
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
