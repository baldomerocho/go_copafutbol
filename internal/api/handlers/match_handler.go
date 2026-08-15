package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/cache"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	tsvc "github.com/baldomerocho/copafutbol/internal/services/tournament"
	"github.com/baldomerocho/copafutbol/internal/utils"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type MatchHandler struct{}

// isFieldOccupied reports whether the field already hosts a live or scheduled match
// overlapping the window that starts at startTime. Pass excludeMatchID to skip a
// match from the check when rescheduling it.
func isFieldOccupied(fieldID uint, startTime time.Time, duration time.Duration, excludeMatchID uint) (bool, error) {
	query := db.DB.Model(&models.Match{}).
		Where("field_id = ?", fieldID).
		Where("status NOT IN (?, ?)", models.MatchFinished, models.MatchCanceled).
		Where("estimated_start_time < ? AND estimated_start_time + (? * interval '1 minute') > ?",
			startTime.Add(duration), duration.Minutes(), startTime)

	if excludeMatchID != 0 {
		query = query.Where("id <> ?", excludeMatchID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Create godoc
// @Summary Schedule a match
// @Description Create a new match record (Admin/Staff only)
// @Tags matches
// @Accept  json
// @Produce  json
// @Param match body dtos.MatchRequest true "Match data"
// @Success 201 {object} dtos.BaseResponse[dtos.MatchResponse]
// @Security Bearer
// @Router /staff/matches [post]
func (h *MatchHandler) Create(c echo.Context) error {
	req := new(dtos.MatchRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if req.HomeTeamID == req.AwayTeamID {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "A team cannot play against itself", nil))
	}

	var tournament models.Tournament
	if err := db.DB.First(&tournament, req.TournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	match := mappers.ToMatchModel(*req)

	if match.FieldID != nil && *match.FieldID != 0 {
		occupied, err := isFieldOccupied(*match.FieldID, match.EstimatedStartTime, tournament.MatchDuration(), 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not validate field availability", nil))
		}
		if occupied {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Field is already occupied at this time", nil))
		}
	}

	if err := db.DB.Create(&match).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not schedule match", nil))
	}

	utils.LogAction(currentUserID(c), "CREATE_MATCH", "Match", match.ID, nil, match)

	db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").First(&match, match.ID)

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToMatchResponse(match), "Match scheduled successfully", nil))
}

