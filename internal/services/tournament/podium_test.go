package tournament

import (
	"testing"

	"github.com/baldomerocho/copafutbol/internal/models"
)

// decide is the part of the podium that needs no database: given a played match,
// who went through. The subtlety is that a shootout settles a tie without moving
// the score, so reading the score alone names the wrong side — or nobody.

func finishedMatch(homeID, awayID uint, home, away int) models.Match {
	return models.Match{
		HomeTeamID: homeID,
		AwayTeamID: awayID,
		HomeScore:  home,
		AwayScore:  away,
		Status:     models.MatchFinished,
	}
}

func TestDecideReadsTheScore(t *testing.T) {
	winner, loser := decide(finishedMatch(1, 2, 3, 1))
	if winner != 1 || loser != 2 {
		t.Fatalf("home side won 3-1; got winner=%d loser=%d", winner, loser)
	}

	winner, loser = decide(finishedMatch(1, 2, 0, 2))
	if winner != 2 || loser != 1 {
		t.Fatalf("away side won 0-2; got winner=%d loser=%d", winner, loser)
	}
}

func TestDecidePrefersTheShootoutOverALevelScore(t *testing.T) {
	match := finishedMatch(1, 2, 2, 2)
	match.WentToPenalties = true
	match.HomePenalties = 3
	match.AwayPenalties = 5

	winner, loser := decide(match)
	if winner != 2 || loser != 1 {
		t.Fatalf("the shootout was won 5-3 by the away side; got winner=%d loser=%d", winner, loser)
	}
}

func TestDecideIgnoresAShootoutThatSettledNothing(t *testing.T) {
	// A shootout recorded level decided nothing, so the match is still a draw and
	// the podium must say so rather than name the home side by default.
	match := finishedMatch(1, 2, 1, 1)
	match.WentToPenalties = true
	match.HomePenalties = 4
	match.AwayPenalties = 4

	if winner, _ := decide(match); winner != 0 {
		t.Fatalf("a level shootout has no winner; got %d", winner)
	}
}

func TestDecideRefusesToPickFromALevelFinal(t *testing.T) {
	if winner, loser := decide(finishedMatch(1, 2, 1, 1)); winner != 0 || loser != 0 {
		t.Fatalf("a draw has no winner; got winner=%d loser=%d", winner, loser)
	}
}

func TestPodiumIsUndecidedWithoutAChampion(t *testing.T) {
	if (Podium{}).Decided() {
		t.Fatal("an empty podium must not read as decided")
	}
	if !(Podium{ChampionID: 7}).Decided() {
		t.Fatal("a podium with a champion must read as decided")
	}
}

func TestToPodiumResponseIsNilUntilDecided(t *testing.T) {
	if ToPodiumResponse(Podium{}) != nil {
		t.Fatal("an undecided podium must serialise as absent, not as an empty object")
	}

	response := ToPodiumResponse(Podium{ChampionID: 3, ChampionName: "Central", RunnerUpID: 4})
	if response == nil || response.ChampionName != "Central" || response.RunnerUpID != 4 {
		t.Fatalf("the decided podium did not survive mapping: %+v", response)
	}
}
