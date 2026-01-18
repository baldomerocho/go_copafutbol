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
	Name            string                        `json:"name" example:"Summer Cup 2026" validate:"required"`
	Description     string                        `json:"description" example:"The annual summer football tournament"`
	Location        string                        `json:"location" example:"Madrid Sports Complex"`
	StartDate       time.Time                     `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate         time.Time                     `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status          string                        `json:"status" example:"upcoming"`
	EnrollmentPrice float64                       `json:"enrollment_price" example:"150.00"`
	ExtraPrices     []TournamentExtraPriceRequest `json:"extra_prices"`
}

type TournamentExtraPriceRequest struct {
	Name   string  `json:"name" example:"Uniform Fee"`
	Amount float64 `json:"amount" example:"25.50"`
}

type TournamentResponse struct {
	ID              uint                           `json:"id" example:"1"`
	Name            string                         `json:"name" example:"Summer Cup 2026"`
	Description     string                         `json:"description" example:"The annual summer football tournament"`
	Location        string                         `json:"location" example:"Madrid Sports Complex"`
	StartDate       time.Time                      `json:"start_date" example:"2026-06-01T00:00:00Z"`
	EndDate         time.Time                      `json:"end_date" example:"2026-06-30T00:00:00Z"`
	Status          string                         `json:"status" example:"upcoming"`
	EnrollmentPrice float64                        `json:"enrollment_price" example:"150.00"`
	ExtraPrices     []TournamentExtraPriceResponse `json:"extra_prices"`
	CreatedAt       time.Time                      `json:"created_at"`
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
