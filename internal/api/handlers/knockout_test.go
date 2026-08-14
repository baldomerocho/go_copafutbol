package handlers

import (
	"strings"
	"testing"

	"github.com/baldomerocho/copafutbol/internal/models"
)

func leg(home, away uint, homeGoals, awayGoals int) models.Match {
	return models.Match{
		HomeTeamID: home,
		AwayTeamID: away,
		HomeScore:  homeGoals,
		AwayScore:  awayGoals,
		Status:     models.MatchFinished,
	}
}

// shootout turns a match into one that went to penalties.
func shootout(m models.Match, homePens, awayPens int) models.Match {
	m.WentToPenalties = true
	m.HomePenalties = homePens
	m.AwayPenalties = awayPens
	return m
}

func cup(tiebreaks string) models.Tournament {
	return models.Tournament{KnockoutTiebreaks: tiebreaks}
}

func expectWinners(t *testing.T, got []uint, want ...uint) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestTieWinnersSingleMatch(t *testing.T) {
	winners, err := tieWinners(cup(""), []models.Match{
		leg(1, 2, 3, 1),
		leg(3, 4, 0, 2),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 1, 4)
}

func TestTieWinnersResolvesTwoLegsOnAggregate(t *testing.T) {
	// Team 2 loses the first leg 0-2 away but wins the return 3-0, taking the tie
	// 3-2 on aggregate. Reading either leg alone would name the wrong winner.
	winners, err := tieWinners(cup(""), []models.Match{
		leg(1, 2, 2, 0),
		leg(2, 1, 3, 0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 2)
}

func TestTieWinnersKeepsTiesSeparate(t *testing.T) {
	winners, err := tieWinners(cup(""), []models.Match{
		leg(1, 2, 1, 0),
		leg(3, 4, 0, 1),
		leg(2, 1, 0, 1), // second leg of the first tie
		leg(4, 3, 2, 0), // second leg of the second tie
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 1, 4)
}

func TestTieWinnersUsesPenaltiesWhenTheChainAsksForThem(t *testing.T) {
	// One match, 1-1, settled 5-4 on penalties.
	winners, err := tieWinners(cup(models.KnockoutPenalties), []models.Match{
		shootout(leg(1, 2, 1, 1), 5, 4),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 1)
}

func TestTieWinnersUsesAwayGoalsOverTwoLegs(t *testing.T) {
	// 2-2 on aggregate: team 1 scored 1 away, team 2 scored 2 away.
	winners, err := tieWinners(cup(models.KnockoutAwayGoals+","+models.KnockoutPenalties), []models.Match{
		leg(1, 2, 0, 2),
		leg(2, 1, 0, 1),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 2)
}

func TestTieWinnersIgnoresAwayGoalsInASingleMatch(t *testing.T) {
	// A one-off tie has no away leg to compare, so the away-goals rule must not
	// hand the tie to the visiting side by default.
	_, err := tieWinners(cup(models.KnockoutAwayGoals), []models.Match{
		leg(1, 2, 1, 1),
	})
	if err == nil {
		t.Fatal("away goals cannot resolve a single match; the tie should stay unresolved")
	}
}

func TestTieWinnersPrefersTheRuleListedFirst(t *testing.T) {
	// Aggregate 2-2, but the two rules disagree: team 2 scored more away goals
	// (2 against 1), while team 1 won the shootout 4-2. Only the chain order
	// decides who goes through.
	matches := []models.Match{
		leg(1, 2, 1, 2),
		shootout(leg(2, 1, 0, 1), 2, 4),
	}

	byAwayGoals, err := tieWinners(cup(models.KnockoutAwayGoals+","+models.KnockoutPenalties), matches)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, byAwayGoals, 2)

	byPenalties, err := tieWinners(cup(models.KnockoutPenalties+","+models.KnockoutAwayGoals), matches)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, byPenalties, 1)
}

func TestTieWinnersRefusesALevelAggregate(t *testing.T) {
	_, err := tieWinners(cup(models.KnockoutExtraTime), []models.Match{
		leg(1, 2, 1, 1),
	})
	if err == nil {
		t.Fatal("a drawn tie must not silently produce a winner")
	}
	if !strings.Contains(err.Error(), "level on aggregate") {
		t.Errorf("error should explain the tie is level, got %q", err)
	}
}

func TestTieWinnersPreservesBracketOrder(t *testing.T) {
	// Seeding order matters: the winners feed the next round in the order their
	// ties were drawn, so the bracket keeps its shape.
	winners, err := tieWinners(cup(""), []models.Match{
		leg(10, 20, 1, 0),
		leg(30, 40, 1, 0),
		leg(50, 60, 1, 0),
		leg(70, 80, 1, 0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectWinners(t, winners, 10, 30, 50, 70)
}

func TestKnockoutTiebreakListFallsBack(t *testing.T) {
	got := models.Tournament{}.KnockoutTiebreakList()
	if len(got) != len(models.DefaultKnockoutTiebreaks) {
		t.Fatalf("got %v, want the default chain %v", got, models.DefaultKnockoutTiebreaks)
	}
}

func TestKnockoutStageForTeamCount(t *testing.T) {
	cases := map[int]models.MatchStage{
		2:  models.StageFinal,
		3:  models.StageSemi,
		4:  models.StageSemi,
		8:  models.StageQuarter,
		16: models.StageRoundOf16,
		32: models.StageRoundOf32,
	}

	for count, want := range cases {
		if got := models.KnockoutStageFor(count); got != want {
			t.Errorf("%d teams -> %s, want %s", count, got, want)
		}
	}
}

func TestEventScoringSemantics(t *testing.T) {
	cases := []struct {
		event           models.MatchEventType
		scores          bool
		creditsOpponent bool
		countsAsGoal    bool
	}{
		{models.EventGoal, true, false, true},
		{models.EventPenaltyGoal, true, false, true},
		{models.EventOwnGoal, true, true, false}, // moves the board for the other side
		{models.EventAssist, false, false, false},
		{models.EventYellowCard, false, false, false},
	}

	for _, tc := range cases {
		scores, credits := tc.event.Scores()
		if scores != tc.scores || credits != tc.creditsOpponent {
			t.Errorf("%s: scores=%v creditsOpponent=%v, want %v/%v",
				tc.event, scores, credits, tc.scores, tc.creditsOpponent)
		}
		if got := tc.event.CountsAsGoal(); got != tc.countsAsGoal {
			t.Errorf("%s: countsAsGoal=%v, want %v", tc.event, got, tc.countsAsGoal)
		}
	}
}
