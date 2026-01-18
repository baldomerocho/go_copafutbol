package db

import (
	"log"

	"github.com/baldomerocho/copafutbol/internal/models"
)

func Seed() {
	// Seed App Settings
	var appSetting models.Setting
	DB.Where("key = ?", "app").First(&appSetting)
	if appSetting.ID == 0 {
		log.Println("Seeding default app settings...")
		DB.Create(&models.Setting{
			Key: "app",
			Metadata: `{
				"platform_name": "Copafutbol",
				"logo_url": "https://example.com/logo.png",
				"currency_symbol": "$",
				"primary_color": "#1e40af"
			}`,
		})
	}

	// Seed Notification Provider Placeholders
	providers := []string{"whatsapp", "smtp", "sendgrid", "mailgun", "onesignal"}
	for _, key := range providers {
		var s models.Setting
		DB.Where("key = ?", key).First(&s)
		if s.ID == 0 {
			log.Printf("Seeding default %s settings...", key)
			DB.Create(&models.Setting{
				Key:      key,
				Metadata: "{}",
			})
		}
	}
}
