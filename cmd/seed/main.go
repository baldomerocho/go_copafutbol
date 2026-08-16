// Command seed manages development data: it can reset the domain tables, load a
// complete example championship, and create or reset an administrator account.
//
//	go run ./cmd/seed -admin                     # ensure an admin account exists
//	go run ./cmd/seed -demo                      # load the example championship
//	go run ./cmd/seed -reset -demo -force        # wipe everything and reload
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/baldomerocho/copafutbol/internal/config"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/seeder"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	var (
		reset    = flag.Bool("reset", false, "delete every tournament, team, match and payment before seeding")
		demo     = flag.Bool("demo", false, "load the example championship")
		admin    = flag.Bool("admin", false, "create or reset the administrator account")
		force    = flag.Bool("force", false, "confirm a destructive reset")
		email    = flag.String("email", "", "administrator email (defaults to SEED_ADMIN_EMAIL)")
		password = flag.String("password", "", "administrator password (defaults to SEED_ADMIN_PASSWORD)")
	)
	flag.Parse()

	if !*reset && !*demo && !*admin {
		flag.Usage()
		os.Exit(1)
	}

	config.LoadConfig()
	db.InitDB()

	if *reset {
		if !*force {
			log.Fatal("Refusing to reset without -force. This deletes every tournament, team, match and payment.")
		}
		resetDomain()
	}

	db.Seed()

	if *admin {
		ensureAdmin(*email, *password)
	}

	if *demo {
		// RunDemo is gated on SEED_DEMO; asking for it on the command line is consent enough.
		config.AppConfig.SeedDemo = true
		seeder.RunDemo()
	}

	log.Println("Done.")
}

// resetDomain clears competition data while leaving platform settings in place.
// Users survive too, so you do not lose the accounts you log in with.
func resetDomain() {
	log.Println("Resetting domain tables...")

	// Ordered child-first so foreign keys never block a delete: rosters before the
	// people and squads they point at, squads before their clubs and tournaments.
	statements := []string{
		"DELETE FROM tournament_group_teams",
		"DELETE FROM match_events",
		"DELETE FROM match_lineups",
		"DELETE FROM suspensions",
		"DELETE FROM payments",
		"DELETE FROM matches",
		// Venues are competition setup, not configuration: leaving them behind meant
		// a reseeded demo kept whatever fields the previous run had left lying
		// around, and ensureFields() reuses them rather than creating its own.
		"DELETE FROM fields",
		"DELETE FROM tournament_groups",
		"DELETE FROM tournament_extra_prices",
		"DELETE FROM tournament_fees",
		"DELETE FROM registration_waivers",
		"DELETE FROM team_players",
		"DELETE FROM club_players",
		"DELETE FROM players",
		"DELETE FROM teams",
		"DELETE FROM clubs",
		"DELETE FROM tournaments",
		"DELETE FROM notification_logs",
		"DELETE FROM audit_logs",
	}

	for _, statement := range statements {
		if err := db.DB.Exec(statement).Error; err != nil {
			log.Printf("  %s: %v", statement, err)
		}
	}
	log.Println("Domain tables cleared.")
}

func ensureAdmin(email, password string) {
	if email == "" {
		email = config.AppConfig.SeedAdminEmail
	}
	if password == "" {
		password = config.AppConfig.SeedAdminPassword
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Could not hash the password: %v", err)
	}

	var user models.User
	if err := db.DB.Where("email = ?", email).First(&user).Error; err == nil {
		user.Password = string(hashed)
		user.Role = models.RoleAdmin
		db.DB.Save(&user)
		fmt.Printf("Administrator updated: %s / %s\n", email, password)
		return
	}

	user = models.User{
		Name:     "Administrador",
		Email:    email,
		Password: string(hashed),
		Role:     models.RoleAdmin,
	}
	if err := db.DB.Create(&user).Error; err != nil {
		log.Fatalf("Could not create the administrator: %v", err)
	}
	fmt.Printf("Administrator created: %s / %s\n", email, password)
}
