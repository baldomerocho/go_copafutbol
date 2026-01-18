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
	Name     string   `json:"name"`
	Email    string   `gorm:"uniqueIndex" json:"email"`
	Password string   `json:"-"`
	Role     UserRole `gorm:"default:manager" json:"role"`
}

type Tournament struct {
	gorm.Model
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Status      string    `json:"status"` // e.g., upcoming, ongoing, completed
	Teams       []Team    `json:"teams"`
}

type Team struct {
	gorm.Model
	Name         string `json:"name"`
	TournamentID uint   `json:"tournament_id"`
	ManagerID    uint   `json:"manager_id"`
	Manager      User   `gorm:"foreignKey:ManagerID" json:"manager"`
}

type Match struct {
	gorm.Model
	TournamentID uint      `json:"tournament_id"`
	HomeTeamID   uint      `json:"home_team_id"`
	AwayTeamID   uint      `json:"away_team_id"`
	HomeTeam     Team      `gorm:"foreignKey:HomeTeamID" json:"home_team"`
	AwayTeam     Team      `gorm:"foreignKey:AwayTeamID" json:"away_team"`
	HomeScore    int       `json:"home_score"`
	AwayScore    int       `json:"away_score"`
	MatchDate    time.Time `json:"match_date"`
	Status       string    `json:"status"` // e.g., scheduled, finished
}