// Update godoc
// @Summary Update match details
// @Description Update score, status, venue or kickoff time. Finishing a match serves pending suspensions.
// @Tags matches
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param match body dtos.MatchUpdateRequest true "Update data"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchResponse]
// @Security Bearer
// @Router /staff/matches/{id} [patch]
func (h *MatchHandler) Update(c echo.Context) error {
	var match models.Match
	if err := db.DB.First(&match, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	req := new(dtos.MatchUpdateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var tournament models.Tournament
	db.DB.First(&tournament, match.TournamentID)

	before := match
	wasFinished := match.Status == models.MatchFinished

	// Only a change of slot can create a clash. Recording a result must never be
	// refused because of one, since the match has already been played.
	rescheduled := req.EstimatedStartTime != nil || req.FieldID != nil

	if req.EstimatedStartTime != nil {
		match.EstimatedStartTime = *req.EstimatedStartTime
	}
	if req.FieldID != nil {
		match.FieldID = req.FieldID
	}
	if req.ActualStartTime != nil {
		match.ActualStartTime = req.ActualStartTime
	}
	if req.Status != "" {
		match.Status = req.Status
	}
	if req.ExtraMinutes != nil {
		match.ExtraMinutes = *req.ExtraMinutes
	}
	if req.HomeScore != nil {
		match.HomeScore = *req.HomeScore
	}
	if req.AwayScore != nil {
		match.AwayScore = *req.AwayScore
	}
	if req.WentToExtraTime != nil {
		match.WentToExtraTime = *req.WentToExtraTime
	}
	if req.WentToPenalties != nil {
		match.WentToPenalties = *req.WentToPenalties
	}
	if req.HomePenalties != nil {
		match.HomePenalties = *req.HomePenalties
	}
	if req.AwayPenalties != nil {
		match.AwayPenalties = *req.AwayPenalties
	}

	// A shootout that ends level decided nothing, and recording one on a group match
	// would silently do nothing: only ties need a winner.
	if match.WentToPenalties {
		if match.Stage == models.StageGroup {
			return c.JSON(http.StatusBadRequest,
				dtos.NewResponse[interface{}](nil, "Only knockout matches are decided by a shootout", nil))
		}
		if match.HomePenalties == match.AwayPenalties {
			return c.JSON(http.StatusBadRequest,
				dtos.NewResponse[interface{}](nil, "A shootout has to produce a winner", nil))
		}
	}

	// Starting a match stamps the kickoff time when the caller did not supply one.
	if match.Status == models.MatchLive && match.ActualStartTime == nil {
		now := time.Now()
		match.ActualStartTime = &now
	}

	if rescheduled && match.FieldID != nil && *match.FieldID != 0 {
		occupied, err := isFieldOccupied(*match.FieldID, match.EstimatedStartTime, tournament.MatchDuration(), match.ID)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not validate field availability", nil))
		}
		if occupied {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Field is already occupied at this time", nil))
		}
	}

	if err := db.DB.Save(&match).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update match", nil))
	}

	// A sanction is served the moment the team plays without the player.
	if !wasFinished && match.Status == models.MatchFinished {
		serveSuspensions(match)
		notifyResult(match)
	}

	invalidateTournament(c.Request().Context(), match.TournamentID)
	utils.LogAction(currentUserID(c), "UPDATE_MATCH", "Match", match.ID, before, match)

	db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").First(&match, match.ID)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponse(match), "Match updated successfully", nil))
}

// Delete godoc
// @Summary Delete a match
// @Description Delete a match along with its events and lineups (Admin/Staff only)
// @Tags matches
// @Produce  json
// @Param id path int true "Match ID"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchResponse]
// @Security Bearer
// @Router /staff/matches/{id} [delete]
func (h *MatchHandler) Delete(c echo.Context) error {
	var match models.Match
	if err := db.DB.First(&match, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("match_id = ?", match.ID).Delete(&models.MatchEvent{}).Error; err != nil {
			return err
		}
		if err := tx.Where("match_id = ?", match.ID).Delete(&models.MatchLineup{}).Error; err != nil {
			return err
		}
		return tx.Delete(&match).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete match", nil))
	}

	invalidateTournament(c.Request().Context(), match.TournamentID)
	utils.LogAction(currentUserID(c), "DELETE_MATCH", "Match", match.ID, match, nil)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponse(match), "Match deleted successfully", nil))
}

// GetAll godoc
// @Summary List matches
// @Description Get a list of matches with optional filters
// @Tags matches
// @Produce  json
// @Param id path int false "Tournament ID (tournament-scoped route)"
// @Param tournament_id query int false "Tournament ID"
// @Param team_id query int false "Team ID"
// @Param group_id query int false "Group ID"
// @Param stage query string false "Match stage"
// @Param status query string false "Match status (live, finished, upcoming, canceled)"
// @Param limit query int false "Maximum rows to return"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches [get]
func (h *MatchHandler) GetAll(c echo.Context) error {
	query := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Preload("Group")

	// The tournament-scoped route carries the id in the path.
	tournamentID := c.Param("id")
	if tournamentID == "" {
		tournamentID = c.QueryParam("tournament_id")
	}
	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}

	if teamID := c.QueryParam("team_id"); teamID != "" {
		query = query.Where("home_team_id = ? OR away_team_id = ?", teamID, teamID)
	}
	if groupID := c.QueryParam("group_id"); groupID != "" {
		query = query.Where("group_id = ?", groupID)
	}
	if stage := c.QueryParam("stage"); stage != "" {
		query = query.Where("stage = ?", stage)
	}

	switch c.QueryParam("status") {
	case "":
	case "live":
		query = query.Where("status = ?", models.MatchLive)
	case "finished":
		query = query.Where("status = ?", models.MatchFinished)
	case "upcoming":
		query = query.Where("status IN (?, ?)", models.MatchScheduled, models.MatchRescheduled)
	case "canceled":
		query = query.Where("status = ?", models.MatchCanceled)
	default:
		query = query.Where("status = ?", c.QueryParam("status"))
	}

	if limit := c.QueryParam("limit"); limit != "" {
		var n int
		if _, err := fmt.Sscanf(limit, "%d", &n); err == nil && n > 0 {
			query = query.Limit(n)
		}
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.Match{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch matches", nil))
	}

	// Results read newest first, fixtures read next first. Without the switch a
	// caller asking for the latest results gets the oldest ones.
	order := "estimated_start_time asc, id asc"
	if c.QueryParam("order") == "desc" {
		order = "estimated_start_time desc, id desc"
	}

	var matches []models.Match
	if err := query.Order(order).Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch matches", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches),
		"Matches fetched successfully", finishPaging(meta, paging, len(matches))))
}

