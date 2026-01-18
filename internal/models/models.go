package models

import (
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

type Tournament struct {
	gorm.Model
	Name                string                 `json:"name" example:"Summer Cup 2026"`
	Description         string                 `json:"description" example:"The annual summer football tournament"`
	Location            string                 `json:"location" example:"Madrid Sports Complex"`
	StartDate           time.Time              `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate             time.Time              `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status              string                 `json:"status" example:"upcoming"` // upcoming, ongoing, completed
	Type                TournamentType         `gorm:"default:league" json:"type" example:"league"`
	FairPlayEnabled     bool                   `gorm:"default:true" json:"fair_play_enabled" example:"true"`
	SchedulingDay       int                    `json:"scheduling_day" gorm:"default:0" example:"0"` // 0=Sunday, 1=Monday...
	SchedulingStartHour int                    `json:"scheduling_start_hour" gorm:"default:9" example:"9"`
	EnrollmentPrice     float64                `json:"enrollment_price" example:"150.00"`
	MaxTeams            int                    `json:"max_teams" example:"16"`
	AllowLatePayment    bool                   `json:"allow_late_payment" example:"true"`
	PaymentDeadline     *time.Time             `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	YellowCardThreshold int                    `json:"yellow_card_threshold" gorm:"default:3" example:"3"`
	AdvancingCount      int                    `json:"advancing_count" gorm:"default:2" example:"2"` // Teams per group that advance
	ExtraPrices         []TournamentExtraPrice `json:"extra_prices"`
	Teams               []Team                 `json:"teams"`
	Groups              []TournamentGroup      `json:"groups"`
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
	StageGroup   MatchStage = "group"
	StageQuarter MatchStage = "quarter-final"
	StageSemi    MatchStage = "semi-final"
	StageFinal   MatchStage = "final"
)

type Match struct {
	gorm.Model
	TournamentID       uint             `json:"tournament_id" example:"1"`
	Tournament         *Tournament      `json:"tournament,omitempty"`
	GroupID            *uint            `json:"group_id,omitempty" example:"1"` // Optional: for group stage
	Group              *TournamentGroup `json:"group,omitempty"`
	Stage              MatchStage       `gorm:"default:group" json:"stage" example:"group"`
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
	MatchID  uint   `json:"match_id" example:"1"`
	TeamID   uint   `json:"team_id" example:"1"`
	PlayerID uint   `json:"player_id" example:"1"`
	Position string `json:"position" example:"Goalkeeper"`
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
