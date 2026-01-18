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

	// Seed Status Catalogs
	catalogsJSON := `{
		"payment_statuses": [
			{"id": "pending", "name": "Pendiente"},
			{"id": "rejected", "name": "Rechazado"},
			{"id": "notFound", "name": "No Encontrado"},
			{"id": "failed", "name": "Fallido"},
			{"id": "approved", "name": "Aprobado"},
			{"id": "refunded", "name": "Reembolsado"}
		],
		"payment_types": [
			{"id": "enrollment", "name": "Inscripción"},
			{"id": "extra", "name": "Extra"},
			{"id": "fine", "name": "Multa"}
		],
		"match_statuses": [
			{"id": "scheduled", "name": "Programado"},
			{"id": "live", "name": "Cargado/En vivo"},
			{"id": "finished", "name": "Finalizado"}
		],
		"match_stages": [
			{"id": "group", "name": "Fase de Grupos"},
			{"id": "quarter-final", "name": "Cuartos de Final"},
			{"id": "semi-final", "name": "Semifinal"},
			{"id": "final", "name": "Final"}
		],
		"match_event_types": [
			{"id": "goal", "name": "Gol"},
			{"id": "yellow_card", "name": "Tarjeta Amarilla"},
			{"id": "red_card", "name": "Tarjeta Roja"},
			{"id": "foul", "name": "Falta"},
			{"id": "fine", "name": "Multa/Sanción"}
		],
		"tournament_types": [
			{"id": "league", "name": "Liga"},
			{"id": "knockout", "name": "Eliminación Directa"},
			{"id": "hybrid", "name": "Híbrido (Grupos + Eliminación)"}
		],
		"tournament_statuses": [
			{"id": "upcoming", "name": "Próximo"},
			{"id": "ongoing", "name": "En curso"},
			{"id": "completed", "name": "Completado"}
		],
		"user_roles": [
			{"id": "admin", "name": "Administrador"},
			{"id": "staff", "name": "Staff/Operativo"},
			{"id": "manager", "name": "Manager de Equipo"}
		]
	}`

	var catalogSetting models.Setting
	DB.Where("key = ?", "catalogs").First(&catalogSetting)
	if catalogSetting.ID == 0 {
		log.Println("Seeding status catalogs...")
		DB.Create(&models.Setting{
			Key:      "catalogs",
			Metadata: catalogsJSON,
		})
	} else {
		log.Println("Updating status catalogs...")
		catalogSetting.Metadata = catalogsJSON
		DB.Save(&catalogSetting)
	}
}