// GetByID godoc
// @Summary Get match details
// @Description Get full details of a match including events and lineups
// @Tags matches
// @Produce  json
// @Param id path int true "Match ID"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchDetailsResponse]
// @Router /public/matches/{id} [get]
func (h *MatchHandler) GetByID(c echo.Context) error {
	var match models.Match
	err := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Preload("Group").
		Preload("Events", func(d *gorm.DB) *gorm.DB { return d.Order("minute asc, id asc") }).
		Preload("Lineups").
		First(&match, c.Param("id")).Error
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	details := dtos.MatchDetailsResponse{
		Match:   mappers.ToMatchResponse(match),
		Events:  buildEventResponses(match.Events),
		Lineups: buildLineupResponses(match.TournamentID, match.Lineups),
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(details, "Match details fetched successfully", nil))
}

// GetStandings godoc
// @Summary Get tournament standings
// @Description Calculate the standings table using the tournament's own point values and tiebreakers
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[dtos.StandingsResponse]
// @Router /public/tournaments/{id}/standings [get]
func (h *MatchHandler) GetStandings(c echo.Context) error {
	tournamentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid tournament id", nil))
	}

	// A table is a full sweep of the tournament's finished matches and their
	// events, so it is worth caching. Anything that can change it calls
	// invalidateTournament, which drops the whole prefix.
	response, err := cache.Remember(c.Request().Context(),
		tournamentCacheKey(uint(tournamentID), "standings"),
		2*time.Minute,
		func() (dtos.StandingsResponse, error) {
			var tournament models.Tournament
			err := db.DB.Preload("Teams").
				Preload("Groups", func(d *gorm.DB) *gorm.DB { return d.Order("name asc") }).
				Preload("Groups.Teams").
				First(&tournament, tournamentID).Error
			if err != nil {
				return dtos.StandingsResponse{}, err
			}

			return dtos.StandingsResponse{
				TournamentID:   tournament.ID,
				TournamentName: tournament.Name,
				Type:           tournament.Type,
				Tiebreakers:    tournament.TiebreakerList(),
				PointsWin:      tournament.PointsWin,
				PointsDraw:     tournament.PointsDraw,
				Groups:         tsvc.Tables(tournament),
			}, nil
		})
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Standings calculated successfully", nil))
}

// tournamentCacheKey namespaces every derived value by tournament, so one
// tournament's activity never evicts another's.
func tournamentCacheKey(tournamentID uint, kind string) string {
	return fmt.Sprintf("tournament:%d:%s", tournamentID, kind)
}

// invalidateTournament drops everything derived from a tournament's results. Call
// it after anything that can move a table: a score, an event, a finished match.
func invalidateTournament(ctx context.Context, tournamentID uint) {
	cache.Forget(ctx, fmt.Sprintf("tournament:%d:", tournamentID))
}

