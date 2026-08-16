package tournament

import (
	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// Podium is who finished first, second and third once a tournament is decided.
type Podium struct {
	ChampionID   uint
	ChampionName string
	RunnerUpID   uint
	RunnerUpName string
	ThirdID      uint
	ThirdName    string
}

// Decided reports whether anyone actually won.
func (p Podium) Decided() bool {
	return p.ChampionID != 0
}

// Winners works out a tournament's podium, and answers "nobody yet" rather than
// guessing.
//
// A cup is decided by its final, so the podium is read from the match: a knockout
// bracket's group table says nothing about who lifted the trophy. A league has no
// final, so the table itself is the result — but only once every match has been
// played, because the leader with three rounds left is not the champion.
func Winners(tournament models.Tournament) Podium {
	if podium, ok := fromFinal(tournament); ok {
		return podium
	}
	return fromTable(tournament)
}

// fromFinal reads the podium off a played final. The second return is false when
// the tournament has no final, or has one that has not been played.
func fromFinal(tournament models.Tournament) (Podium, bool) {
	var final models.Match
	err := db.DB.Preload("HomeTeam").Preload("AwayTeam").
		Where("tournament_id = ? AND stage = ? AND status = ?",
			tournament.ID, models.StageFinal, models.MatchFinished).
		Order("id desc").
		First(&final).Error
	if err != nil {
		return Podium{}, false
	}

	winner, loser := decide(final)
	if winner == 0 {
		// A final that ended level and was never resolved has no winner to report;
		// saying so is better than naming the home side.
		return Podium{}, false
	}

	podium := Podium{
		ChampionID:   winner,
		ChampionName: nameOf(final, winner),
		RunnerUpID:   loser,
		RunnerUpName: nameOf(final, loser),
	}

	// The third-place match is optional, so its absence is not a failure.
	var third models.Match
	if err := db.DB.Preload("HomeTeam").Preload("AwayTeam").
		Where("tournament_id = ? AND stage = ? AND status = ?",
			tournament.ID, models.StageThirdPlace, models.MatchFinished).
		Order("id desc").
		First(&third).Error; err == nil {
		if winner, _ := decide(third); winner != 0 {
			podium.ThirdID = winner
			podium.ThirdName = nameOf(third, winner)
		}
	}

	return podium, true
}

// fromTable reads the podium off the standings of a league that has finished.
func fromTable(tournament models.Tournament) Podium {
	var pending int64
	db.DB.Model(&models.Match{}).
		Where("tournament_id = ? AND status NOT IN (?, ?)",
			tournament.ID, models.MatchFinished, models.MatchCanceled).
		Count(&pending)
	if pending > 0 {
		return Podium{}
	}

	var played int64
	db.DB.Model(&models.Match{}).
		Where("tournament_id = ? AND status = ?", tournament.ID, models.MatchFinished).
		Count(&played)
	if played == 0 {
		return Podium{}
	}

	// A league split into groups has as many winners as groups, so there is no one
	// champion to name. Those tournaments end in a knockout and are handled above.
	tables := Tables(tournament)
	if len(tables) != 1 {
		return Podium{}
	}

	var podium Podium
	for _, entry := range tables[0].Entries {
		switch entry.Position {
		case 1:
			podium.ChampionID, podium.ChampionName = entry.TeamID, entry.TeamName
		case 2:
			podium.RunnerUpID, podium.RunnerUpName = entry.TeamID, entry.TeamName
		case 3:
			podium.ThirdID, podium.ThirdName = entry.TeamID, entry.TeamName
		}
	}
	return podium
}

// decide returns the winner and loser of a played match, or 0,0 when it ended
// level with nothing to separate the sides. A shootout decides who went through
// without touching the score, so it is read first.
func decide(match models.Match) (winner, loser uint) {
	if match.WentToPenalties && match.HomePenalties != match.AwayPenalties {
		if match.HomePenalties > match.AwayPenalties {
			return match.HomeTeamID, match.AwayTeamID
		}
		return match.AwayTeamID, match.HomeTeamID
	}
	switch {
	case match.HomeScore > match.AwayScore:
		return match.HomeTeamID, match.AwayTeamID
	case match.AwayScore > match.HomeScore:
		return match.AwayTeamID, match.HomeTeamID
	default:
		return 0, 0
	}
}

func nameOf(match models.Match, teamID uint) string {
	if match.HomeTeamID == teamID {
		return match.HomeTeam.Name
	}
	if match.AwayTeamID == teamID {
		return match.AwayTeam.Name
	}
	return ""
}

// ToPodiumResponse maps the podium for the API, or nil when nothing is decided.
func ToPodiumResponse(podium Podium) *dtos.PodiumResponse {
	if !podium.Decided() {
		return nil
	}
	return &dtos.PodiumResponse{
		ChampionID:   podium.ChampionID,
		ChampionName: podium.ChampionName,
		RunnerUpID:   podium.RunnerUpID,
		RunnerUpName: podium.RunnerUpName,
		ThirdID:      podium.ThirdID,
		ThirdName:    podium.ThirdName,
	}
}
