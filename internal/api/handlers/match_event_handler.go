package handlers

import (
	"fmt"
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/baldomerocho/copafutbol/internal/utils"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type MatchEventHandler struct{}

// List godoc
// @Summary List the events of a match
// @Description Timeline of goals, cards, fouls and fines
// @Tags matches
// @Produce  json
// @Param id path int true "Match ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchEventResponse]
// @Security Bearer
// @Router /manager/matches/{id}/events [get]
func (h *MatchEventHandler) List(c echo.Context) error {
	var events []models.MatchEvent
	if err := db.DB.Where("match_id = ?", c.Param("id")).
		Order("minute asc, id asc").Find(&events).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch events", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildEventResponses(events), "Events fetched successfully", nil))
}

// Create godoc
// @Summary Register a match event
// @Description Register a goal, card, foul or fine. Goals update the score and cards may create a suspension.
// @Tags matches
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param event body dtos.MatchEventRequest true "Event data"
// @Success 201 {object} dtos.BaseResponse[dtos.MatchEventResponse]
// @Security Bearer
// @Router /staff/matches/{id}/events [post]
func (h *MatchEventHandler) Create(c echo.Context) error {
	req := new(dtos.MatchEventRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var match models.Match
	if err := db.DB.Preload("Tournament").First(&match, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}
	if match.Tournament == nil {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "The match has no tournament attached", nil))
	}

	if req.TeamID != match.HomeTeamID && req.TeamID != match.AwayTeamID {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "That team does not play this match", nil))
	}
	if req.PlayerID != nil {
		var count int64
		db.DB.Model(&models.TeamPlayer{}).Where("player_id = ? AND team_id = ?", *req.PlayerID, req.TeamID).Count(&count)
		if count == 0 {
			return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "That player does not belong to the team", nil))
		}
	}

	event := mappers.ToMatchEventModel(*req)
	event.MatchID = match.ID

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
		// A goal is only real once the scoreboard reflects it.
		return applyGoal(tx, &match, event, 1)
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not register event", nil))
	}

	if suspension := evaluateSuspension(match, event); suspension != nil {
		db.DB.Create(suspension)
		notifySuspension(*suspension, event)
	}

	invalidateTournament(c.Request().Context(), match.TournamentID)
	utils.LogAction(currentUserID(c), "CREATE_MATCH_EVENT", "MatchEvent", event.ID, nil, event)
	notifyEvent(match, event)

	return c.JSON(http.StatusCreated, dtos.NewResponse(buildEventResponse(event), "Event registered successfully", nil))
}

// Delete godoc
// @Summary Delete a match event
// @Description Remove an event, reverting the score and any suspension it created (Admin/Staff only)
// @Tags matches
// @Produce  json
// @Param id path int true "Match ID"
// @Param event_id path int true "Event ID"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchEventResponse]
// @Security Bearer
// @Router /staff/matches/{id}/events/{event_id} [delete]
func (h *MatchEventHandler) Delete(c echo.Context) error {
	var event models.MatchEvent
	if err := db.DB.Where("id = ? AND match_id = ?", c.Param("event_id"), c.Param("id")).First(&event).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Event not found", nil))
	}

	var match models.Match
	if err := db.DB.First(&match, event.MatchID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	var paidFine int64
	db.DB.Model(&models.Payment{}).
		Where("match_event_id = ? AND status = ?", event.ID, models.PaymentApproved).
		Count(&paidFine)
	if paidFine > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "The fine for this event was already paid", nil))
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := applyGoal(tx, &match, event, -1); err != nil {
			return err
		}
		// Drop the sanction this event triggered, if it is still unserved.
		if err := tx.Where("match_event_id = ? AND matches_served = 0", event.ID).
			Delete(&models.Suspension{}).Error; err != nil {
			return err
		}
		return tx.Delete(&event).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete event", nil))
	}

	invalidateTournament(c.Request().Context(), match.TournamentID)
	utils.LogAction(currentUserID(c), "DELETE_MATCH_EVENT", "MatchEvent", event.ID, event, nil)

	return c.JSON(http.StatusOK, dtos.NewResponse(buildEventResponse(event), "Event deleted successfully", nil))
}

