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

	MinPlayersPerTeam int    `json:"min_players_per_team" example:"7"`
	MaxPlayersPerTeam int    `json:"max_players_per_team" example:"25"`
	MinPlayerAge      int    `json:"min_player_age" example:"16"`
	MaxPlayerAge      int    `json:"max_player_age" example:"40"`
	KnockoutTiebreaks string `json:"knockout_tiebreaks" example:"away_goals,extra_time,penalties"`

	// Eligibility policies: allowed, requires_approval or blocked.
	PolicyOtherTeamSameTournament models.EligibilityPolicy `json:"policy_other_team_same_tournament" example:"blocked"`
	PolicyOtherActiveTournament   models.EligibilityPolicy `json:"policy_other_active_tournament" example:"allowed"`
	PolicyMissingDocument         models.EligibilityPolicy `json:"policy_missing_document" example:"allowed"`
	PolicyOutsideAgeRange         models.EligibilityPolicy `json:"policy_outside_age_range" example:"blocked"`

	SchedulingDay        int `json:"scheduling_day" example:"0"`
	SchedulingStartHour  int `json:"scheduling_start_hour" example:"9"`
	MatchDurationMinutes int `json:"match_duration_minutes" example:"90"`
	SlotIntervalMinutes  int `json:"slot_interval_minutes" example:"120"`
	DaysBetweenRounds    int `json:"days_between_rounds" example:"7"`

	RegistrationOpen bool                   `json:"registration_open" example:"true"`
	EnrollmentPrice  float64                `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                    `json:"max_teams" example:"16"`
	AllowLatePayment bool                   `json:"allow_late_payment" example:"true"`
	PaymentDeadline  *time.Time             `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	Currency         string                 `json:"currency" example:"GTQ"`
	Fees             []TournamentFeeRequest `json:"fees"`
}

