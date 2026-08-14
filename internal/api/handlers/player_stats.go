package handlers

import (
	"math"
	"sort"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// playerStatsFilter narrows the leaderboard to one player or one squad.
type playerStatsFilter struct {
	PlayerID uint
	TeamID   uint
	Limit    int
}

// playerStats builds the player leaderboard for a tournament.
//
// Two facts come from different places and cannot be counted in one pass:
// appearances live in the lineups, while goals and cards live in the events. A
// player who was fielded but did nothing still played, and one who came off the
// bench without being listed still scored — so both are read and merged.
func playerStats(tournamentID uint, filter playerStatsFilter) []dtos.PlayerStatsResponse {
	type row struct {
		PlayerID     uint
		PlayerName   string
		PlayerNumber int
		Position     string
		TeamID       uint
		TeamName     string

		Goals        int
		PenaltyGoals int
		OwnGoals     int
		Assists      int
		Yellows      int
		Reds         int
		Fouls        int
	}

	query := db.DB.Table("match_events").
		Select(`players.id as player_id, players.name as player_name, players.position as position,
			COALESCE(tp.number, 0) as player_number,
			teams.id as team_id, teams.name as team_name,
			COUNT(CASE WHEN match_events.type = 'goal' THEN 1 END) as goals,
			COUNT(CASE WHEN match_events.type = 'penalty_goal' THEN 1 END) as penalty_goals,
			COUNT(CASE WHEN match_events.type = 'own_goal' THEN 1 END) as own_goals,
			COUNT(CASE WHEN match_events.type = 'assist' THEN 1 END) as assists,
			COUNT(CASE WHEN match_events.type = 'yellow_card' THEN 1 END) as yellows,
			COUNT(CASE WHEN match_events.type = 'red_card' THEN 1 END) as reds,
			COUNT(CASE WHEN match_events.type = 'foul' THEN 1 END) as fouls`).
		Joins("JOIN matches ON matches.id = match_events.match_id AND matches.deleted_at IS NULL").
		Joins("JOIN players ON players.id = match_events.player_id").
		Joins("JOIN teams ON teams.id = match_events.team_id").
		Joins("LEFT JOIN team_players tp ON tp.player_id = players.id AND tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Where("matches.tournament_id = ? AND match_events.deleted_at IS NULL", tournamentID).
		Group("players.id, players.name, players.position, tp.number, teams.id, teams.name")

	if filter.PlayerID != 0 {
		query = query.Where("players.id = ?", filter.PlayerID)
	}
	if filter.TeamID != 0 {
		query = query.Where("teams.id = ?", filter.TeamID)
	}

	var rows []row
	query.Scan(&rows)

	stats := make(map[uint]*dtos.PlayerStatsResponse, len(rows))
	for _, r := range rows {
		stats[r.PlayerID] = &dtos.PlayerStatsResponse{
			PlayerID:     r.PlayerID,
			PlayerName:   r.PlayerName,
			PlayerNumber: r.PlayerNumber,
			Position:     r.Position,
			TeamID:       r.TeamID,
			TeamName:     r.TeamName,
			Goals:        r.Goals + r.PenaltyGoals,
			PenaltyGoals: r.PenaltyGoals,
			OwnGoals:     r.OwnGoals,
			Assists:      r.Assists,
			Yellows:      r.Yellows,
			Reds:         r.Reds,
			Fouls:        r.Fouls,
		}
	}

	mergeAppearances(tournamentID, filter, stats)
	markSuspendedPlayers(tournamentID, stats)

	out := make([]dtos.PlayerStatsResponse, 0, len(stats))
	for _, entry := range stats {
		entry.GoalsPerMatch = perMatch(entry.Goals, entry.MatchesPlayed)
		out = append(out, *entry)
	}

	// Goals first, then the cleaner player, then alphabetically so the order is stable.
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case a.Goals != b.Goals:
			return a.Goals > b.Goals
		case a.Assists != b.Assists:
			return a.Assists > b.Assists
		case a.Reds != b.Reds:
			return a.Reds < b.Reds
		case a.Yellows != b.Yellows:
			return a.Yellows < b.Yellows
		default:
			return a.PlayerName < b.PlayerName
		}
	})

	for i := range out {
		out[i].Rank = i + 1
	}

	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out
}

// mergeAppearances counts the matches each player was listed in, adding players
// who appeared without registering an event.
func mergeAppearances(tournamentID uint, filter playerStatsFilter, stats map[uint]*dtos.PlayerStatsResponse) {
	type appearance struct {
		PlayerID     uint
		PlayerName   string
		Position     string
		PlayerNumber int
		TeamID       uint
		TeamName     string
		Played       int
	}

	query := db.DB.Table("match_lineups").
		Select(`players.id as player_id, players.name as player_name, players.position as position,
			COALESCE(tp.number, 0) as player_number,
			teams.id as team_id, teams.name as team_name,
			COUNT(DISTINCT match_lineups.match_id) as played`).
		Joins("JOIN matches ON matches.id = match_lineups.match_id AND matches.deleted_at IS NULL").
		Joins("JOIN players ON players.id = match_lineups.player_id").
		Joins("JOIN teams ON teams.id = match_lineups.team_id").
		Joins("LEFT JOIN team_players tp ON tp.player_id = players.id AND tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Where("matches.tournament_id = ? AND matches.status = ? AND match_lineups.deleted_at IS NULL",
			tournamentID, models.MatchFinished).
		Group("players.id, players.name, players.position, tp.number, teams.id, teams.name")

	if filter.PlayerID != 0 {
		query = query.Where("players.id = ?", filter.PlayerID)
	}
	if filter.TeamID != 0 {
		query = query.Where("teams.id = ?", filter.TeamID)
	}

	var rows []appearance
	query.Scan(&rows)

	for _, r := range rows {
		entry, ok := stats[r.PlayerID]
		if !ok {
			entry = &dtos.PlayerStatsResponse{
				PlayerID:     r.PlayerID,
				PlayerName:   r.PlayerName,
				PlayerNumber: r.PlayerNumber,
				Position:     r.Position,
				TeamID:       r.TeamID,
				TeamName:     r.TeamName,
			}
			stats[r.PlayerID] = entry
		}
		entry.MatchesPlayed = r.Played
	}
}

// markSuspendedPlayers flags who is currently serving a sanction.
func markSuspendedPlayers(tournamentID uint, stats map[uint]*dtos.PlayerStatsResponse) {
	if len(stats) == 0 {
		return
	}

	var suspended []uint
	db.DB.Model(&models.Suspension{}).
		Where("tournament_id = ? AND is_active = ?", tournamentID, true).
		Pluck("player_id", &suspended)

	for _, id := range suspended {
		if entry, ok := stats[id]; ok {
			entry.Suspended = true
		}
	}
}

// perMatch rounds a per-match average to two decimals.
func perMatch(total, matches int) float64 {
	if matches <= 0 {
		return 0
	}
	return math.Round(float64(total)/float64(matches)*100) / 100
}
