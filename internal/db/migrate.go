package db

import (
	"fmt"
	"log"
	"strings"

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
	backfillFees()
	backfillPolicies()
	backfillClubPools()
}

// backfillFees moves the old two-column extra prices onto the rate card, giving
// each a code derived from its name so payments can be matched to it.
func backfillFees() {
	if !DB.Migrator().HasTable("tournament_extra_prices") {
		return
	}

	var pending int64
	DB.Table("tournament_extra_prices").Where("deleted_at IS NULL").Count(&pending)
	if pending == 0 {
		return
	}

	type legacy struct {
		TournamentID uint
		Name         string
		Amount       float64
	}
	var rows []legacy
	DB.Table("tournament_extra_prices").
		Select("tournament_id, name, amount").
		Where("deleted_at IS NULL").
		Scan(&rows)

	for i, row := range rows {
		code := slugify(row.Name)
		if code == "" {
			code = fmt.Sprintf("extra_%d", i+1)
		}
		var exists int64
		DB.Model(&models.TournamentFee{}).
			Where("tournament_id = ? AND code = ?", row.TournamentID, code).Count(&exists)
		if exists > 0 {
			continue
		}
		DB.Create(&models.TournamentFee{
			TournamentID: row.TournamentID,
			Code:         code,
			Name:         row.Name,
			Amount:       row.Amount,
			Mandatory:    true,
		})
	}

	// Read once and never again: the legacy rows stay for reference but must not
	// be re-imported on the next boot.
	DB.Exec("UPDATE tournament_extra_prices SET deleted_at = NOW() WHERE deleted_at IS NULL")
}

// slugify turns a fee name into a stable code.
func slugify(name string) string {
	var out []rune
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
		case r == ' ' || r == '-' || r == '_':
			if len(out) > 0 && out[len(out)-1] != '_' {
				out = append(out, '_')
			}
		}
	}
	return strings.Trim(string(out), "_")
}

// backfillPolicies translates the old yes/no squad rules into the three-state
// policies. A tournament configured before the change keeps behaving the same.
func backfillPolicies() {
	if DB.Migrator().HasColumn(&models.Tournament{}, "unique_player_per_tournament") {
		DB.Exec(`UPDATE tournaments
		         SET policy_other_team_same_tournament =
		             CASE WHEN unique_player_per_tournament THEN 'blocked' ELSE 'allowed' END
		         WHERE policy_other_team_same_tournament IS NULL OR policy_other_team_same_tournament = ''`)
	}
	if DB.Migrator().HasColumn(&models.Tournament{}, "require_player_document") {
		DB.Exec(`UPDATE tournaments
		         SET policy_missing_document =
		             CASE WHEN require_player_document THEN 'blocked' ELSE 'allowed' END
		         WHERE policy_missing_document IS NULL OR policy_missing_document = ''`)
	}
	// Anything still unset takes the rule's own default.
	DB.Exec("UPDATE tournaments SET policy_other_team_same_tournament = 'blocked' WHERE policy_other_team_same_tournament IS NULL OR policy_other_team_same_tournament = ''")
	DB.Exec("UPDATE tournaments SET policy_other_active_tournament = 'allowed' WHERE policy_other_active_tournament IS NULL OR policy_other_active_tournament = ''")
	DB.Exec("UPDATE tournaments SET policy_missing_document = 'allowed' WHERE policy_missing_document IS NULL OR policy_missing_document = ''")
	DB.Exec("UPDATE tournaments SET policy_outside_age_range = 'blocked' WHERE policy_outside_age_range IS NULL OR policy_outside_age_range = ''")
	DB.Exec("UPDATE tournaments SET currency = 'GTQ' WHERE currency IS NULL OR currency = ''")
	// Rows written before the column existed read as false, which would leave every
	// existing squad member unable to play. Only those with no authorisation
	// request are freed — anyone actually waiting on one must stay blocked.
	DB.Exec(`UPDATE team_players tp
	         SET eligible = true
	         WHERE (tp.eligible IS NULL OR tp.eligible = false)
	           AND NOT EXISTS (
	               SELECT 1 FROM registration_waivers w
	               WHERE w.team_id = tp.team_id AND w.player_id = tp.player_id
	                 AND w.deleted_at IS NULL
	           )`)
}

// backfillClubPools seeds each club's books from the squads it already fields, so
// the pool is not empty on the first boot after the change.
func backfillClubPools() {
	var existing int64
	DB.Model(&models.ClubPlayer{}).Count(&existing)
	if existing > 0 {
		return
	}

	// DISTINCT ON keeps one row per person per club, preferring the lowest shirt
	// number as the club number.
	DB.Exec(`INSERT INTO club_players (created_at, updated_at, club_id, player_id, position, number, active)
	         SELECT DISTINCT ON (teams.club_id, tp.player_id)
	                NOW(), NOW(), teams.club_id, tp.player_id, tp.position, tp.number, true
	         FROM team_players tp
	         JOIN teams ON teams.id = tp.team_id AND teams.deleted_at IS NULL
	         WHERE tp.deleted_at IS NULL AND teams.club_id IS NOT NULL
	         ORDER BY teams.club_id, tp.player_id, tp.number ASC`)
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
