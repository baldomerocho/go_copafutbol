package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleAdmin   UserRole = "admin"
	RoleStaff   UserRole = "staff"
	RoleManager UserRole = "manager"
)

type User struct {
	gorm.Model
	Name     string   `json:"name" example:"John Doe"`
	Email    string   `gorm:"uniqueIndex" json:"email" example:"john@example.com"`
	Password string   `json:"-"`
	Role     UserRole `gorm:"default:manager" json:"role" example:"manager"`
}

type TournamentType string

const (
	TypeLeague   TournamentType = "league"
	TypeKnockout TournamentType = "knockout"
	TypeHybrid   TournamentType = "hybrid"
)

type TournamentStatus string

const (
	TournamentDraft     TournamentStatus = "draft"
	TournamentUpcoming  TournamentStatus = "upcoming"
	TournamentOngoing   TournamentStatus = "ongoing"
	TournamentCompleted TournamentStatus = "completed"
	TournamentCanceled  TournamentStatus = "canceled"
)

// Tiebreaker names accepted in Tournament.Tiebreakers, applied in the order given.
const (
	TiebreakGoalDifference = "goal_difference"
	TiebreakGoalsFor       = "goals_for"
	TiebreakGoalsAgainst   = "goals_against"
	TiebreakWins           = "wins"
	TiebreakHeadToHead     = "head_to_head"
	TiebreakFairPlay       = "fair_play"
	TiebreakName           = "name"
)

// DefaultTiebreakers is applied when a tournament does not define its own order.
var DefaultTiebreakers = []string{TiebreakGoalDifference, TiebreakGoalsFor, TiebreakHeadToHead, TiebreakFairPlay}

// Tournament is the single parameterizable competition entity: a league, a cup or
// a hybrid group-stage-plus-knockout. Every rule that changes between competitions
// — points awarded, tiebreakers, card thresholds, scheduling cadence — lives here
// rather than being hardcoded, so one deployment can run several formats at once.
type Tournament struct {
	gorm.Model
	Name        string `json:"name" example:"Summer Cup 2026"`
	Season      string `json:"season" example:"2026"`
	Description string `json:"description" example:"The annual summer football tournament"`
	Location    string `json:"location" example:"Madrid Sports Complex"`
	LogoURL     string `json:"logo_url" example:"https://example.com/cup.png"`

	StartDate time.Time        `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate   time.Time        `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status    TournamentStatus `gorm:"default:draft" json:"status" example:"upcoming"`
	Type      TournamentType   `gorm:"default:league" json:"type" example:"league"`

	// --- Format ---
	DoubleRound     bool `json:"double_round" gorm:"default:false" example:"false"` // home and away in the group/league stage
	AdvancingCount  int  `json:"advancing_count" gorm:"default:2" example:"2"`      // teams per group that advance
	KnockoutLegs    int  `json:"knockout_legs" gorm:"default:1" example:"1"`        // 1 = single match, 2 = two legs
	ThirdPlaceMatch bool `json:"third_place_match" gorm:"default:false" example:"false"`

	// --- Scoring ---
	PointsWin  int `json:"points_win" gorm:"default:3" example:"3"`
	PointsDraw int `json:"points_draw" gorm:"default:1" example:"1"`
	PointsLoss int `json:"points_loss" gorm:"default:0" example:"0"`

	// Tiebreakers is an ordered, comma-separated list of tiebreaker names applied
	// after points. Empty falls back to DefaultTiebreakers.
	Tiebreakers string `json:"tiebreakers" gorm:"default:'goal_difference,goals_for,head_to_head,fair_play'" example:"goal_difference,goals_for"`

	// --- Discipline ---
	FairPlayEnabled       bool `gorm:"default:true" json:"fair_play_enabled" example:"true"`
	FairPlayYellowPenalty int  `json:"fair_play_yellow_penalty" gorm:"default:1" example:"1"`
	FairPlayRedPenalty    int  `json:"fair_play_red_penalty" gorm:"default:3" example:"3"`
	YellowCardThreshold   int  `json:"yellow_card_threshold" gorm:"default:3" example:"3"` // yellows that trigger a suspension
	YellowSuspensionGames int  `json:"yellow_suspension_games" gorm:"default:1" example:"1"`
	RedSuspensionGames    int  `json:"red_suspension_games" gorm:"default:1" example:"1"`

	// --- Squads ---
	MinPlayersPerTeam int `json:"min_players_per_team" gorm:"default:7" example:"7"`
	MaxPlayersPerTeam int `json:"max_players_per_team" gorm:"default:25" example:"25"`

	// --- Scheduling ---
	SchedulingDay        int `json:"scheduling_day" gorm:"default:0" example:"0"` // 0=Sunday, 1=Monday...
	SchedulingStartHour  int `json:"scheduling_start_hour" gorm:"default:9" example:"9"`
	MatchDurationMinutes int `json:"match_duration_minutes" gorm:"default:90" example:"90"`
	SlotIntervalMinutes  int `json:"slot_interval_minutes" gorm:"default:120" example:"120"` // spacing between consecutive slots on one field
	DaysBetweenRounds    int `json:"days_between_rounds" gorm:"default:7" example:"7"`

	// --- Registration and money ---
	RegistrationOpen bool                   `json:"registration_open" gorm:"default:true" example:"true"`
	EnrollmentPrice  float64                `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                    `json:"max_teams" example:"16"`
	AllowLatePayment bool                   `json:"allow_late_payment" example:"true"`
	PaymentDeadline  *time.Time             `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	ExtraPrices      []TournamentExtraPrice `json:"extra_prices"`

	Teams  []Team            `json:"teams"`
	Groups []TournamentGroup `json:"groups"`
}

