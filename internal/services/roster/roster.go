// Package roster owns who may wear which shirt for which squad. Registering a
// player is where a competition's eligibility rules actually bite — document,
// age, squad size, and whether the same person may appear on two rosters of the
// same tournament — so the checks live together rather than inside a handler.
package roster

import (
	"errors"
	"fmt"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"gorm.io/gorm"
)

// Rejection explains why a registration was refused, in words an organizer can
// act on. Handlers turn it into a 409 with the message as-is.
type Rejection struct{ Reason string }

func (e Rejection) Error() string { return e.Reason }

func reject(format string, args ...any) error {
	return Rejection{Reason: fmt.Sprintf(format, args...)}
}

// IsRejection reports whether the error is a rule refusal rather than a failure.
func IsRejection(err error) bool {
	var r Rejection
	return errors.As(err, &r)
}

// Entry is what a caller asks for: this person, this shirt.
type Entry struct {
	PlayerID  uint
	Number    int
	Position  string
	IsCaptain bool
}

// Of returns a squad's roster, ordered by shirt number, with the people loaded.
func Of(teamID uint) ([]models.TeamPlayer, error) {
	var entries []models.TeamPlayer
	err := db.DB.Preload("Player").
		Where("team_id = ?", teamID).
		Order("number asc").
		Find(&entries).Error
	return entries, err
}

// PlayerIDs returns just the ids on a squad's roster.
func PlayerIDs(teamID uint) []uint {
	var ids []uint
	db.DB.Model(&models.TeamPlayer{}).Where("team_id = ?", teamID).Pluck("player_id", &ids)
	return ids
}

// Contains reports whether the person is on the squad's roster.
func Contains(teamID, playerID uint) bool {
	var count int64
	db.DB.Model(&models.TeamPlayer{}).
		Where("team_id = ? AND player_id = ?", teamID, playerID).
		Count(&count)
	return count > 0
}

// FindByDocument looks a person up by national ID, so registering someone who
// already exists reuses their record instead of creating a duplicate human.
func FindByDocument(document string) (models.Player, bool) {
	document = strings.TrimSpace(document)
	if document == "" {
		return models.Player{}, false
	}

	var player models.Player
	if err := db.DB.Where("document = ?", document).First(&player).Error; err != nil {
		return models.Player{}, false
	}
	return player, true
}

