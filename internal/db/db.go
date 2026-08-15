package db

import (
	"fmt"
	"log"

	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	c := config.AppConfig
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		c.DBHost, c.DBUser, c.DBPass, c.DBName, c.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	DB = db

	// AutoMigrate
	err = DB.AutoMigrate(
		&models.User{},
		&models.Tournament{},
		&models.TournamentFee{},
		&models.ClubPlayer{},
		&models.RegistrationWaiver{},
		&models.Club{},
		&models.Team{},
		&models.Player{},
		&models.TeamPlayer{},
		&models.Payment{},
		&models.Match{},
		&models.MatchEvent{},
		&models.MatchLineup{},
		&models.TournamentGroup{},
		&models.AuditLog{},
		&models.Field{},
		&models.Suspension{},
		&models.NotificationLog{},
		&models.Setting{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database connection established and migrated")
}
