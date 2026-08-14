package tournament

import (
	"testing"
	"time"

	"github.com/baldomerocho/copafutbol/internal/models"
)

func teams(names ...string) []models.Team {
	out := make([]models.Team, len(names))
	for i, name := range names {
		out[i] = models.Team{Model: gormModel(uint(i + 1)), Name: name}
	}
	return out
}

func TestRoundRobinCoversEveryPairExactlyOnce(t *testing.T) {
	squad := teams("A", "B", "C", "D")
	rounds := RoundRobin(squad, false)

	if len(rounds) != 3 {
		t.Fatalf("4 teams should play 3 rounds, got %d", len(rounds))
	}

	seen := map[[2]uint]int{}
	for _, round := range rounds {
		if len(round) != 2 {
			t.Errorf("each round of 4 teams holds 2 matches, got %d", len(round))
		}

		// Nobody may appear twice on the same matchday.
		playing := map[uint]bool{}
		for _, pair := range round {
			for _, id := range pair {
				if playing[id] {
					t.Errorf("team %d plays twice on the same matchday", id)
				}
				playing[id] = true
			}
			seen[normalize(pair)]++
		}
	}

	if len(seen) != 6 {
		t.Errorf("4 teams produce 6 distinct pairings, got %d", len(seen))
	}
	for pair, count := range seen {
		if count != 1 {
			t.Errorf("pair %v scheduled %d times, want 1", pair, count)
		}
	}
}

func TestRoundRobinOddCountGivesEveryTeamOneBye(t *testing.T) {
	squad := teams("A", "B", "C", "D", "E")
	rounds := RoundRobin(squad, false)

	if len(rounds) != 5 {
		t.Fatalf("5 teams should play 5 rounds, got %d", len(rounds))
	}

	byes := map[uint]int{}
	for _, round := range rounds {
		if len(round) != 2 {
			t.Errorf("an odd count leaves 2 matches per round, got %d", len(round))
		}

		resting := map[uint]bool{1: true, 2: true, 3: true, 4: true, 5: true}
		for _, pair := range round {
			delete(resting, pair[0])
			delete(resting, pair[1])
		}
		for id := range resting {
			byes[id]++
		}
	}

	for _, team := range squad {
		if byes[team.ID] != 1 {
			t.Errorf("team %s rested %d times, want exactly 1", team.Name, byes[team.ID])
		}
	}
}

func TestRoundRobinDoubleRoundMirrorsVenues(t *testing.T) {
	squad := teams("A", "B", "C", "D")
	single := RoundRobin(squad, false)
	double := RoundRobin(squad, true)

	if len(double) != len(single)*2 {
		t.Fatalf("double round should double the matchdays: got %d, want %d", len(double), len(single)*2)
	}

	// Every pairing must appear once at home and once away.
	venues := map[[2]uint]int{}
	for _, round := range double {
		for _, pair := range round {
			venues[pair]++
		}
	}
	for pair, count := range venues {
		if count != 1 {
			t.Errorf("exact fixture %v appears %d times, want 1", pair, count)
		}
		if venues[[2]uint{pair[1], pair[0]}] != 1 {
			t.Errorf("fixture %v has no mirrored return leg", pair)
		}
	}
}

func TestRoundRobinAlternatesHomeAndAway(t *testing.T) {
	squad := teams("A", "B", "C", "D", "E", "F")
	rounds := RoundRobin(squad, false)

	homeCounts := map[uint]int{}
	for _, round := range rounds {
		for _, pair := range round {
			homeCounts[pair[0]]++
		}
	}

	// With venue alternation nobody should host every single match.
	for id, count := range homeCounts {
		if count == len(rounds) {
			t.Errorf("team %d hosts all %d matchdays; venues are not alternating", id, count)
		}
	}
}

