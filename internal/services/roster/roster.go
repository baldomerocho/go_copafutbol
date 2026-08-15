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
	// Reason is the delegate's justification, carried onto any authorisation
	// request the registration turns out to need.
	Reason    string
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

	findings := Check(team, tournament, player)
	if err := findings.Err(); err != nil {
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
		// A player waiting on an authorisation stays on the squad list but cannot be
		// fielded, so the delegate is not forced to resolve it just to file the list.
		Eligible: len(findings.NeedApproval) == 0,
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if entry.IsCaptain {
			if err := tx.Model(&models.TeamPlayer{}).
				Where("team_id = ?", team.ID).
				Update("is_captain", false).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		return raiseWaivers(tx, team, tournament, player, entry.Reason, findings.NeedApproval)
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

// Violation is one squad rule a player breaks, and what the tournament has
// decided to do about it.
type Violation struct {
	Rule   string
	Detail string
	Policy models.EligibilityPolicy
}

// Findings is the outcome of checking a player against a tournament's rules.
type Findings struct {
	// Blocked are the rules the tournament refuses outright.
	Blocked []Violation
	// NeedApproval are the rules an organizer can waive, and the reason a squad
	// list will show for why the player cannot be fielded yet.
	NeedApproval []Violation
}

// Err returns the rejection for the blocked rules, or nil when nothing is blocked.
func (f Findings) Err() error {
	if len(f.Blocked) == 0 {
		return nil
	}
	reasons := make([]string, len(f.Blocked))
	for i, v := range f.Blocked {
		reasons[i] = v.Detail
	}
	return reject("%s", strings.Join(reasons, ". "))
}

// Check applies the tournament's squad rules and sorts what it finds by the
// policy the organizer chose for each one. It returns findings rather than a
// plain error because most of these rules are not prohibitions: the interesting
// answer is "allowed, once someone authorises it".
func Check(team models.Team, tournament models.Tournament, player models.Player) Findings {
	var findings Findings
	if tournament.ID == 0 {
		return findings
	}

	record := func(rule, detail string) {
		switch tournament.PolicyFor(rule) {
		case models.PolicyBlocked:
			findings.Blocked = append(findings.Blocked, Violation{rule, detail, models.PolicyBlocked})
		case models.PolicyRequiresApproval:
			findings.NeedApproval = append(findings.NeedApproval, Violation{rule, detail, models.PolicyRequiresApproval})
		}
	}

	if player.Document == nil || *player.Document == "" {
		record(models.RuleMissingDocument,
			fmt.Sprintf("%s has no identity document on file", player.Name))
	}

	if age := player.Age(); age > 0 {
		if tournament.MinPlayerAge > 0 && age < tournament.MinPlayerAge {
			record(models.RuleOutsideAgeRange,
				fmt.Sprintf("%s is %d and the tournament starts at %d", player.Name, age, tournament.MinPlayerAge))
		}
		if tournament.MaxPlayerAge > 0 && age > tournament.MaxPlayerAge {
			record(models.RuleOutsideAgeRange,
				fmt.Sprintf("%s is %d and the tournament tops out at %d", player.Name, age, tournament.MaxPlayerAge))
		}
	}

	// Another squad in this same competition.
	var clash models.Team
	if err := db.DB.
		Joins("JOIN team_players tp ON tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Where("teams.tournament_id = ? AND tp.player_id = ? AND teams.id <> ?",
			tournament.ID, player.ID, team.ID).
		First(&clash).Error; err == nil {
		record(models.RuleOtherTeamSameTournament,
			fmt.Sprintf("%s is already registered with %s in this tournament", player.Name, clash.Name))
	}

	// A different competition that has not finished. The cup and the league are
	// separate contests, so this is usually fine — it only matters where the
	// calendars collide.
	var elsewhere models.Team
	if err := db.DB.
		Joins("JOIN team_players tp ON tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Joins("JOIN tournaments t ON t.id = teams.tournament_id AND t.deleted_at IS NULL").
		Where("tp.player_id = ? AND teams.tournament_id <> ? AND t.status IN (?, ?)",
			player.ID, tournament.ID, models.TournamentOngoing, models.TournamentUpcoming).
		First(&elsewhere).Error; err == nil {
		record(models.RuleOtherActiveTournament,
			fmt.Sprintf("%s is already registered with %s in another active tournament", player.Name, elsewhere.Name))
	}

	return findings
}

// raiseWaivers files one authorisation request per rule the organizer chose to
// decide case by case. The fee is copied from the rate card now rather than read
// at approval time, so editing the rate card later does not rewrite what a
// delegate was already told this would cost.
func raiseWaivers(tx *gorm.DB, team models.Team, tournament models.Tournament, player models.Player,
	reason string, needed []Violation) error {
	for _, violation := range needed {
		amount, _ := tournament.FeeFor(violation.Rule)
		waiver := models.RegistrationWaiver{
			TournamentID: tournament.ID,
			TeamID:       team.ID,
			PlayerID:     player.ID,
			Rule:         violation.Rule,
			Detail:       violation.Detail,
			Reason:       reason,
			Status:       models.WaiverPending,
			FeeAmount:    amount,
		}
		if err := tx.Create(&waiver).Error; err != nil {
			return err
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
