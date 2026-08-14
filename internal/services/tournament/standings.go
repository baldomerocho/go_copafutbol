package tournament

import (
	"sort"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// This is the single standings calculator for the whole application. Knockout
// seeding, the public table and the dashboards all go through it, so a change to
// the ranking rules cannot leave one caller behind.

// headToHead holds the aggregate of the matches played between two teams.
type headToHead struct {
	points       map[uint]int
	goalsFor     map[uint]int
	goalsAgainst map[uint]int
}

// Calculate ranks the given teams using the tournament's own point values and
// tiebreaker chain, over its finished matches. Pass groupID to limit the table to
// one group, or nil for the whole tournament.
func Calculate(tournament models.Tournament, groupID *uint, teams []models.Team) []dtos.StandingsEntry {
	return CalculateFrom(tournament, teams, finishedMatches(tournament.ID, groupID))
}

// finishedMatches loads the results a table is built from, newest last.
func finishedMatches(tournamentID uint, groupID *uint) []models.Match {
	query := db.DB.Preload("Events").
		Where("tournament_id = ? AND status = ?", tournamentID, models.MatchFinished)
	if groupID != nil {
		query = query.Where("group_id = ?", *groupID)
	}

	var matches []models.Match
	query.Order("estimated_start_time asc, id asc").Find(&matches)
	return matches
}

// CalculateFrom is the pure ranking function: given the teams and the finished
// matches, it produces the table. Calculate wraps it with the database read.
func CalculateFrom(tournament models.Tournament, teams []models.Team, matches []models.Match) []dtos.StandingsEntry {
	stats := make(map[uint]*dtos.StandingsEntry, len(teams))
	form := make(map[uint][]string, len(teams))
	for _, team := range teams {
		stats[team.ID] = &dtos.StandingsEntry{TeamID: team.ID, TeamName: team.Name}
	}

	h2h := headToHead{
		points:       map[uint]int{},
		goalsFor:     map[uint]int{},
		goalsAgainst: map[uint]int{},
	}

	for _, m := range matches {
		home, okHome := stats[m.HomeTeamID]
		away, okAway := stats[m.AwayTeamID]
		if !okHome || !okAway {
			continue
		}

		home.MatchesPlayed++
		away.MatchesPlayed++
		home.GoalsFor += m.HomeScore
		home.GoalsAgainst += m.AwayScore
		away.GoalsFor += m.AwayScore
		away.GoalsAgainst += m.HomeScore

		home.Points += tournament.PointsFor(m.HomeScore, m.AwayScore)
		away.Points += tournament.PointsFor(m.AwayScore, m.HomeScore)

		switch {
		case m.HomeScore > m.AwayScore:
			home.Wins++
			away.Losses++
			form[home.TeamID] = append(form[home.TeamID], "W")
			form[away.TeamID] = append(form[away.TeamID], "L")
		case m.AwayScore > m.HomeScore:
			away.Wins++
			home.Losses++
			form[away.TeamID] = append(form[away.TeamID], "W")
			form[home.TeamID] = append(form[home.TeamID], "L")
		default:
			home.Draws++
			away.Draws++
			form[home.TeamID] = append(form[home.TeamID], "D")
			form[away.TeamID] = append(form[away.TeamID], "D")
		}

		recordHeadToHead(&h2h, tournament, m)
		accumulateCards(tournament, m, home, away)
	}

	entries := make([]dtos.StandingsEntry, 0, len(stats))
	for _, entry := range stats {
		entry.GoalDifference = entry.GoalsFor - entry.GoalsAgainst
		entry.Form = lastResults(form[entry.TeamID], 5)
		entries = append(entries, *entry)
	}

	sortStandings(entries, tournament, matches)

	advancing := tournament.AdvancingCount
	for i := range entries {
		entries[i].Position = i + 1
		entries[i].IsAdvancing = advancing > 0 && i < advancing
	}

	return entries
}

// accumulateCards applies the tournament's fair-play penalties to both sides of a match.
func accumulateCards(tournament models.Tournament, m models.Match, home, away *dtos.StandingsEntry) {
	if !tournament.FairPlayEnabled {
		return
	}

	yellowPenalty := tournament.FairPlayYellowPenalty
	if yellowPenalty <= 0 {
		yellowPenalty = 1
	}
	redPenalty := tournament.FairPlayRedPenalty
	if redPenalty <= 0 {
		redPenalty = 3
	}

	for _, e := range m.Events {
		side := away
		if e.TeamID == m.HomeTeamID {
			side = home
		}

		switch e.Type {
		case models.EventYellowCard:
			side.YellowCards++
			side.FairPlayScore -= yellowPenalty
		case models.EventRedCard:
			side.RedCards++
			side.FairPlayScore -= redPenalty
		}
	}
}

func recordHeadToHead(h *headToHead, tournament models.Tournament, m models.Match) {
	h.points[m.HomeTeamID] += tournament.PointsFor(m.HomeScore, m.AwayScore)
	h.points[m.AwayTeamID] += tournament.PointsFor(m.AwayScore, m.HomeScore)
	h.goalsFor[m.HomeTeamID] += m.HomeScore
	h.goalsFor[m.AwayTeamID] += m.AwayScore
	h.goalsAgainst[m.HomeTeamID] += m.AwayScore
	h.goalsAgainst[m.AwayTeamID] += m.HomeScore
}

// sortStandings orders the table by points, then by the tournament's tiebreaker
// chain, and finally by name so the result is deterministic.
func sortStandings(entries []dtos.StandingsEntry, tournament models.Tournament, matches []models.Match) {
	tiebreakers := tournament.TiebreakerList()

	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]

		if a.Points != b.Points {
			return a.Points > b.Points
		}

		for _, rule := range tiebreakers {
			if result := compareBy(rule, a, b, matches, tournament); result != 0 {
				return result > 0
			}
		}

		return strings.ToLower(a.TeamName) < strings.ToLower(b.TeamName)
	})
}

