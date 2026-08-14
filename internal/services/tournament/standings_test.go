package tournament

import (
	"testing"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// result describes one finished match in a readable way.
type result struct {
	home, away  uint
	homeGoals   int
	awayGoals   int
	homeYellows int
	awayYellows int
	homeReds    int
	awayReds    int
}

func played(results ...result) []models.Match {
	matches := make([]models.Match, len(results))
	for i, r := range results {
		m := models.Match{
			Model:      gormModel(uint(i + 1)),
			HomeTeamID: r.home,
			AwayTeamID: r.away,
			HomeScore:  r.homeGoals,
			AwayScore:  r.awayGoals,
			Status:     models.MatchFinished,
		}

		for range r.homeYellows {
			m.Events = append(m.Events, models.MatchEvent{TeamID: r.home, Type: models.EventYellowCard})
		}
		for range r.awayYellows {
			m.Events = append(m.Events, models.MatchEvent{TeamID: r.away, Type: models.EventYellowCard})
		}
		for range r.homeReds {
			m.Events = append(m.Events, models.MatchEvent{TeamID: r.home, Type: models.EventRedCard})
		}
		for range r.awayReds {
			m.Events = append(m.Events, models.MatchEvent{TeamID: r.away, Type: models.EventRedCard})
		}

		matches[i] = m
	}
	return matches
}

func order(entries []dtos.StandingsEntry) []string {
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.TeamName
	}
	return names
}

func find(entries []dtos.StandingsEntry, name string) dtos.StandingsEntry {
	for _, e := range entries {
		if e.TeamName == name {
			return e
		}
	}
	return dtos.StandingsEntry{}
}

func baseTournament() models.Tournament {
	return models.Tournament{
		Model:          gormModel(1),
		PointsWin:      3,
		PointsDraw:     1,
		PointsLoss:     0,
		AdvancingCount: 2,
	}
}

func TestCalculateAwardsTheConfiguredPoints(t *testing.T) {
	squad := teams("A", "B") // ids 1, 2

	cases := []struct {
		name                  string
		win, draw, loss       int
		wantWinner, wantLoser int
	}{
		{"three points for a win", 3, 1, 0, 3, 0},
		{"two points for a win", 2, 1, 0, 2, 0},
		{"losing bonus point", 3, 1, 1, 3, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tournament := baseTournament()
			tournament.PointsWin, tournament.PointsDraw, tournament.PointsLoss = tc.win, tc.draw, tc.loss

			table := CalculateFrom(tournament, squad, played(result{home: 1, away: 2, homeGoals: 2, awayGoals: 0}))

			if got := find(table, "A").Points; got != tc.wantWinner {
				t.Errorf("winner has %d points, want %d", got, tc.wantWinner)
			}
			if got := find(table, "B").Points; got != tc.wantLoser {
				t.Errorf("loser has %d points, want %d", got, tc.wantLoser)
			}
		})
	}
}

func TestCalculateTracksWinsDrawsAndGoals(t *testing.T) {
	squad := teams("A", "B", "C")
	tournament := baseTournament()

	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 2, homeGoals: 3, awayGoals: 1},
		result{home: 1, away: 3, homeGoals: 1, awayGoals: 1},
		result{home: 2, away: 3, homeGoals: 0, awayGoals: 2},
	))

	a := find(table, "A")
	if a.MatchesPlayed != 2 || a.Wins != 1 || a.Draws != 1 || a.Losses != 0 {
		t.Errorf("A: played %d W%d D%d L%d, want 2 W1 D1 L0", a.MatchesPlayed, a.Wins, a.Draws, a.Losses)
	}
	if a.GoalsFor != 4 || a.GoalsAgainst != 2 || a.GoalDifference != 2 {
		t.Errorf("A: %d-%d (dg %d), want 4-2 (dg 2)", a.GoalsFor, a.GoalsAgainst, a.GoalDifference)
	}
	if a.Points != 4 {
		t.Errorf("A has %d points, want 4", a.Points)
	}

	b := find(table, "B")
	if b.Points != 0 || b.Losses != 2 {
		t.Errorf("B: %d points with %d losses, want 0 points and 2 losses", b.Points, b.Losses)
	}
}

func TestCalculateBreaksTiesInTheConfiguredOrder(t *testing.T) {
	// Scorer and Keeper both beat Punchbag and never meet, so they finish level on
	// points with head-to-head silent. Scorer has the better goal difference
	// (+2 vs +1); Keeper conceded fewer (1 vs 3). Each rule crowns a different
	// team, so the configured chain is the only thing that decides.
	squad := teams("Scorer", "Keeper", "Punchbag")
	matches := played(
		result{home: 1, away: 3, homeGoals: 5, awayGoals: 3},
		result{home: 2, away: 3, homeGoals: 2, awayGoals: 1},
	)

	cases := []struct {
		rule string
		want string
	}{
		{models.TiebreakGoalDifference, "Scorer"},
		{models.TiebreakGoalsAgainst, "Keeper"},
	}

	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			tournament := baseTournament()
			tournament.Tiebreakers = tc.rule

			got := order(CalculateFrom(tournament, squad, matches))
			if got[0] != tc.want {
				t.Errorf("with %s the table is %v, want %s first", tc.rule, got, tc.want)
			}
		})
	}
}