// GetBracket godoc
// @Summary Get the knockout bracket
// @Description Knockout matches grouped by stage, earliest round first
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.BracketRound]
// @Router /public/tournaments/{id}/bracket [get]
func (h *MatchHandler) GetBracket(c echo.Context) error {
	var matches []models.Match
	err := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").
		Where("tournament_id = ? AND stage <> ?", c.Param("id"), models.StageGroup).
		Order("estimated_start_time asc, id asc").
		Find(&matches).Error
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch the bracket", nil))
	}

	labels := map[models.MatchStage]string{
		models.StageRoundOf32:  "Dieciseisavos",
		models.StageRoundOf16:  "Octavos de final",
		models.StageQuarter:    "Cuartos de final",
		models.StageSemi:       "Semifinal",
		models.StageThirdPlace: "Tercer lugar",
		models.StageFinal:      "Final",
	}

	byStage := map[models.MatchStage][]models.Match{}
	for _, m := range matches {
		byStage[m.Stage] = append(byStage[m.Stage], m)
	}

	rounds := []dtos.BracketRound{}
	for _, stage := range models.KnockoutStageOrder {
		stageMatches, ok := byStage[stage]
		if !ok {
			continue
		}
		rounds = append(rounds, dtos.BracketRound{
			Stage:   string(stage),
			Label:   labels[stage],
			Matches: mappers.ToMatchResponseList(stageMatches),
		})
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(rounds, "Bracket fetched successfully", nil))
}

// GenerateFixtures godoc
// @Summary Generate the tournament calendar
// @Description Build a round-robin calendar honouring the tournament's scheduling rules (Admin/Staff only)
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/generate-fixtures [post]
func (h *MatchHandler) GenerateFixtures(c echo.Context) error {
	var tournament models.Tournament
	err := db.DB.Preload("Teams").
		Preload("Groups", func(d *gorm.DB) *gorm.DB { return d.Order("name asc") }).
		Preload("Groups.Teams").
		First(&tournament, c.Param("id")).Error
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	var playedCount int64
	db.DB.Model(&models.Match{}).
		Where("tournament_id = ? AND status <> ?", tournament.ID, models.MatchScheduled).
		Count(&playedCount)
	if playedCount > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil,
			"There are matches already played or in progress. Clear the fixture before regenerating it.", nil))
	}

	var fields []models.Field
	db.DB.Order("id asc").Find(&fields)
	if len(fields) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "No fields available to assign", nil))
	}

	if len(tsvc.Brackets(tournament)) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil,
			"At least two teams must be enrolled, and every group needs at least two teams", nil))
	}

	generated := tsvc.BuildFixtures(tournament, fields)
	if len(generated) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "No matches could be generated", nil))
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Replace any previous, still-untouched calendar.
		if err := tx.Where("tournament_id = ? AND status = ?", tournament.ID, models.MatchScheduled).
			Delete(&models.Match{}).Error; err != nil {
			return err
		}
		return tx.Create(&generated).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save fixtures", nil))
	}

	utils.LogAction(currentUserID(c), "GENERATE_FIXTURES", "Tournament", tournament.ID, nil,
		fmt.Sprintf("%d matches generated", len(generated)))

	notifyFixtures(tournament)

	return c.JSON(http.StatusOK, dtos.NewResponse(reloadMatches(generated),
		fmt.Sprintf("%d matches generated successfully", len(generated)), nil))
}

// ClearFixtures godoc
// @Summary Clear the tournament calendar
// @Description Delete every scheduled match that has not been played (Admin/Staff only)
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param stage query string false "Only clear this stage"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /staff/tournaments/{id}/fixtures [delete]
func (h *MatchHandler) ClearFixtures(c echo.Context) error {
	query := db.DB.Where("tournament_id = ? AND status = ?", c.Param("id"), models.MatchScheduled)
	if stage := c.QueryParam("stage"); stage != "" {
		query = query.Where("stage = ?", stage)
	}

	result := query.Delete(&models.Match{})
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not clear the calendar", nil))
	}

	utils.LogAction(currentUserID(c), "CLEAR_FIXTURES", "Tournament", 0, nil,
		fmt.Sprintf("%d matches deleted", result.RowsAffected))

	return c.JSON(http.StatusOK, dtos.NewResponse("OK",
		fmt.Sprintf("%d scheduled matches deleted", result.RowsAffected), nil))
}