// TiebreakerList returns the configured tiebreakers, falling back to the default
// order when the tournament leaves the field empty.
func (t Tournament) TiebreakerList() []string {
	if strings.TrimSpace(t.Tiebreakers) == "" {
		return DefaultTiebreakers
	}
	parts := strings.Split(t.Tiebreakers, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return DefaultTiebreakers
	}
	return out
}

// PointsFor returns the points awarded for a result under this tournament's rules.
func (t Tournament) PointsFor(goalsFor, goalsAgainst int) int {
	switch {
	case goalsFor > goalsAgainst:
		return t.PointsWin
	case goalsFor == goalsAgainst:
		return t.PointsDraw
	default:
		return t.PointsLoss
	}
}

// MatchDuration returns how long a match occupies its field, defaulting to 90
// minutes for tournaments created before the field existed.
func (t Tournament) MatchDuration() time.Duration {
	if t.MatchDurationMinutes <= 0 {
		return 90 * time.Minute
	}
	return time.Duration(t.MatchDurationMinutes) * time.Minute
}

type TournamentGroup struct {
	gorm.Model
	TournamentID uint   `json:"tournament_id"`
	Name         string `json:"name" example:"Group A"`
	Teams        []Team `gorm:"many2many:tournament_group_teams;"`
}

type Field struct {
	gorm.Model
	Name     string `json:"name" example:"Main Stadium"`
	Location string `json:"location" example:"North Wing"`
	Capacity int    `json:"capacity" example:"500"`
}

type Suspension struct {
	gorm.Model
	PlayerID      uint       `json:"player_id"`
	Player        Player     `json:"player"`
	MatchEventID  uint       `json:"match_event_id"` // The event that triggered the suspension
	TournamentID  uint       `json:"tournament_id"`
	Reason        string     `json:"reason" example:"Red Card"`
	MatchesCount  int        `json:"matches_count" example:"1"` // Number of matches to miss
	MatchesServed int        `json:"matches_served" gorm:"default:0"`
	IsActive      bool       `json:"is_active" gorm:"default:true"`
	EndDate       *time.Time `json:"end_date"` // Optional date-based suspension
}

