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

type Tournament struct {
	gorm.Model
	Name             string                 `json:"name" example:"Summer Cup 2026"`
	Description      string                 `json:"description" example:"The annual summer football tournament"`
	Location         string                 `json:"location" example:"Madrid Sports Complex"`
	StartDate        time.Time              `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate          time.Time              `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status           string                 `json:"status" example:"upcoming"` // upcoming, ongoing, completed
	EnrollmentPrice  float64                `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                    `json:"max_teams" example:"16"`
	AllowLatePayment bool                   `json:"allow_late_payment" example:"true"`
	PaymentDeadline  *time.Time             `json:"payment_deadline" example:"2026-05-15T00:00:00Z"`
	ExtraPrices      []TournamentExtraPrice `json:"extra_prices"`
	Teams            []Team                 `json:"teams"`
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
)

type Payment struct {
	gorm.Model
	ManagerID    uint          `json:"manager_id" example:"1"`
	TeamID       uint          `json:"team_id" example:"1"`
	TournamentID uint          `json:"tournament_id" example:"1"`
	Amount       float64       `json:"amount" example:"150.0"`
	ExternalID   string        `json:"external_id" example:"PAY-123456"` // Reference ID from payment gateway
	Status       PaymentStatus `gorm:"default:pending" json:"status" example:"approved"`
	Type         PaymentType   `json:"type" example:"enrollment"`
}

type Match struct {
	gorm.Model
	TournamentID uint      `json:"tournament_id" example:"1"`
	HomeTeamID   uint      `json:"home_team_id" example:"1"`
	AwayTeamID   uint      `json:"away_team_id" example:"2"`
	HomeTeam     Team      `gorm:"foreignKey:HomeTeamID" json:"home_team"`
	AwayTeam     Team      `gorm:"foreignKey:AwayTeamID" json:"away_team"`
	HomeScore    int       `json:"home_score" example:"2"`
	AwayScore    int       `json:"away_score" example:"1"`
	MatchDate    time.Time `json:"match_date" example:"2026-06-15T18:00:00Z"`
	Status       string    `json:"status" example:"scheduled"` // scheduled, finished
}
