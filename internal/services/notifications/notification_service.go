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
	Configure(metadata string) error
}

// LoggerProvider is a simple provider for debugging
type LoggerProvider struct{}

func (p *LoggerProvider) GetName() string { return "logger" }
func (p *LoggerProvider) Send(userID uint, message string) error {
	log.Printf("[NOTIFICATION-LOGGER] Sending to User %d: %s", userID, message)
	return nil
}
func (p *LoggerProvider) Configure(metadata string) error { return nil }

type WhatsAppProvider struct {
	Config map[string]interface{}
}

func (p *WhatsAppProvider) GetName() string { return "whatsapp" }
func (p *WhatsAppProvider) Send(userID uint, message string) error {
	// Logic to send via WhatsApp using p.Config
	log.Printf("[NOTIFICATION-WHATSAPP] Sending to User %d: %s", userID, message)
	return nil
}
func (p *WhatsAppProvider) Configure(metadata string) error {
	// Unmarshal JSON metadata into p.Config
	return nil
}

// NotificationService manages multiple providers
type NotificationService struct {
	providers []NotificationProvider
}

func NewNotificationService() *NotificationService {
	s := &NotificationService{}

	// Register available providers
	availableProviders := []NotificationProvider{
		&LoggerProvider{},
		&WhatsAppProvider{},
	}

	for _, p := range availableProviders {
		var setting models.Setting
		db.DB.Where("key = ?", p.GetName()).First(&setting)

		// Only enable if configured (not empty string or empty JSON object in metadata, or by preference)
		if setting.ID != 0 && setting.Metadata != "{}" && setting.Metadata != "" {
			if err := p.Configure(setting.Metadata); err == nil {
				s.providers = append(s.providers, p)
			}
		} else if p.GetName() == "logger" {
			s.providers = append(s.providers, p) // Always include logger
		}
	}

	return s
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
