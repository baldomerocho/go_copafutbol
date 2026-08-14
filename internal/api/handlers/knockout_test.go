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

func TestTieWinnersSingleMatch(t *testing.T) {
	winners, err := tieWinners([]models.Match{
		leg(1, 2, 3, 1),
		leg(3, 4, 0, 2),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []uint{1, 4}
	if len(winners) != len(want) {
		t.Fatalf("got %v, want %v", winners, want)
	}
	for i := range want {
		if winners[i] != want[i] {
			t.Errorf("got %v, want %v", winners, want)
			break
		}
	}
}

func TestTieWinnersResolvesTwoLegsOnAggregate(t *testing.T) {
	// Team 2 loses the first leg 0-2 away but wins the return 3-0, taking the tie
	// 3-2 on aggregate. Reading either leg alone would name the wrong winner.
	winners, err := tieWinners([]models.Match{
		leg(1, 2, 2, 0),
		leg(2, 1, 3, 0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(winners) != 1 || winners[0] != 2 {
		t.Errorf("got %v, want [2] — the aggregate is 3-2 for team 2", winners)
	}
}

func TestTieWinnersKeepsTiesSeparate(t *testing.T) {
	winners, err := tieWinners([]models.Match{
		leg(1, 2, 1, 0),
		leg(3, 4, 0, 1),
		leg(2, 1, 0, 1), // second leg of the first tie
		leg(4, 3, 2, 0), // second leg of the second tie
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Tie 1: team 1 wins 2-0 on aggregate. Tie 2: team 4 wins 3-0.
	want := []uint{1, 4}
	if len(winners) != len(want) {
		t.Fatalf("got %v, want %v", winners, want)
	}
	for i := range want {
		if winners[i] != want[i] {
			t.Errorf("got %v, want %v", winners, want)
			break
		}
	}
}

func TestTieWinnersRefusesALevelAggregate(t *testing.T) {
	_, err := tieWinners([]models.Match{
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
	winners, err := tieWinners([]models.Match{
		leg(10, 20, 1, 0),
		leg(30, 40, 1, 0),
		leg(50, 60, 1, 0),
		leg(70, 80, 1, 0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []uint{10, 30, 50, 70}
	for i := range want {
		if winners[i] != want[i] {
			t.Fatalf("got %v, want %v", winners, want)
		}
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