// TournamentFeeRequest is one line of the rate card. Code is what links a waiver
// to what it costs: a fee coded "other_active_tournament" is charged when the
// organizer authorises that rule.
type TournamentFeeRequest struct {
	Code      string  `json:"code" example:"uniform"`
	Name      string  `json:"name" example:"Uniforme"`
	Amount    float64 `json:"amount" example:"25.50"`
	Mandatory bool    `json:"mandatory" example:"true"`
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

	MinPlayersPerTeam int    `json:"min_players_per_team"`
	MaxPlayersPerTeam int    `json:"max_players_per_team"`
	MinPlayerAge      int    `json:"min_player_age"`
	MaxPlayerAge      int    `json:"max_player_age"`
	KnockoutTiebreaks string `json:"knockout_tiebreaks"`

	PolicyOtherTeamSameTournament models.EligibilityPolicy `json:"policy_other_team_same_tournament"`
	PolicyOtherActiveTournament   models.EligibilityPolicy `json:"policy_other_active_tournament"`
	PolicyMissingDocument         models.EligibilityPolicy `json:"policy_missing_document"`
	PolicyOutsideAgeRange         models.EligibilityPolicy `json:"policy_outside_age_range"`

	SchedulingDay        int `json:"scheduling_day"`
	SchedulingStartHour  int `json:"scheduling_start_hour"`
	MatchDurationMinutes int `json:"match_duration_minutes"`
	SlotIntervalMinutes  int `json:"slot_interval_minutes"`
	DaysBetweenRounds    int `json:"days_between_rounds"`

	RegistrationOpen bool                    `json:"registration_open"`
	EnrollmentPrice  float64                 `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                     `json:"max_teams" example:"16"`
	AllowLatePayment bool                    `json:"allow_late_payment"`
	PaymentDeadline  *time.Time              `json:"payment_deadline"`
	Currency         string                  `json:"currency" example:"GTQ"`
	Fees             []TournamentFeeResponse `json:"fees"`

	// Podium is filled only where it is worth the queries — the tournament detail
	// and the public listing of finished tournaments.
	Podium *PodiumResponse `json:"podium,omitempty"`

	TeamCount int       `json:"team_count"`
	CreatedAt time.Time `json:"created_at"`
}

// PodiumResponse names who won, once a tournament is actually decided. Nil until
// then — a leader with rounds left to play is not a champion.
type PodiumResponse struct {
	ChampionID   uint   `json:"champion_id"`
	ChampionName string `json:"champion_name" example:"Deportivo Central Primera"`
	RunnerUpID   uint   `json:"runner_up_id"`
	RunnerUpName string `json:"runner_up_name"`
	ThirdID      uint   `json:"third_id,omitempty"`
	ThirdName    string `json:"third_name,omitempty"`
}

type TournamentFeeResponse struct {
	ID        uint    `json:"id" example:"1"`
	Code      string  `json:"code" example:"uniform"`
	Name      string  `json:"name" example:"Uniforme"`
	Amount    float64 `json:"amount" example:"25.50"`
	Mandatory bool    `json:"mandatory" example:"true"`
}

// ClubPlayerRequest adds someone to the club's books. Either name a person who
// already exists, or supply the details to create them.
type ClubPlayerRequest struct {
	PlayerID  uint       `json:"player_id" example:"1"`
	Name      string     `json:"name" example:"Juan Pérez"`
	Document  string     `json:"document" example:"1234567890101"`
	BirthDate *time.Time `json:"birth_date"`
	Position  string     `json:"position" example:"forward"`
	Number    int        `json:"number" example:"10"`
	PhotoURL  string     `json:"photo_url"`
	Phone     string     `json:"phone"`
	Active    *bool      `json:"active"`
}

// ClubPlayerResponse is one person on the club's books.
type ClubPlayerResponse struct {
	ID       uint           `json:"id"`
	ClubID   uint           `json:"club_id"`
	PlayerID uint           `json:"player_id"`
	Player   PlayerResponse `json:"player"`
	Position string         `json:"position" example:"forward"`
	Number   int            `json:"number" example:"10"`
	Active   bool           `json:"active"`
	// RegisteredIn names the tournaments this person is currently entered in, so a
	// delegate can see at a glance who is already committed elsewhere.
	RegisteredIn []string `json:"registered_in"`
}

// CopyPoolRequest enters club players into a tournament squad. An empty list
// means everyone currently on the club's books.
type CopyPoolRequest struct {
	PlayerIDs []uint `json:"player_ids"`
	// Reason is carried onto any authorisation the entries turn out to need.
	Reason string `json:"reason" example:"Plantilla de la temporada anterior"`
}

// CopyPoolResponse reports what the import did. Nobody is skipped silently: a
// squad list that quietly lost four players is worse than one that explains why.
type CopyPoolResponse struct {
	Registered      int            `json:"registered" example:"18"`
	PendingApproval int            `json:"pending_approval" example:"2"`
	AlreadyOn       int            `json:"already_on" example:"3"`
	Skipped         []CopyPoolSkip `json:"skipped"`
}

type CopyPoolSkip struct {
	PlayerID   uint   `json:"player_id"`
	PlayerName string `json:"player_name" example:"Juan Pérez"`
	Reason     string `json:"reason" example:"Ya está registrado con Deportivo Central Primera"`
}

// RegistrationWaiverRequest raises an authorisation request, or answers one.
type RegistrationWaiverRequest struct {
	Reason string `json:"reason" example:"Es el único portero disponible"`
	Notes  string `json:"notes" example:"Autorizado por la comisión"`
}

// RegistrationWaiverResponse is an authorisation request and where it stands.
type RegistrationWaiverResponse struct {
	ID             uint                `json:"id"`
	TournamentID   uint                `json:"tournament_id"`
	TournamentName string              `json:"tournament_name" example:"Copa Apertura"`
	TeamID         uint                `json:"team_id"`
	TeamName       string              `json:"team_name" example:"Deportivo Central Primera"`
	PlayerID       uint                `json:"player_id"`
	PlayerName     string              `json:"player_name" example:"Juan Pérez"`
	Rule           string              `json:"rule" example:"other_active_tournament"`
	Detail         string              `json:"detail"`
	Reason         string              `json:"reason"`
	Status         models.WaiverStatus `json:"status" example:"pending"`
	FeeAmount      float64             `json:"fee_amount" example:"50.00"`
	Currency       string              `json:"currency" example:"GTQ"`
	PaymentID      *uint               `json:"payment_id,omitempty"`
	PaymentStatus  string              `json:"payment_status,omitempty" example:"pending"`
	Notes          string              `json:"notes"`
	ResolvedAt     *time.Time          `json:"resolved_at,omitempty"`
	CreatedAt      time.Time           `json:"created_at"`
}

// Club DTOs
type ClubRequest struct {
	Name      string `json:"name" example:"FC Universitario" validate:"required"`
	ShortName string `json:"short_name" example:"FCU"`
	LogoURL   string `json:"logo_url"`
	Location  string `json:"location" example:"Zona 1"`
	FoundedIn int    `json:"founded_in" example:"1998"`
	ManagerID uint   `json:"manager_id" example:"1"`
}

type ClubResponse struct {
	ID        uint           `json:"id" example:"1"`
	Name      string         `json:"name" example:"FC Universitario"`
	ShortName string         `json:"short_name" example:"FCU"`
	LogoURL   string         `json:"logo_url"`
	Location  string         `json:"location"`
	FoundedIn int            `json:"founded_in"`
	ManagerID uint           `json:"manager_id"`
	Manager   *UserResponse  `json:"manager,omitempty"`
	Teams     []TeamResponse `json:"teams,omitempty"`
	TeamCount int            `json:"team_count"`
	CreatedAt time.Time      `json:"created_at"`
}

// Team DTOs
type TeamRequest struct {
	Name         string `json:"name" example:"FC Universitario Primera"`
	Division     string `json:"division" example:"Primera"`
	ClubID       *uint  `json:"club_id,omitempty" example:"1"`
	TournamentID *uint  `json:"tournament_id,omitempty" example:"1"`
	ManagerID    uint   `json:"manager_id" example:"1"`
}

type TeamResponse struct {
	ID           uint                  `json:"id" example:"1"`
	Name         string                `json:"name" example:"FC Universitario Primera"`
	Division     string                `json:"division" example:"Primera"`
	ClubID       *uint                 `json:"club_id,omitempty"`
	Club         *SimpleRelation       `json:"club,omitempty"`
	ManagerID    uint                  `json:"manager_id" example:"1"`
	TournamentID *uint                 `json:"tournament_id,omitempty" example:"1"`
	Manager      *UserResponse         `json:"manager,omitempty"`
	Tournament   SimpleRelation        `json:"tournament,omitempty"`
	Roster       []RosterEntryResponse `json:"roster"`
	PlayerCount  int                   `json:"player_count"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

// Player DTOs — a player is a person, independent of any squad.
type PlayerRequest struct {
	Name      string     `json:"name" example:"Cristiano Ronaldo" validate:"required"`
	Document  string     `json:"document" example:"1234567890101"`
	BirthDate *time.Time `json:"birth_date" example:"1998-03-14T00:00:00Z"`
	Position  string     `json:"position" example:"forward"`
	PhotoURL  string     `json:"photo_url"`
	Phone     string     `json:"phone"`
}

type PlayerResponse struct {
	ID        uint       `json:"id" example:"1"`
	Name      string     `json:"name" example:"Cristiano Ronaldo"`
	Document  string     `json:"document" example:"1234567890101"`
	BirthDate *time.Time `json:"birth_date"`
	Age       int        `json:"age" example:"27"`
	Position  string     `json:"position" example:"forward"`
	PhotoURL  string     `json:"photo_url"`
	Phone     string     `json:"phone"`
	CreatedAt time.Time  `json:"created_at"`
}

// RosterEntryRequest registers a player on a squad. Pass player_id for someone
// already in the system, or the person's details to create and register them in
// one call — the document is what decides whether they already exist.
type RosterEntryRequest struct {
	PlayerID  uint       `json:"player_id,omitempty" example:"1"`
	Name      string     `json:"name" example:"Cristiano Ronaldo"`
	Document  string     `json:"document" example:"1234567890101"`
	BirthDate *time.Time `json:"birth_date"`
	Phone     string     `json:"phone"`

	Number    int    `json:"number" example:"7" validate:"required"`
	Position  string `json:"position" example:"forward"`
	IsCaptain bool   `json:"is_captain" example:"false"`
	// Reason justifies the registration when a squad rule needs an organizer's
	// authorisation. Ignored when nothing needs authorising.
	Reason string `json:"reason" example:"Es el único portero disponible"`
}

type RosterEntryResponse struct {
	ID        uint           `json:"id"`
	TeamID    uint           `json:"team_id"`
	TeamName  string         `json:"team_name" example:"Deportivo Central"`
	Division  string         `json:"division" example:"Primera"`
	PlayerID  uint           `json:"player_id"`
	Player    PlayerResponse `json:"player"`
	Number    int            `json:"number" example:"7"`
	Position  string         `json:"position" example:"forward"`
	IsCaptain bool           `json:"is_captain"`
	Active    bool           `json:"active"`
	Suspended bool           `json:"suspended"`
	// Eligible is false while an authorisation is pending or its fee unpaid. The
	// player is on the list but cannot be fielded.
	Eligible bool `json:"eligible"`
	// WaiverStatus is set when the entry needed an authorisation, so the squad
	// screen can explain why someone cannot play yet.
	WaiverStatus string `json:"waiver_status,omitempty" example:"pending"`
	WaiverRule   string `json:"waiver_rule,omitempty" example:"other_active_tournament"`
}

// PaymentSummaryResponse totals a filtered set of payments. It is computed over
// every matching row, so it stays correct while the table pages.
type PaymentSummaryResponse struct {
	Approved float64 `json:"approved" example:"1500"`
	Pending  float64 `json:"pending" example:"300"`
	Rejected float64 `json:"rejected" example:"50"`
	Count    int64   `json:"count" example:"24"`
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

	// A shootout is recorded apart from the score so it decides who advances
	// without polluting goals for and against in the standings.
	WentToExtraTime *bool `json:"went_to_extra_time"`
	WentToPenalties *bool `json:"went_to_penalties"`
	HomePenalties   *int  `json:"home_penalties" example:"4"`
	AwayPenalties   *int  `json:"away_penalties" example:"3"`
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

	WentToExtraTime bool `json:"went_to_extra_time"`
	WentToPenalties bool `json:"went_to_penalties"`
	HomePenalties   int  `json:"home_penalties" example:"4"`
	AwayPenalties   int  `json:"away_penalties" example:"3"`

	CreatedAt time.Time `json:"created_at"`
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

// Player Stats DTOs — the player leaderboard for a tournament.
type PlayerStatsResponse struct {
	Rank         int    `json:"rank"`
	PlayerID     uint   `json:"player_id"`
	PlayerName   string `json:"player_name"`
	PlayerNumber int    `json:"player_number"`
	Position     string `json:"position"`
	TeamID       uint   `json:"team_id"`
	TeamName     string `json:"team_name"`

	MatchesPlayed int `json:"matches_played"`
	Goals         int `json:"goals"`
	PenaltyGoals  int `json:"penalty_goals"`
	OwnGoals      int `json:"own_goals"`
	Assists       int `json:"assists"`
	Yellows       int `json:"yellows"`
	Reds          int `json:"reds"`
	Fouls         int `json:"fouls"`

	/// GoalsPerMatch is rounded to two decimals for display.
	GoalsPerMatch float64 `json:"goals_per_match"`
	Suspended     bool    `json:"suspended"`
}

// PlayerProfileResponse is one player's card: who they are, where they play and
// what they have done in each tournament.
type PlayerProfileResponse struct {
	Player  PlayerResponse        `json:"player"`
	Squads  []RosterEntryResponse `json:"squads"`
	Records []PlayerStatsResponse `json:"records"`
	Totals  PlayerStatsResponse   `json:"totals"`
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