// GenerateKnockout godoc
// @Summary Generate the knockout bracket
// @Description Seed the knockout round from the group standings, or advance the current round (Admin/Staff only)
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/generate-knockout [post]
func (h *MatchHandler) GenerateKnockout(c echo.Context) error {
	var tournament models.Tournament
	err := db.DB.Preload("Teams").
		Preload("Groups", func(d *gorm.DB) *gorm.DB { return d.Order("name asc") }).
		Preload("Groups.Teams").
		First(&tournament, c.Param("id")).Error
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	qualifiers, source, err := knockoutQualifiers(tournament)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, err.Error(), nil))
	}
	if len(qualifiers) < 2 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil,
			"Not enough qualified teams to build a bracket", nil))
	}

	stage := models.KnockoutStageFor(len(qualifiers))

	var alreadyThere int64
	db.DB.Model(&models.Match{}).
		Where("tournament_id = ? AND stage = ?", tournament.ID, stage).Count(&alreadyThere)
	if alreadyThere > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil,
			fmt.Sprintf("The %s round already exists", stage), nil))
	}

	var fields []models.Field
	db.DB.Order("id asc").Find(&fields)
	if len(fields) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "No fields available to assign", nil))
	}

	kickoff := tsvc.NextKnockoutDate(tournament)
	scheduler := tsvc.NewSlotScheduler(tournament, fields)

	// Standard bracket seeding: best against worst, so the top seeds meet last.
	var ties [][2]uint
	for i, j := 0, len(qualifiers)-1; i < j; i, j = i+1, j-1 {
		ties = append(ties, [2]uint{qualifiers[i], qualifiers[j]})
	}

	generated := scheduleTies(tournament, stage, ties, scheduler, kickoff)

	// The third-place match is played alongside the final, between the teams the
	// semi-finals eliminated.
	if stage == models.StageFinal && tournament.ThirdPlaceMatch {
		if losers := semiFinalLosers(tournament); len(losers) == 2 {
			slot, fieldID := scheduler.Next(kickoff)
			generated = append(generated, models.Match{
				TournamentID:       tournament.ID,
				Stage:              models.StageThirdPlace,
				Round:              1,
				HomeTeamID:         losers[0],
				AwayTeamID:         losers[1],
				FieldID:            &fieldID,
				EstimatedStartTime: slot,
				Status:             models.MatchScheduled,
			})
		}
	}

	if err := db.DB.Create(&generated).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save the bracket", nil))
	}

	utils.LogAction(currentUserID(c), "GENERATE_KNOCKOUT", "Tournament", tournament.ID, nil,
		fmt.Sprintf("%s: %d matches from %s", stage, len(generated), source))

	return c.JSON(http.StatusOK, dtos.NewResponse(reloadMatches(generated),
		fmt.Sprintf("%s generated with %d matches", stage, len(generated)), nil))
}

// knockoutTie folds the one or two legs of a pairing into the totals a winner is
// read from.
type knockoutTie struct {
	teams     [2]uint
	goals     map[uint]int // aggregate over both legs
	awayGoals map[uint]int // goals scored as the visiting side
	penalties map[uint]int // shootout, kept out of the aggregate
	shootout  bool
	legs      int
}

