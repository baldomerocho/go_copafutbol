package handlers

import (
	"net/http"

	"fmt"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/labstack/echo/v4"
)

type MatchEventHandler struct{}

// Create godoc
// @Summary Register a match event
// @Description Register a goal, card, foul or fine (Staff only)
// @Tags matches
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param event body dtos.MatchEventRequest true "Event data"
// @Success 201 {object} dtos.BaseResponse[dtos.MatchEventResponse]
// @Security Bearer
// @Router /staff/matches/{id}/events [post]
func (h *MatchEventHandler) Create(c echo.Context) error {
	matchID := c.Param("id")
	req := new(dtos.MatchEventRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var match models.Match
	if err := db.DB.Preload("Tournament").First(&match, matchID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	event := mappers.ToMatchEventModel(*req)
	event.MatchID = match.ID

	if err := db.DB.Create(&event).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not register event", nil))
	}

	// Suspension Logic
	if event.PlayerID != nil && (event.Type == models.EventRedCard || event.Type == models.EventYellowCard) {
		shouldSuspend := false
		reason := ""
		matchesCount := 1

		if event.Type == models.EventRedCard {
			shouldSuspend = true
			reason = "Red Card"
		} else if event.Type == models.EventYellowCard {
			var yellowCount int64
			db.DB.Model(&models.MatchEvent{}).
				Joins("join matches on matches.id = match_events.match_id").
				Where("matches.tournament_id = ? AND match_events.player_id = ? AND match_events.type = ?", match.TournamentID, event.PlayerID, models.EventYellowCard).
				Count(&yellowCount)

			if int(yellowCount) >= match.Tournament.YellowCardThreshold {
				shouldSuspend = true
				reason = "Yellow Card Accumulation"
			}
		}

		if shouldSuspend {
			suspension := models.Suspension{
				PlayerID:     *event.PlayerID,
				MatchEventID: event.ID,
				TournamentID: match.TournamentID,
				Reason:       reason,
				MatchesCount: matchesCount,
				IsActive:     true,
			}
			db.DB.Create(&suspension)
		}
	}

	// Notify Manager of the event (card, fine, etc.)
	if event.Type != models.EventGoal && event.Type != models.EventFoul {
		var team models.Team
		db.DB.First(&team, event.TeamID)
		msg := fmt.Sprintf("Evento registrado para tu equipo: %s en el minuto %d", event.Type, event.Minute)
		notifications.GlobalService.Notify(team.ManagerID, msg)
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToMatchEventResponse(event), "Event registered successfully", nil))
}
