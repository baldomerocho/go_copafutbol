package db

import (
	"log"

	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// Seed brings a fresh database up to a usable state: platform settings, the
// Spanish catalogs the frontend renders, and a bootstrap administrator. It is
// idempotent — every step checks before it writes — except for `catalogs`, which
// is rewritten on every boot so new enum values reach the UI without a migration.
//
// The demo championship lives in internal/seeder, which depends on this package;
// main.go runs it after this one.
func Seed() {
	Backfill()
	seedAppSettings()
	seedNotificationProviders()
	seedCatalogs()
	seedAdminUser()
}

func seedAppSettings() {
	var setting models.Setting
	DB.Where("key = ?", "app").First(&setting)
	if setting.ID != 0 {
		return
	}

	log.Println("Seeding default app settings...")
	DB.Create(&models.Setting{
		Key: "app",
		Metadata: `{
			"platform_name": "Copa Fútbol",
			"logo_url": "",
			"currency_symbol": "$",
			"primary_color": "#1d6a47",
			"contact_email": "",
			"contact_phone": ""
		}`,
	})
}

func seedNotificationProviders() {
	for _, key := range []string{"whatsapp", "smtp", "sendgrid", "mailgun", "onesignal"} {
		var setting models.Setting
		DB.Where("key = ?", key).First(&setting)
		if setting.ID == 0 {
			log.Printf("Seeding default %s settings...", key)
			DB.Create(&models.Setting{Key: key, Metadata: "{}"})
		}
	}
}

// seedAdminUser creates the first administrator so a fresh deployment can be
// logged into. Self-registration only ever produces managers.
func seedAdminUser() {
	var adminCount int64
	DB.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&adminCount)
	if adminCount > 0 {
		return
	}

	email := config.AppConfig.SeedAdminEmail
	password := config.AppConfig.SeedAdminPassword
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Could not seed the administrator: %v", err)
		return
	}

	admin := models.User{
		Name:     "Administrador",
		Email:    email,
		Password: string(hashed),
		Role:     models.RoleAdmin,
	}
	if err := DB.Create(&admin).Error; err != nil {
		log.Printf("Could not seed the administrator: %v", err)
		return
	}
	log.Printf("Bootstrap administrator created: %s / %s — change this password.", email, password)
}

// catalogsJSON is the source of truth for the Spanish labels the frontend renders.
// Adding an enum constant in the models package means adding it here too.
const catalogsJSON = `{
	"payment_statuses": [
		{"id": "pending", "name": "Pendiente"},
		{"id": "approved", "name": "Aprobado"},
		{"id": "rejected", "name": "Rechazado"},
		{"id": "failed", "name": "Fallido"},
		{"id": "notFound", "name": "No encontrado"},
		{"id": "refunded", "name": "Reembolsado"}
	],
	"payment_types": [
		{"id": "enrollment", "name": "Inscripción"},
		{"id": "extra", "name": "Extra"},
		{"id": "fine", "name": "Multa"}
	],
	"match_statuses": [
		{"id": "scheduled", "name": "Programado"},
		{"id": "live", "name": "En vivo"},
		{"id": "finished", "name": "Finalizado"},
		{"id": "rescheduled", "name": "Reprogramado"},
		{"id": "canceled", "name": "Cancelado"}
	],
	"match_stages": [
		{"id": "group", "name": "Fase de grupos"},
		{"id": "round-of-32", "name": "Dieciseisavos"},
		{"id": "round-of-16", "name": "Octavos de final"},
		{"id": "quarter-final", "name": "Cuartos de final"},
		{"id": "semi-final", "name": "Semifinal"},
		{"id": "third-place", "name": "Tercer lugar"},
		{"id": "final", "name": "Final"}
	],
	"match_event_types": [
		{"id": "goal", "name": "Gol"},
		{"id": "penalty_goal", "name": "Gol de penal"},
		{"id": "own_goal", "name": "Autogol"},
		{"id": "assist", "name": "Asistencia"},
		{"id": "yellow_card", "name": "Tarjeta amarilla"},
		{"id": "red_card", "name": "Tarjeta roja"},
		{"id": "foul", "name": "Falta"},
		{"id": "fine", "name": "Multa/Sanción"}
	],
	"knockout_tiebreaks": [
		{"id": "away_goals", "name": "Goles de visitante"},
		{"id": "extra_time", "name": "Tiempo extra"},
		{"id": "penalties", "name": "Penales"},
		{"id": "fair_play", "name": "Fair play"},
		{"id": "higher_seed", "name": "Mejor posición de grupo"}
	],
	"team_divisions": [
		{"id": "Primera", "name": "Primera"},
		{"id": "Reserva", "name": "Reserva"},
		{"id": "Sub-20", "name": "Sub-20"},
		{"id": "Sub-17", "name": "Sub-17"},
		{"id": "Sub-15", "name": "Sub-15"},
		{"id": "Femenino", "name": "Femenino"},
		{"id": "Veteranos", "name": "Veteranos"}
	],
	"tournament_types": [
		{"id": "league", "name": "Liga"},
		{"id": "knockout", "name": "Copa (eliminación directa)"},
		{"id": "hybrid", "name": "Grupos + eliminación"}
	],
	"tournament_statuses": [
		{"id": "draft", "name": "Borrador"},
		{"id": "upcoming", "name": "Próximo"},
		{"id": "ongoing", "name": "En curso"},
		{"id": "completed", "name": "Completado"},
		{"id": "canceled", "name": "Cancelado"}
	],
	"user_roles": [
		{"id": "admin", "name": "Administrador"},
		{"id": "staff", "name": "Staff/Operativo"},
		{"id": "manager", "name": "Delegado de equipo"}
	],
	"tiebreakers": [
		{"id": "goal_difference", "name": "Diferencia de goles"},
		{"id": "goals_for", "name": "Goles a favor"},
		{"id": "goals_against", "name": "Goles en contra"},
		{"id": "wins", "name": "Partidos ganados"},
		{"id": "head_to_head", "name": "Enfrentamiento directo"},
		{"id": "fair_play", "name": "Fair play"},
		{"id": "name", "name": "Orden alfabético"}
	],
	"lineup_positions": [
		{"id": "goalkeeper", "name": "Portero"},
		{"id": "defender", "name": "Defensa"},
		{"id": "midfielder", "name": "Centrocampista"},
		{"id": "forward", "name": "Delantero"},
		{"id": "substitute", "name": "Suplente"}
	],
	"player_positions": [
		{"id": "goalkeeper", "name": "Portero"},
		{"id": "defender", "name": "Defensa"},
		{"id": "midfielder", "name": "Centrocampista"},
		{"id": "forward", "name": "Delantero"}
	],
	"weekdays": [
		{"id": "0", "name": "Domingo"},
		{"id": "1", "name": "Lunes"},
		{"id": "2", "name": "Martes"},
		{"id": "3", "name": "Miércoles"},
		{"id": "4", "name": "Jueves"},
		{"id": "5", "name": "Viernes"},
		{"id": "6", "name": "Sábado"}
	]
}`

func seedCatalogs() {
	var setting models.Setting
	DB.Where("key = ?", "catalogs").First(&setting)

	if setting.ID == 0 {
		log.Println("Seeding status catalogs...")
		DB.Create(&models.Setting{Key: "catalogs", Metadata: catalogsJSON})
		return
	}

	if setting.Metadata != catalogsJSON {
		log.Println("Updating status catalogs...")
		setting.Metadata = catalogsJSON
		DB.Save(&setting)
	}
}