// compareBy returns 1 when a ranks above b under the given rule, -1 when below,
// and 0 when the rule cannot separate them.
func compareBy(rule string, a, b dtos.StandingsEntry, matches []models.Match, tournament models.Tournament) int {
	switch rule {
	case models.TiebreakGoalDifference:
		return sign(a.GoalDifference - b.GoalDifference)
	case models.TiebreakGoalsFor:
		return sign(a.GoalsFor - b.GoalsFor)
	case models.TiebreakGoalsAgainst:
		// Conceding fewer is better, so the comparison is inverted.
		return sign(b.GoalsAgainst - a.GoalsAgainst)
	case models.TiebreakWins:
		return sign(a.Wins - b.Wins)
	case models.TiebreakFairPlay:
		return sign(a.FairPlayScore - b.FairPlayScore)
	case models.TiebreakHeadToHead:
		return compareHeadToHead(a.TeamID, b.TeamID, matches, tournament)
	case models.TiebreakName:
		return sign(strings.Compare(strings.ToLower(b.TeamName), strings.ToLower(a.TeamName)))
	default:
		return 0
	}
}

// compareHeadToHead ranks two teams by the matches they played against each other.
func compareHeadToHead(teamA, teamB uint, matches []models.Match, tournament models.Tournament) int {
	pointsA, pointsB := 0, 0
	goalsA, goalsB := 0, 0

	for _, m := range matches {
		switch {
		case m.HomeTeamID == teamA && m.AwayTeamID == teamB:
			pointsA += tournament.PointsFor(m.HomeScore, m.AwayScore)
			pointsB += tournament.PointsFor(m.AwayScore, m.HomeScore)
			goalsA += m.HomeScore
			goalsB += m.AwayScore
		case m.HomeTeamID == teamB && m.AwayTeamID == teamA:
			pointsB += tournament.PointsFor(m.HomeScore, m.AwayScore)
			pointsA += tournament.PointsFor(m.AwayScore, m.HomeScore)
			goalsB += m.HomeScore
			goalsA += m.AwayScore
		}
	}

	if pointsA != pointsB {
		return sign(pointsA - pointsB)
	}
	return sign(goalsA - goalsB)
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}

// lastResults renders the tail of a team's results as a compact form string.
func lastResults(results []string, limit int) string {
	if len(results) > limit {
		results = results[len(results)-limit:]
	}
	return strings.Join(results, "")
}

// GroupTables builds one standings table per group, or a single overall table when
// the tournament has no groups.
func Tables(tournament models.Tournament) []dtos.GroupStandings {
	if len(tournament.Groups) > 0 {
		tables := make([]dtos.GroupStandings, 0, len(tournament.Groups))
		for _, g := range tournament.Groups {
			group := g
			tables = append(tables, dtos.GroupStandings{
				GroupID:   &group.ID,
				GroupName: group.Name,
				Entries:   Calculate(tournament, &group.ID, group.Teams),
			})
		}
		return tables
	}

	return []dtos.GroupStandings{{
		GroupName: "General",
		Entries:   Calculate(tournament, nil, tournament.Teams),
	}}
}
