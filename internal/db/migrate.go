package db

import (
	"log"

	"github.com/baldomerocho/copafutbol/internal/models"
)

// Backfill moves data that predates a model change into its new shape. Each step
// is idempotent and safe to run on every boot: they check for the work before
// doing it, so a database already in the new shape passes straight through.
func Backfill() {
	backfillClubs()
	backfillRosters()
	dropLegacyPlayerTeamConstraint()
	pruneOrphanRosterEntries()
	softDeleteAwareUniqueIndexes()
}

// softDeleteAwareUniqueIndexes rebuilds the unique indexes AutoMigrate creates so
// they only cover live rows.
//
// Everything here is soft-deleted, so a plain unique index keeps the value taken
// forever: delete a club and its name can never be reused, take a player off a
// squad and neither they nor their shirt number can ever come back. Postgres
// partial indexes are the fix, and GORM tags cannot express them.
func softDeleteAwareUniqueIndexes() {
	partial := []struct{ name, table, columns string }{
		{"idx_clubs_name", "clubs", "name"},
		{"idx_players_document", "players", "document"},
		{"idx_team_player", "team_players", "team_id, player_id"},
		{"idx_team_number", "team_players", "team_id, number"},
	}

	for _, index := range partial {
		DB.Exec("DROP INDEX IF EXISTS " + index.name)
		DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS " + index.name +
			" ON " + index.table + " (" + index.columns + ") WHERE deleted_at IS NULL")
	}
}

// pruneOrphanRosterEntries clears roster rows whose squad no longer exists. Team
// deletion used to take the players with it instead of the entries, which left the
// entries pointing nowhere and made disbanded squads surface as nameless rows on
// every affected player's card.
func pruneOrphanRosterEntries() {
	DB.Exec(`DELETE FROM team_players tp
	         WHERE NOT EXISTS (
	             SELECT 1 FROM teams t WHERE t.id = tp.team_id AND t.deleted_at IS NULL
	         )`)
}

// dropLegacyPlayerTeamConstraint removes the foreign key left behind by the old
// Team-has-many-Players relation. The players.team_id column stays so the roster
// backfill can be re-run, but the constraint would reject every new player, whose
// team_id is now legitimately zero.
func dropLegacyPlayerTeamConstraint() {
	for _, name := range []string{"fk_teams_players", "fk_players_team"} {
		DB.Exec("ALTER TABLE players DROP CONSTRAINT IF EXISTS " + name)
	}
}

// backfillClubs gives every team a club. Before clubs existed a team was the
// institution, so each one becomes its own single-division club and keeps
// playing exactly as before.
func backfillClubs() {
	var teams []models.Team
	if err := DB.Where("club_id IS NULL").Find(&teams).Error; err != nil || len(teams) == 0 {
		return
	}

	log.Printf("Backfilling clubs for %d team(s)...", len(teams))
	for _, team := range teams {
		var club models.Club
		err := DB.Where("name = ?", team.Name).First(&club).Error
		if err != nil {
			club = models.Club{Name: team.Name, ManagerID: team.ManagerID}
			if err := DB.Create(&club).Error; err != nil {
				log.Printf("  club for %q: %v", team.Name, err)
				continue
			}
		}

		updates := map[string]any{"club_id": club.ID}
		if team.Division == "" {
			updates["division"] = "Primera"
		}
		DB.Model(&models.Team{}).Where("id = ?", team.ID).Updates(updates)
	}
}

// backfillRosters turns the old players.team_id column into roster entries. The
// column stays on the table but is no longer read.
func backfillRosters() {
	var players []models.Player
	err := DB.Where("team_id > 0").
		Where("NOT EXISTS (SELECT 1 FROM team_players tp WHERE tp.player_id = players.id AND tp.deleted_at IS NULL)").
		Find(&players).Error
	if err != nil || len(players) == 0 {
		return
	}

	log.Printf("Backfilling rosters for %d player(s)...", len(players))
	for _, player := range players {
		entry := models.TeamPlayer{
			TeamID:   player.TeamID,
			PlayerID: player.ID,
			Number:   player.Number,
			Position: player.Position,
			Active:   true,
		}
		if err := DB.Create(&entry).Error; err != nil {
			log.Printf("  roster entry for player %d: %v", player.ID, err)
		}
	}
}