type AuditLog struct {
	gorm.Model
	UserID    uint      `json:"user_id"`
	User      User      `json:"user"`
	Action    string    `json:"action" example:"UPDATE_MATCH"`
	Entity    string    `json:"entity" example:"Match"`
	EntityID  uint      `json:"entity_id"`
	OldValue  string    `gorm:"type:text" json:"old_value"`
	NewValue  string    `gorm:"type:text" json:"new_value"`
	Timestamp time.Time `json:"timestamp"`
}

type TournamentExtraPrice struct {
	gorm.Model
	TournamentID uint    `json:"tournament_id" example:"1"`
	Name         string  `json:"name" example:"Uniform Fee"`
	Amount       float64 `json:"amount" example:"25.50"`
}

type Team struct {
	gorm.Model
	Name         string      `json:"name" example:"Real Madrid CF"`
	ManagerID    uint        `json:"manager_id" example:"1"`
	Manager      User        `gorm:"foreignKey:ManagerID" json:"manager"`
	TournamentID *uint       `json:"tournament_id,omitempty" example:"1"`
	Tournament   *Tournament `json:"tournament,omitempty"`
	Players      []Player    `json:"players"`
}

type Player struct {
	gorm.Model
	Name   string `json:"name" example:"Cristiano Ronaldo"`
	TeamID uint   `json:"team_id" example:"1"`
	Number int    `json:"number" example:"7"`
}

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentRejected PaymentStatus = "rejected"
	PaymentNotFound PaymentStatus = "notFound"
	PaymentFailed   PaymentStatus = "failed"
	PaymentApproved PaymentStatus = "approved"
	PaymentRefunded PaymentStatus = "refunded"
)

type PaymentType string

const (
	PaymentTypeEnrollment PaymentType = "enrollment"
	PaymentTypeExtra      PaymentType = "extra"
	PaymentTypeFine       PaymentType = "fine"
)

type Payment struct {
	gorm.Model
	ManagerID    uint          `json:"manager_id" example:"1"`
	TeamID       uint          `json:"team_id" example:"1"`
	Team         Team          `json:"team"`
	TournamentID uint          `json:"tournament_id" example:"1"`
	Tournament   Tournament    `json:"tournament"`
	MatchEventID *uint         `json:"match_event_id,omitempty"`
	Amount       float64       `json:"amount" example:"150.0"`
	ExternalID   string        `json:"external_id" example:"PAY-123456"` // Reference ID from payment gateway
	Status       PaymentStatus `gorm:"default:pending" json:"status" example:"approved"`
	Type         PaymentType   `json:"type" example:"enrollment"`
}

type MatchStatus string

const (
	MatchScheduled   MatchStatus = "scheduled"
	MatchLive        MatchStatus = "live"
	MatchFinished    MatchStatus = "finished"
	MatchCanceled    MatchStatus = "canceled"
	MatchRescheduled MatchStatus = "rescheduled"
)

type MatchStage string

const (
	StageGroup      MatchStage = "group"
	StageRoundOf32  MatchStage = "round-of-32"
	StageRoundOf16  MatchStage = "round-of-16"
	StageQuarter    MatchStage = "quarter-final"
	StageSemi       MatchStage = "semi-final"
	StageThirdPlace MatchStage = "third-place"
	StageFinal      MatchStage = "final"
)

// KnockoutStageFor returns the stage that hosts the given number of teams.
func KnockoutStageFor(teamCount int) MatchStage {
	switch {
	case teamCount <= 2:
		return StageFinal
	case teamCount <= 4:
		return StageSemi
	case teamCount <= 8:
		return StageQuarter
	case teamCount <= 16:
		return StageRoundOf16
	default:
		return StageRoundOf32
	}
}

// NextKnockoutStage returns the stage that follows the given one.
func NextKnockoutStage(stage MatchStage) MatchStage {
	switch stage {
	case StageRoundOf32:
		return StageRoundOf16
	case StageRoundOf16:
		return StageQuarter
	case StageQuarter:
		return StageSemi
	case StageSemi:
		return StageFinal
	default:
		return StageFinal
	}
}

