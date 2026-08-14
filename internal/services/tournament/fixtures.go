package tournament

import (
	"time"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// Pairing is one scheduled meeting: [homeTeamID, awayTeamID].
type Pairing [2]uint

// RoundRobin builds the pairings of a circle-method tournament. Each element of
// the result is one round. When doubleRound is set, the mirrored second half is
// appended with venues swapped.
func RoundRobin(teams []models.Team, doubleRound bool) [][]Pairing {
	ids := make([]uint, len(teams))
	for i, t := range teams {
		ids[i] = t.ID
	}

	// A zero acts as the bye slot for an odd number of teams.
	if len(ids)%2 != 0 {
		ids = append(ids, 0)
	}

	n := len(ids)
	if n < 2 {
		return nil
	}

	rounds := make([][]Pairing, 0, n-1)
	for r := range n - 1 {
		pairings := make([]Pairing, 0, n/2)
		for i := range n / 2 {
			home, away := ids[i], ids[n-1-i]
			if home == 0 || away == 0 {
				continue
			}
			// Alternate venues per round so no team plays every match at home.
			if r%2 == 1 {
				home, away = away, home
			}
			pairings = append(pairings, Pairing{home, away})
		}
		rounds = append(rounds, pairings)

		// Rotate every entry but the first.
		last := ids[n-1]
		copy(ids[2:], ids[1:n-1])
		ids[1] = last
	}

	if !doubleRound {
		return rounds
	}

	mirrored := make([][]Pairing, 0, len(rounds))
	for _, round := range rounds {
		reversed := make([]Pairing, len(round))
		for i, pair := range round {
			reversed[i] = Pairing{pair[1], pair[0]}
		}
		mirrored = append(mirrored, reversed)
	}
	return append(rounds, mirrored...)
}

// FirstScheduledDay returns the first configured match day on or after the
// tournament start date, at the configured kickoff hour.
func FirstScheduledDay(t models.Tournament) time.Time {
	start := t.StartDate
	if start.IsZero() {
		start = time.Now()
	}

	for range 7 {
		if int(start.Weekday()) == t.SchedulingDay {
			break
		}
		start = start.AddDate(0, 0, 1)
	}

	return time.Date(start.Year(), start.Month(), start.Day(), kickoffHour(t), 0, 0, 0, start.Location())
}

func kickoffHour(t models.Tournament) int {
	if t.SchedulingStartHour < 0 || t.SchedulingStartHour > 23 {
		return 9
	}
	return t.SchedulingStartHour
}

// DaysBetweenRounds is the cadence between matchdays, defaulting to a week.
func DaysBetweenRounds(t models.Tournament) int {
	if t.DaysBetweenRounds <= 0 {
		return 7
	}
	return t.DaysBetweenRounds
}

// NextKnockoutDate picks a kickoff day for a new knockout round: one cadence
// after the last match already on the calendar.
func NextKnockoutDate(t models.Tournament) time.Time {
	var last models.Match
	err := db.DB.Where("tournament_id = ?", t.ID).
		Order("estimated_start_time desc").First(&last).Error

	base := time.Now()
	if err == nil && last.EstimatedStartTime.After(base) {
		base = last.EstimatedStartTime
	}
	base = base.AddDate(0, 0, DaysBetweenRounds(t))

	return time.Date(base.Year(), base.Month(), base.Day(), kickoffHour(t), 0, 0, 0, base.Location())
}

// SlotScheduler hands out kickoff times for one match day, filling every field at
// a given hour before moving on to the next slot.
type SlotScheduler struct {
	fields   []models.Field
	interval time.Duration
	cursor   int
}

func NewSlotScheduler(t models.Tournament, fields []models.Field) *SlotScheduler {
	// Consecutive slots on one field must be at least a full match apart, or the
	// generator lays out fixtures that overlap on the same pitch.
	interval := time.Duration(t.SlotIntervalMinutes) * time.Minute
	if interval < t.MatchDuration() {
		interval = t.MatchDuration()
	}
	return &SlotScheduler{fields: fields, interval: interval}
}

// Next returns the kickoff time and field for the next match of the given day.
func (s *SlotScheduler) Next(day time.Time) (time.Time, uint) {
	if len(s.fields) == 0 {
		return day, 0
	}

	fieldIndex := s.cursor % len(s.fields)
	slotIndex := s.cursor / len(s.fields)
	s.cursor++

	return day.Add(time.Duration(slotIndex) * s.interval), s.fields[fieldIndex].ID
}

// Reset starts a new match day.
func (s *SlotScheduler) Reset() { s.cursor = 0 }

// Bracket is one set of teams to pair off in a knockout round.
type Bracket struct {
	GroupID *uint
	Teams   []models.Team
}

// Brackets returns the round-robin groups of a tournament: one per group, or a
// single bracket holding every enrolled team when the tournament has no groups.
func Brackets(t models.Tournament) []Bracket {
	if len(t.Groups) == 0 {
		if len(t.Teams) < 2 {
			return nil
		}
		return []Bracket{{Teams: t.Teams}}
	}

	brackets := make([]Bracket, 0, len(t.Groups))
	for _, g := range t.Groups {
		group := g
		if len(group.Teams) >= 2 {
			brackets = append(brackets, Bracket{GroupID: &group.ID, Teams: group.Teams})
		}
	}
	return brackets
}

// scheduledPairing is a fixture waiting for a kickoff slot.
type scheduledPairing struct {
	groupID *uint
	pair    Pairing
}

// BuildFixtures lays out the full group-stage calendar for a tournament.
//
// Every group plays its matchday on the same date, so slots are handed out per
// matchday across all groups at once. Scheduling each group independently would
// put two different groups on the same field at the same hour.
func BuildFixtures(t models.Tournament, fields []models.Field) []models.Match {
	brackets := Brackets(t)
	if len(brackets) == 0 || len(fields) == 0 {
		return nil
	}

	// Collect the pairings of every group, indexed by matchday.
	byRound := map[int][]scheduledPairing{}
	maxRound := 0

	for _, bracket := range brackets {
		for roundIndex, pairings := range RoundRobin(bracket.Teams, t.DoubleRound) {
			for _, pair := range pairings {
				byRound[roundIndex] = append(byRound[roundIndex], scheduledPairing{bracket.GroupID, pair})
			}
			if roundIndex+1 > maxRound {
				maxRound = roundIndex + 1
			}
		}
	}

	firstRound := FirstScheduledDay(t)
	scheduler := NewSlotScheduler(t, fields)

	var generated []models.Match
	for roundIndex := range maxRound {
		roundDate := firstRound.AddDate(0, 0, roundIndex*DaysBetweenRounds(t))
		scheduler.Reset()

		for _, item := range byRound[roundIndex] {
			slot, fieldID := scheduler.Next(roundDate)
			generated = append(generated, models.Match{
				TournamentID:       t.ID,
				GroupID:            item.groupID,
				Stage:              models.StageGroup,
				Round:              roundIndex + 1,
				HomeTeamID:         item.pair[0],
				AwayTeamID:         item.pair[1],
				FieldID:            &fieldID,
				EstimatedStartTime: slot,
				Status:             models.MatchScheduled,
			})
		}
	}

	return generated
}
