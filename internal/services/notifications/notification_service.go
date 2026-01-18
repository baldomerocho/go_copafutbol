package notifications

import (
	"fmt"
	"log"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// NotificationProvider defines the interface for different notification backends
type NotificationProvider interface {
	GetName() string
	Send(userID uint, message string) error
}

// LoggerProvider is a simple provider for debugging
type LoggerProvider struct{}

func (p *LoggerProvider) GetName() string { return "logger" }
func (p *LoggerProvider) Send(userID uint, message string) error {
	log.Printf("[NOTIFICATION-LOGGER] Sending to User %d: %s", userID, message)
	return nil
}

// NotificationService manages multiple providers
type NotificationService struct {
	providers []NotificationProvider
}

func NewNotificationService() *NotificationService {
	// Initialize with logger by default
	return &NotificationService{
		providers: []NotificationProvider{&LoggerProvider{}},
	}
}

func (s *NotificationService) AddProvider(p NotificationProvider) {
	s.providers = append(s.providers, p)
}

func (s *NotificationService) Notify(userID uint, message string) {
	for _, p := range s.providers {
		err := p.Send(userID, message)

		status := "sent"
		if err != nil {
			status = "failed"
			log.Printf("Failed to send notification via %s: %v", p.GetName(), err)
		}

		// Log to DB
		notificationLog := models.NotificationLog{
			UserID:   userID,
			Message:  message,
			Provider: p.GetName(),
			Status:   status,
		}
		if err != nil {
			notificationLog.Metadata = fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}
		db.DB.Create(&notificationLog)
	}
}