// KnockoutStageOrder ranks stages from earliest to latest for bracket display.
var KnockoutStageOrder = []MatchStage{
	StageRoundOf32, StageRoundOf16, StageQuarter, StageSemi, StageThirdPlace, StageFinal,
}

type Match struct {
	gorm.Model
	TournamentID       uint             `json:"tournament_id" example:"1"`
	Tournament         *Tournament      `json:"tournament,omitempty"`
	GroupID            *uint            `json:"group_id,omitempty" example:"1"` // Optional: for group stage
	Group              *TournamentGroup `json:"group,omitempty"`
	Stage              MatchStage       `gorm:"default:group" json:"stage" example:"group"`
	Round              int              `gorm:"default:0" json:"round" example:"1"` // matchday within the stage
	FieldID            *uint            `json:"field_id" example:"1"`
	Field              *Field           `json:"field,omitempty"`
	HomeTeamID         uint             `json:"home_team_id" example:"1"`
	HomeTeam           *Team            `json:"home_team,omitempty" gorm:"foreignKey:HomeTeamID"`
	AwayTeamID         uint             `json:"away_team_id" example:"2"`
	AwayTeam           *Team            `json:"away_team,omitempty" gorm:"foreignKey:AwayTeamID"`
	EstimatedStartTime time.Time        `json:"estimated_start_time" example:"2026-06-01T15:00:00Z"`
	ActualStartTime    *time.Time       `json:"actual_start_time" example:"2026-06-01T15:05:00Z"`
	ExtraMinutes       int              `json:"extra_minutes" example:"0"`
	Status             MatchStatus      `json:"status" example:"scheduled"`
	HomeScore          int              `json:"home_score" example:"0"`
	AwayScore          int              `json:"away_score" example:"0"`
	Events             []MatchEvent     `json:"events"`
	Lineups            []MatchLineup    `json:"lineups"`
}

type MatchEventType string

const (
	EventGoal       MatchEventType = "goal"
	EventYellowCard MatchEventType = "yellow_card"
	EventRedCard    MatchEventType = "red_card"
	EventFoul       MatchEventType = "foul"
	EventFine       MatchEventType = "fine"
)

type MatchEvent struct {
	gorm.Model
	MatchID     uint           `json:"match_id" example:"1"`
	TeamID      uint           `json:"team_id" example:"1"`
	PlayerID    *uint          `json:"player_id" example:"1"`
	Type        MatchEventType `json:"type" example:"goal"`
	Minute      int            `json:"minute" example:"45"`
	Description string         `json:"description" example:"Goal scored by player 10"`
	FineAmount  float64        `json:"fine_amount" example:"50.0"`
	IsPaid      bool           `json:"is_paid" gorm:"default:false"`
}

type MatchLineup struct {
	gorm.Model
	MatchID  uint   `gorm:"uniqueIndex:idx_match_player" json:"match_id" example:"1"`
	TeamID   uint   `json:"team_id" example:"1"`
	PlayerID uint   `gorm:"uniqueIndex:idx_match_player" json:"player_id" example:"1"`
	Position string `json:"position" example:"Portero"`
	Starter  bool   `gorm:"default:true" json:"starter" example:"true"`
}

type NotificationLog struct {
	gorm.Model
	UserID   uint   `json:"user_id"`
	User     User   `json:"user"`
	Message  string `json:"message"`
	Provider string `json:"provider" example:"logger"` // logger, email, whatsapp, push
	Status   string `json:"status" example:"sent"`     // sent, failed
	Metadata string `gorm:"type:text" json:"metadata"` // JSON for additional info
}

type Setting struct {
	gorm.Model
	Key      string `gorm:"uniqueIndex;not null" json:"key" example:"app"`
	Metadata string `gorm:"type:text" json:"metadata"` // JSON string
}
