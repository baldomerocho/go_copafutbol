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

// Auth DTOs
type LoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// Tournament DTOs
type TournamentRequest struct {
	Name             string                        `json:"name" example:"Summer Cup 2026" validate:"required"`
	Description      string                        `json:"description" example:"The annual summer football tournament"`
	Location         string                        `json:"location" example:"Madrid Sports Complex"`
	StartDate        time.Time                     `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate          time.Time                     `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status           string                        `json:"status" example:"upcoming"`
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
	ID               uint                           `json:"id" example:"1"`
	Name             string                         `json:"name" example:"Summer Cup 2026"`
	Description      string                         `json:"description" example:"The annual summer football tournament"`
	Location         string                         `json:"location" example:"Madrid Sports Complex"`
	StartDate        time.Time                      `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate          time.Time                      `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status           string                         `json:"status" example:"upcoming"`
	EnrollmentPrice  float64                        `json:"enrollment_price" example:"150.00"`
	MaxTeams         int                            `json:"max_teams" example:"16"`
	AllowLatePayment bool                           `json:"allow_late_payment"`
	PaymentDeadline  *time.Time                     `json:"payment_deadline"`
	ExtraPrices      []TournamentExtraPriceResponse `json:"extra_prices"`
	CreatedAt        time.Time                      `json:"created_at"`
}

type TournamentExtraPriceResponse struct {
	ID     uint    `json:"id" example:"1"`
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"25.50"`
}

// Team DTOs
type TeamRequest struct {
	Name string `json:"name" example:"Real Madrid CF" validate:"required"`
}

type TeamResponse struct {
	ID           uint          `json:"id" example:"1"`
	Name         string        `json:"name" example:"Real Madrid CF"`
	ManagerID    uint          `json:"manager_id" example:"1"`
	TournamentID *uint         `json:"tournament_id,omitempty" example:"1"`
	Manager      *UserResponse `json:"manager,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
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
	CreatedAt    time.Time            `json:"created_at"`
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