// tieWinners resolves a knockout round into the teams that go through. A single
// match is decided by its score; two legs are decided on aggregate. When the tie
// is still level the tournament's own chain decides — away goals, then whatever
// the organizer recorded for extra time and penalties.
func tieWinners(tournament models.Tournament, matches []models.Match) ([]uint, error) {
	// Both legs of a tie share the same pair of teams, so an order-independent key
	// groups them without needing a tie id on the row.
	order := []string{}
	ties := map[string]*knockoutTie{}

	for _, m := range matches {
		low, high := m.HomeTeamID, m.AwayTeamID
		if low > high {
			low, high = high, low
		}
		key := fmt.Sprintf("%d-%d", low, high)

		tie, ok := ties[key]
		if !ok {
			tie = &knockoutTie{
				teams:     [2]uint{low, high},
				goals:     map[uint]int{},
				awayGoals: map[uint]int{},
				penalties: map[uint]int{},
			}
			ties[key] = tie
			order = append(order, key)
		}

		tie.goals[m.HomeTeamID] += m.HomeScore
		tie.goals[m.AwayTeamID] += m.AwayScore
		tie.awayGoals[m.AwayTeamID] += m.AwayScore
		tie.legs++

		if m.WentToPenalties {
			tie.shootout = true
			tie.penalties[m.HomeTeamID] += m.HomePenalties
			tie.penalties[m.AwayTeamID] += m.AwayPenalties
		}
	}

	winners := make([]uint, 0, len(order))
	for _, key := range order {
		winner, err := resolveTie(tournament, ties[key])
		if err != nil {
			return nil, err
		}
		winners = append(winners, winner)
	}

	return winners, nil
}

// resolveTie applies the aggregate first and then the tournament's chain.
func resolveTie(tournament models.Tournament, tie *knockoutTie) (uint, error) {
	first, second := tie.teams[0], tie.teams[1]

	if tie.goals[first] != tie.goals[second] {
		if tie.goals[first] > tie.goals[second] {
			return first, nil
		}
		return second, nil
	}

	for _, rule := range tournament.KnockoutTiebreakList() {
		switch rule {
		case models.KnockoutAwayGoals:
			// Only meaningful over two legs; a single match has no away leg to compare.
			if tie.legs < 2 {
				continue
			}
			if tie.awayGoals[first] != tie.awayGoals[second] {
				if tie.awayGoals[first] > tie.awayGoals[second] {
					return first, nil
				}
				return second, nil
			}

		case models.KnockoutPenalties:
			if tie.shootout && tie.penalties[first] != tie.penalties[second] {
				if tie.penalties[first] > tie.penalties[second] {
					return first, nil
				}
				return second, nil
			}

		case models.KnockoutExtraTime:
			// Extra time is played into the score itself, so if the aggregate is
			// still level either it was not played or it settled nothing.
			continue

		case models.KnockoutFairPlay:
			if winner := cleanerSide(tournament.ID, tie.teams); winner != 0 {
				return winner, nil
			}

		case models.KnockoutHigherSeed:
			if winner := betterSeed(tournament, tie.teams); winner != 0 {
				return winner, nil
			}
		}
	}

	return 0, fmt.Errorf("a tie ended level on aggregate (%d-%d) and none of the tournament's tiebreaks resolved it — record extra time or a shootout",
		tie.goals[first], tie.goals[second])
}

// betterSeed returns whichever team finished higher in the group phase, or 0 when
// neither appears in the tables or both sit in the same position. Teams from
// different groups are compared by the place they took in their own group, which is
// the convention when a cup seeds its bracket from several groups.
func betterSeed(tournament models.Tournament, teams [2]uint) uint {
	place := map[uint]int{}

	for _, table := range tsvc.Tables(tournament) {
		for _, entry := range table.Entries {
			for _, teamID := range teams {
				if entry.TeamID == teamID {
					place[teamID] = entry.Position
				}
			}
		}
	}

	first, second := place[teams[0]], place[teams[1]]
	if first == 0 || second == 0 || first == second {
		return 0
	}
	if first < second {
		return teams[0]
	}
	return teams[1]
}