// applyGoal moves the scoreboard by delta for whichever side the event credits.
// An own goal credits the opponent, which is why the scoring team is derived from
// the event rather than taken as given. Scores are stored on the match so listings
// stay cheap; the events remain the source of truth.
func applyGoal(tx *gorm.DB, match *models.Match, event models.MatchEvent, delta int) error {
	scores, creditsOpponent := event.Type.Scores()
	if !scores {
		return nil
	}

	credited := event.TeamID
	if creditsOpponent {
		if credited == match.HomeTeamID {
			credited = match.AwayTeamID
		} else {
			credited = match.HomeTeamID
		}
	}

	if credited == match.HomeTeamID {
		match.HomeScore = maxInt(0, match.HomeScore+delta)
		return tx.Model(match).Update("home_score", match.HomeScore).Error
	}
	match.AwayScore = maxInt(0, match.AwayScore+delta)
	return tx.Model(match).Update("away_score", match.AwayScore).Error
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// evaluateSuspension applies the tournament's discipline rules to a new event and
// returns the sanction it triggers, or nil when it triggers none.
func evaluateSuspension(match models.Match, event models.MatchEvent) *models.Suspension {
	if event.PlayerID == nil || match.Tournament == nil {
		return nil
	}
	tournament := *match.Tournament

	switch event.Type {
	case models.EventRedCard:
		games := tournament.RedSuspensionGames
		if games <= 0 {
			games = 1
		}
		return &models.Suspension{
			PlayerID:     *event.PlayerID,
			MatchEventID: event.ID,
			TournamentID: match.TournamentID,
			Reason:       "Tarjeta roja",
			MatchesCount: games,
			IsActive:     true,
		}

	case models.EventYellowCard:
		threshold := tournament.YellowCardThreshold
		if threshold <= 0 {
			return nil
		}

		var yellowCount int64
		db.DB.Model(&models.MatchEvent{}).
			Joins("join matches on matches.id = match_events.match_id").
			Where("matches.tournament_id = ? AND match_events.player_id = ? AND match_events.type = ?",
				match.TournamentID, *event.PlayerID, models.EventYellowCard).
			Count(&yellowCount)

		// Suspend on every full multiple of the threshold, not just the first one.
		if int(yellowCount)%threshold != 0 {
			return nil
		}

		games := tournament.YellowSuspensionGames
		if games <= 0 {
			games = 1
		}
		return &models.Suspension{
			PlayerID:     *event.PlayerID,
			MatchEventID: event.ID,
			TournamentID: match.TournamentID,
			Reason:       fmt.Sprintf("Acumulación de %d tarjetas amarillas", yellowCount),
			MatchesCount: games,
			IsActive:     true,
		}
	}

	return nil
}

func notifySuspension(suspension models.Suspension, event models.MatchEvent) {
	var player models.Player
	if err := db.DB.First(&player, suspension.PlayerID).Error; err != nil {
		return
	}
	var team models.Team
	if err := db.DB.First(&team, event.TeamID).Error; err != nil {
		return
	}
	notifications.GlobalService.Notify(team.ManagerID, fmt.Sprintf(
		"%s queda suspendido por %d partido(s): %s",
		player.Name, suspension.MatchesCount, suspension.Reason))
}

func notifyEvent(match models.Match, event models.MatchEvent) {
	if event.Type == models.EventGoal || event.Type == models.EventFoul {
		return
	}
	var team models.Team
	if err := db.DB.First(&team, event.TeamID).Error; err != nil {
		return
	}

	label := map[models.MatchEventType]string{
		models.EventYellowCard: "tarjeta amarilla",
		models.EventRedCard:    "tarjeta roja",
		models.EventFine:       "multa",
	}[event.Type]
	if label == "" {
		label = string(event.Type)
	}

	notifications.GlobalService.Notify(team.ManagerID,
		fmt.Sprintf("Se registró una %s para %s al minuto %d.", label, team.Name, event.Minute))
}

// buildEventResponses fills in team and player names, which the event row itself
// does not carry.
func buildEventResponses(events []models.MatchEvent) []dtos.MatchEventResponse {
	out := make([]dtos.MatchEventResponse, 0, len(events))
	if len(events) == 0 {
		return out
	}

	teamIDs := make([]uint, 0, len(events))
	playerIDs := make([]uint, 0, len(events))
	for _, e := range events {
		teamIDs = append(teamIDs, e.TeamID)
		if e.PlayerID != nil {
			playerIDs = append(playerIDs, *e.PlayerID)
		}
	}

	teamNames := map[uint]string{}
	var teams []models.Team
	db.DB.Where("id IN ?", teamIDs).Find(&teams)
	for _, t := range teams {
		teamNames[t.ID] = t.Name
	}

	playerNames := map[uint]string{}
	if len(playerIDs) > 0 {
		var players []models.Player
		db.DB.Where("id IN ?", playerIDs).Find(&players)
		for _, p := range players {
			playerNames[p.ID] = p.Name
		}
	}

	for _, e := range events {
		res := mappers.ToMatchEventResponse(e)
		res.TeamName = teamNames[e.TeamID]
		if e.PlayerID != nil {
			res.PlayerName = playerNames[*e.PlayerID]
		}
		out = append(out, res)
	}
	return out
}

func buildEventResponse(event models.MatchEvent) dtos.MatchEventResponse {
	responses := buildEventResponses([]models.MatchEvent{event})
	if len(responses) == 0 {
		return dtos.MatchEventResponse{}
	}
	return responses[0]
}