func TestSlotSchedulerFillsFieldsBeforeMovingToTheNextSlot(t *testing.T) {
	tournament := models.Tournament{SlotIntervalMinutes: 120, MatchDurationMinutes: 90}
	fields := []models.Field{{Model: gormModel(10)}, {Model: gormModel(20)}}
	day := time.Date(2026, 8, 1, 9, 0, 0, 0, time.UTC)

	scheduler := NewSlotScheduler(tournament, fields)

	type slot struct {
		at    time.Time
		field uint
	}
	got := make([]slot, 4)
	for i := range got {
		at, field := scheduler.Next(day)
		got[i] = slot{at, field}
	}

	want := []slot{
		{day, 10},
		{day, 20},
		{day.Add(2 * time.Hour), 10},
		{day.Add(2 * time.Hour), 20},
	}

	for i := range want {
		if !got[i].at.Equal(want[i].at) || got[i].field != want[i].field {
			t.Errorf("slot %d = %v on field %d, want %v on field %d",
				i, got[i].at.Format("15:04"), got[i].field, want[i].at.Format("15:04"), want[i].field)
		}
	}
}

func TestBuildFixturesKeepsGroupsOffTheSameFieldAndHour(t *testing.T) {
	groupA := models.TournamentGroup{Model: gormModel(1), Name: "A", Teams: teams("A1", "A2", "A3", "A4")}
	groupB := models.TournamentGroup{Model: gormModel(2), Name: "B"}
	for i, name := range []string{"B1", "B2", "B3", "B4"} {
		groupB.Teams = append(groupB.Teams, models.Team{Model: gormModel(uint(10 + i)), Name: name})
	}

	tournament := models.Tournament{
		Model:                gormModel(1),
		StartDate:            time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), // a Saturday
		SchedulingDay:        int(time.Saturday),
		SchedulingStartHour:  9,
		SlotIntervalMinutes:  120,
		MatchDurationMinutes: 90,
		DaysBetweenRounds:    7,
		Groups:               []models.TournamentGroup{groupA, groupB},
	}

	fields := []models.Field{{Model: gormModel(100)}}
	matches := BuildFixtures(tournament, fields)

	if len(matches) != 12 {
		t.Fatalf("two groups of four produce 12 matches, got %d", len(matches))
	}

	// The bug this guards: scheduling each group independently put both groups
	// on the same field at the same hour.
	type slot struct {
		at    time.Time
		field uint
	}
	seen := map[slot]bool{}
	for _, m := range matches {
		key := slot{m.EstimatedStartTime, *m.FieldID}
		if seen[key] {
			t.Errorf("two matches share field %d at %s", key.field, key.at.Format("2006-01-02 15:04"))
		}
		seen[key] = true
	}

	// Matchdays are one cadence apart and start at the configured hour.
	byRound := map[int]time.Time{}
	for _, m := range matches {
		if existing, ok := byRound[m.Round]; ok {
			if existing.Format("2006-01-02") != m.EstimatedStartTime.Format("2006-01-02") {
				t.Errorf("round %d spans more than one day", m.Round)
			}
			continue
		}
		byRound[m.Round] = m.EstimatedStartTime
	}
	if len(byRound) != 3 {
		t.Fatalf("expected 3 matchdays, got %d", len(byRound))
	}
	if h := byRound[1].Hour(); h != 9 {
		t.Errorf("first match kicks off at %d:00, want 9:00", h)
	}
	if gap := byRound[2].Sub(byRound[1]); gap != 7*24*time.Hour {
		t.Errorf("gap between matchdays is %v, want 168h", gap)
	}
}

func TestFirstScheduledDayJumpsToTheConfiguredMatchDay(t *testing.T) {
	// 2026-08-01 is a Saturday; asking for Sunday must land on the 2nd.
	tournament := models.Tournament{
		StartDate:           time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
		SchedulingDay:       int(time.Sunday),
		SchedulingStartHour: 15,
	}

	got := FirstScheduledDay(tournament)
	want := time.Date(2026, 8, 2, 15, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBracketsSkipsGroupsThatCannotPlay(t *testing.T) {
	tournament := models.Tournament{
		Groups: []models.TournamentGroup{
			{Model: gormModel(1), Teams: teams("A", "B")},
			{Model: gormModel(2), Teams: teams("C")}, // a lone team has nobody to play
		},
	}

	brackets := Brackets(tournament)
	if len(brackets) != 1 {
		t.Fatalf("only the group with two teams can produce fixtures, got %d brackets", len(brackets))
	}
}

func normalize(pair Pairing) [2]uint {
	if pair[0] < pair[1] {
		return [2]uint{pair[0], pair[1]}
	}
	return [2]uint{pair[1], pair[0]}
}