// cleanerSide returns whichever team collected fewer disciplinary points in the
// tournament, or 0 when they are equally clean.
func cleanerSide(tournamentID uint, teams [2]uint) uint {
	points := map[uint]int{}

	for _, teamID := range teams {
		var yellows, reds int64
		db.DB.Model(&models.MatchEvent{}).
			Joins("JOIN matches ON matches.id = match_events.match_id").
			Where("matches.tournament_id = ? AND match_events.team_id = ? AND match_events.type = ?",
				tournamentID, teamID, models.EventYellowCard).
			Count(&yellows)
		db.DB.Model(&models.MatchEvent{}).
			Joins("JOIN matches ON matches.id = match_events.match_id").
			Where("matches.tournament_id = ? AND match_events.team_id = ? AND match_events.type = ?",
				tournamentID, teamID, models.EventRedCard).
			Count(&reds)

		points[teamID] = int(yellows) + int(reds)*3
	}

	switch {
	case points[teams[0]] < points[teams[1]]:
		return teams[0]
	case points[teams[1]] < points[teams[0]]:
		return teams[1]
	default:
		return 0
	}
}

// scheduleTies turns pairings into matches, laying out a second leg with the
// venues swapped when the tournament plays two-legged ties.
func scheduleTies(tournament models.Tournament, stage models.MatchStage, ties [][2]uint,
	scheduler *tsvc.SlotScheduler, kickoff time.Time) []models.Match {

	legs := tournament.KnockoutLegs
	if legs < 1 || legs > 2 {
		legs = 1
	}
	// The final is always a single match, whatever the rest of the bracket does.
	if stage == models.StageFinal {
		legs = 1
	}

	var generated []models.Match
	for leg := 1; leg <= legs; leg++ {
		legDate := kickoff
		if leg > 1 {
			legDate = kickoff.AddDate(0, 0, tsvc.DaysBetweenRounds(tournament))
			scheduler.Reset()
		}

		for _, tie := range ties {
			home, away := tie[0], tie[1]
			if leg == 2 {
				home, away = away, home
			}

			slot, fieldID := scheduler.Next(legDate)
			generated = append(generated, models.Match{
				TournamentID:       tournament.ID,
				Stage:              stage,
				Round:              leg,
				HomeTeamID:         home,
				AwayTeamID:         away,
				FieldID:            &fieldID,
				EstimatedStartTime: slot,
				Status:             models.MatchScheduled,
			})
		}
	}

	return generated
}

// semiFinalLosers returns the two teams the semi-finals knocked out. It resolves
// each tie the same way the bracket does, so a two-legged semi yields one loser,
// not one per leg.
func semiFinalLosers(tournament models.Tournament) []uint {
	var matches []models.Match
	db.DB.Where("tournament_id = ? AND stage = ? AND status = ?",
		tournament.ID, models.StageSemi, models.MatchFinished).
		Order("id asc").Find(&matches)

	winners, err := tieWinners(tournament, matches)
	if err != nil {
		return nil
	}

	won := make(map[uint]bool, len(winners))
	for _, id := range winners {
		won[id] = true
	}

	var losers []uint
	seen := map[uint]bool{}
	for _, m := range matches {
		for _, id := range []uint{m.HomeTeamID, m.AwayTeamID} {
			if !won[id] && !seen[id] {
				seen[id] = true
				losers = append(losers, id)
			}
		}
	}
	return losers
}

// reloadMatches re-reads freshly created matches with their relations, so the
// response carries team, field and group names instead of bare ids.
func reloadMatches(created []models.Match) []dtos.MatchResponse {
	ids := make([]uint, len(created))
	for i, m := range created {
		ids[i] = m.ID
	}

	var matches []models.Match
	db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Preload("Group").
		Where("id IN ?", ids).
		Order("estimated_start_time asc, id asc").
		Find(&matches)

	return mappers.ToMatchResponseList(matches)
}