// Register puts a player on a squad's roster after checking every rule the
// tournament sets. Pass a zero Tournament for a squad that is not enrolled yet;
// only the squad-local rules then apply.
func Register(team models.Team, tournament models.Tournament, entry Entry) (models.TeamPlayer, error) {
	var player models.Player
	if err := db.DB.First(&player, entry.PlayerID).Error; err != nil {
		return models.TeamPlayer{}, reject("That player does not exist")
	}

	if Contains(team.ID, entry.PlayerID) {
		return models.TeamPlayer{}, reject("%s is already on this squad", player.Name)
	}

	if err := checkEligibility(team, tournament, player); err != nil {
		return models.TeamPlayer{}, err
	}
	if err := checkNumber(team.ID, entry.Number, 0); err != nil {
		return models.TeamPlayer{}, err
	}
	if err := checkSquadSize(team.ID, tournament); err != nil {
		return models.TeamPlayer{}, err
	}

	position := entry.Position
	if position == "" {
		position = player.Position
	}

	created := models.TeamPlayer{
		TeamID:    team.ID,
		PlayerID:  entry.PlayerID,
		Number:    entry.Number,
		Position:  position,
		IsCaptain: entry.IsCaptain,
		Active:    true,
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if entry.IsCaptain {
			if err := tx.Model(&models.TeamPlayer{}).
				Where("team_id = ?", team.ID).
				Update("is_captain", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(&created).Error
	})
	if err != nil {
		return models.TeamPlayer{}, err
	}

	created.Player = player
	return created, nil
}

// Update changes a roster entry's shirt, position or captaincy.
func Update(teamID, playerID uint, entry Entry) (models.TeamPlayer, error) {
	var current models.TeamPlayer
	err := db.DB.Preload("Player").
		Where("team_id = ? AND player_id = ?", teamID, playerID).
		First(&current).Error
	if err != nil {
		return models.TeamPlayer{}, reject("That player is not on this squad")
	}

	if entry.Number != 0 && entry.Number != current.Number {
		if err := checkNumber(teamID, entry.Number, current.ID); err != nil {
			return models.TeamPlayer{}, err
		}
		current.Number = entry.Number
	}
	if entry.Position != "" {
		current.Position = entry.Position
	}
	current.IsCaptain = entry.IsCaptain

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if entry.IsCaptain {
			if err := tx.Model(&models.TeamPlayer{}).
				Where("team_id = ? AND id <> ?", teamID, current.ID).
				Update("is_captain", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(&current).Error
	})

	return current, err
}

// Remove takes a player off a squad's roster. The person stays in the system.
func Remove(teamID, playerID uint) error {
	result := db.DB.Where("team_id = ? AND player_id = ?", teamID, playerID).
		Delete(&models.TeamPlayer{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return reject("That player is not on this squad")
	}
	return nil
}

// checkEligibility applies the tournament's rules about who may be registered.
func checkEligibility(team models.Team, tournament models.Tournament, player models.Player) error {
	if tournament.ID == 0 {
		return nil
	}

	if tournament.RequirePlayerDocument && (player.Document == nil || *player.Document == "") {
		return reject("%s needs an identity document to play this tournament", player.Name)
	}

	if age := player.Age(); age > 0 {
		if tournament.MinPlayerAge > 0 && age < tournament.MinPlayerAge {
			return reject("%s is %d and the tournament starts at %d", player.Name, age, tournament.MinPlayerAge)
		}
		if tournament.MaxPlayerAge > 0 && age > tournament.MaxPlayerAge {
			return reject("%s is %d and the tournament tops out at %d", player.Name, age, tournament.MaxPlayerAge)
		}
	}

	// One person, one squad per competition — unless the tournament runs divisions
	// that deliberately share players.
	if tournament.UniquePlayerPerTournament {
		var clash models.Team
		err := db.DB.
			Joins("JOIN team_players tp ON tp.team_id = teams.id AND tp.deleted_at IS NULL").
			Where("teams.tournament_id = ? AND tp.player_id = ? AND teams.id <> ?",
				tournament.ID, player.ID, team.ID).
			First(&clash).Error
		if err == nil {
			return reject("%s is already registered with %s in this tournament", player.Name, clash.Name)
		}
	}

	return nil
}

// checkNumber keeps shirt numbers unique inside a squad.
func checkNumber(teamID uint, number int, excludeEntryID uint) error {
	if number <= 0 {
		return reject("A shirt number is required")
	}

	query := db.DB.Model(&models.TeamPlayer{}).Where("team_id = ? AND number = ?", teamID, number)
	if excludeEntryID != 0 {
		query = query.Where("id <> ?", excludeEntryID)
	}

	var taken int64
	query.Count(&taken)
	if taken > 0 {
		return reject("Another player on this squad already wears number %d", number)
	}
	return nil
}

// checkSquadSize enforces the tournament's maximum squad.
func checkSquadSize(teamID uint, tournament models.Tournament) error {
	if tournament.MaxPlayersPerTeam <= 0 {
		return nil
	}

	var count int64
	db.DB.Model(&models.TeamPlayer{}).Where("team_id = ?", teamID).Count(&count)
	if int(count) >= tournament.MaxPlayersPerTeam {
		return reject("The squad already has its %d registered players", tournament.MaxPlayersPerTeam)
	}
	return nil
}

// MeetsMinimum reports whether a squad has enough registered players to compete,
// which is what enrollment checks before letting a team in.
func MeetsMinimum(teamID uint, tournament models.Tournament) (bool, int) {
	var count int64
	db.DB.Model(&models.TeamPlayer{}).Where("team_id = ?", teamID).Count(&count)
	return tournament.MinPlayersPerTeam <= 0 || int(count) >= tournament.MinPlayersPerTeam, int(count)
}