func TestCalculateHeadToHeadSeparatesTeamsLevelOnEverythingElse(t *testing.T) {
	squad := teams("A", "B")
	tournament := baseTournament()
	tournament.Tiebreakers = models.TiebreakHeadToHead + "," + models.TiebreakGoalDifference

	// Identical records overall, but B won the only meeting.
	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 2, homeGoals: 0, awayGoals: 1},
	))

	if got := order(table); got[0] != "B" {
		t.Errorf("B won the head-to-head and should lead, got %v", got)
	}
}

func TestCalculateFairPlayUsesTheConfiguredPenalties(t *testing.T) {
	squad := teams("A", "B")
	tournament := baseTournament()
	tournament.FairPlayEnabled = true
	tournament.FairPlayYellowPenalty = 2
	tournament.FairPlayRedPenalty = 5

	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 2, homeGoals: 1, awayGoals: 1, homeYellows: 3, awayReds: 1},
	))

	a := find(table, "A")
	if a.YellowCards != 3 || a.FairPlayScore != -6 {
		t.Errorf("A: %d yellows scoring %d, want 3 yellows scoring -6", a.YellowCards, a.FairPlayScore)
	}

	b := find(table, "B")
	if b.RedCards != 1 || b.FairPlayScore != -5 {
		t.Errorf("B: %d reds scoring %d, want 1 red scoring -5", b.RedCards, b.FairPlayScore)
	}
}

func TestCalculateIgnoresCardsWhenFairPlayIsOff(t *testing.T) {
	squad := teams("A", "B")
	tournament := baseTournament()
	tournament.FairPlayEnabled = false

	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 2, homeGoals: 0, awayGoals: 0, homeYellows: 4},
	))

	if got := find(table, "A"); got.YellowCards != 0 || got.FairPlayScore != 0 {
		t.Errorf("cards should not be counted when fair play is off, got %d yellows scoring %d",
			got.YellowCards, got.FairPlayScore)
	}
}

func TestCalculateMarksTheAdvancingZone(t *testing.T) {
	squad := teams("A", "B", "C", "D")
	tournament := baseTournament()
	tournament.AdvancingCount = 2

	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 4, homeGoals: 3, awayGoals: 0},
		result{home: 2, away: 3, homeGoals: 2, awayGoals: 0},
	))

	for i, entry := range table {
		wantAdvancing := i < 2
		if entry.IsAdvancing != wantAdvancing {
			t.Errorf("position %d (%s) advancing=%v, want %v", entry.Position, entry.TeamName, entry.IsAdvancing, wantAdvancing)
		}
		if entry.Position != i+1 {
			t.Errorf("entry %d carries position %d", i, entry.Position)
		}
	}
}

func TestCalculateRecordsRecentForm(t *testing.T) {
	squad := teams("A", "B")
	tournament := baseTournament()

	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 2, homeGoals: 1, awayGoals: 0}, // A wins
		result{home: 1, away: 2, homeGoals: 1, awayGoals: 1}, // draw
		result{home: 2, away: 1, homeGoals: 2, awayGoals: 0}, // A loses
	))

	if got := find(table, "A").Form; got != "WDL" {
		t.Errorf("A form is %q, want %q", got, "WDL")
	}
	if got := find(table, "B").Form; got != "LDW" {
		t.Errorf("B form is %q, want %q", got, "LDW")
	}
}

func TestCalculateSkipsMatchesOutsideTheTable(t *testing.T) {
	squad := teams("A", "B") // ids 1 and 2
	tournament := baseTournament()

	// A match against a team from another group must not leak into this table.
	table := CalculateFrom(tournament, squad, played(
		result{home: 1, away: 99, homeGoals: 5, awayGoals: 0},
		result{home: 1, away: 2, homeGoals: 1, awayGoals: 0},
	))

	if got := find(table, "A"); got.MatchesPlayed != 1 || got.GoalsFor != 1 {
		t.Errorf("A: %d matches with %d goals, want 1 match with 1 goal", got.MatchesPlayed, got.GoalsFor)
	}
}

func TestCalculateIsDeterministicForIdenticalRecords(t *testing.T) {
	squad := teams("Zeta", "Alfa")
	tournament := baseTournament()

	// Nothing played: everything ties, so the alphabetical fallback decides.
	table := CalculateFrom(tournament, squad, nil)

	if got := order(table); got[0] != "Alfa" || got[1] != "Zeta" {
		t.Errorf("teams level on everything should sort by name, got %v", got)
	}
}

func TestTiebreakerListFallsBackToTheDefaultChain(t *testing.T) {
	cases := map[string][]string{
		"":                             models.DefaultTiebreakers,
		"   ":                          models.DefaultTiebreakers,
		",,":                           models.DefaultTiebreakers,
		"goal_difference , goals_for ": {"goal_difference", "goals_for"},
	}

	for input, want := range cases {
		got := models.Tournament{Tiebreakers: input}.TiebreakerList()
		if len(got) != len(want) {
			t.Errorf("%q -> %v, want %v", input, got, want)
			continue
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%q -> %v, want %v", input, got, want)
				break
			}
		}
	}
}