// knockoutQualifiers returns the team IDs that make up the next knockout round,
// already ordered by seed. It advances the bracket when a knockout round is
// already finished, and otherwise seeds from the group stage.
func knockoutQualifiers(tournament models.Tournament) ([]uint, string, error) {
	// If a knockout round is fully played, the winners make up the next one.
	for i := len(models.KnockoutStageOrder) - 1; i >= 0; i-- {
		stage := models.KnockoutStageOrder[i]
		if stage == models.StageThirdPlace {
			continue
		}

		var matches []models.Match
		db.DB.Where("tournament_id = ? AND stage = ?", tournament.ID, stage).
			Order("id asc").Find(&matches)
		if len(matches) == 0 {
			continue
		}
		if stage == models.StageFinal {
			return nil, "", fmt.Errorf("the tournament already has a final")
		}

		for _, m := range matches {
			if m.Status != models.MatchFinished {
				return nil, "", fmt.Errorf("the %s round is not finished yet", stage)
			}
		}

		winners, err := tieWinners(tournament, matches)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", stage, err)
		}
		return winners, string(stage) + " winners", nil
	}

	// Otherwise seed from the group stage: every group's 1st, then every 2nd, and so on.
	tables := tsvc.Tables(tournament)
	advancing := tournament.AdvancingCount
	if advancing <= 0 {
		advancing = 2
	}

	var seeds []uint
	for position := 0; position < advancing; position++ {
		for _, table := range tables {
			if position < len(table.Entries) {
				seeds = append(seeds, table.Entries[position].TeamID)
			}
		}
	}

	if len(seeds)%2 != 0 {
		seeds = seeds[:len(seeds)-1]
	}
	return seeds, "group standings", nil
}

// GetPlayerStats godoc
// @Summary Get player statistics
// @Description Top scorers and card leaders of a tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param limit query int false "Maximum rows to return"
// @Success 200 {object} dtos.BaseResponse[[]dtos.PlayerStatsResponse]
// @Router /public/tournaments/{id}/player-stats [get]
func (h *MatchHandler) GetPlayerStats(c echo.Context) error {
	tournamentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid tournament id", nil))
	}

	filter := playerStatsFilter{}
	if teamID, err := strconv.ParseUint(c.QueryParam("team_id"), 10, 64); err == nil {
		filter.TeamID = uint(teamID)
	}
	if limit, err := strconv.Atoi(c.QueryParam("limit")); err == nil && limit > 0 {
		filter.Limit = limit
	}

	stats := playerStats(uint(tournamentID), filter)

	return c.JSON(http.StatusOK, dtos.NewResponse(stats, "Player stats fetched successfully", nil))
}

// serveSuspensions credits one served match to every active sanction of the two
// teams that just played.
func serveSuspensions(match models.Match) {
	var suspensions []models.Suspension
	db.DB.Where(`tournament_id = ? AND is_active = ?
		AND player_id IN (SELECT player_id FROM team_players WHERE team_id IN (?, ?) AND deleted_at IS NULL)`,
		match.TournamentID, true, match.HomeTeamID, match.AwayTeamID).
		Find(&suspensions)

	for _, s := range suspensions {
		s.MatchesServed++
		if s.MatchesServed >= s.MatchesCount {
			s.IsActive = false
		}
		db.DB.Save(&s)
	}
}

func notifyFixtures(tournament models.Tournament) {
	message := fmt.Sprintf("Calendario generado para %s. ¡Revisa tus fechas!", tournament.Name)
	notified := map[uint]bool{}

	for _, team := range tournament.Teams {
		if team.ManagerID != 0 && !notified[team.ManagerID] {
			notified[team.ManagerID] = true
			notifications.GlobalService.Notify(team.ManagerID, message)
		}
	}
}

func notifyResult(match models.Match) {
	var home, away models.Team
	if db.DB.First(&home, match.HomeTeamID).Error != nil {
		return
	}
	if db.DB.First(&away, match.AwayTeamID).Error != nil {
		return
	}

	message := fmt.Sprintf("Resultado final: %s %d - %d %s",
		home.Name, match.HomeScore, match.AwayScore, away.Name)

	notifications.GlobalService.Notify(home.ManagerID, message)
	if away.ManagerID != home.ManagerID {
		notifications.GlobalService.Notify(away.ManagerID, message)
	}
}
