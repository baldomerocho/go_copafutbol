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
)

type SuspensionHandler struct{}

// List godoc
// @Summary List suspensions
// @Description Sanctions filtered by tournament, team, player or active state.
// @Tags suspensions
// @Produce  json
// @Param id path int false "Tournament ID (public route)"
// @Param tournament_id query int false "Tournament ID"
// @Param team_id query int false "Team ID"
// @Param player_id query int false "Player ID"
// @Param active query bool false "Only active suspensions (defaults to true on the public route)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.SuspensionResponse]
// @Router /public/tournaments/{id}/suspensions [get]
func (h *SuspensionHandler) List(c echo.Context) error {
	query := db.DB.Preload("Player")

	// The public route carries the tournament in the path; the staff route uses a filter.
	tournamentID := c.Param("id")
	if tournamentID == "" {
		tournamentID = c.QueryParam("tournament_id")
	}
	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}

	if playerID := c.QueryParam("player_id"); playerID != "" {
		query = query.Where("player_id = ?", playerID)
	}
	if teamID := c.QueryParam("team_id"); teamID != "" {
		query = query.Where("player_id IN (SELECT player_id FROM team_players WHERE team_id = ? AND deleted_at IS NULL)", teamID)
	}

	switch c.QueryParam("active") {
	case "true":
		query = query.Where("is_active = ?", true)
	case "false":
		query = query.Where("is_active = ?", false)
	default:
		// Anonymous visitors only ever see who is currently unavailable.
		if !isStaffOrAdmin(c) {
			query = query.Where("is_active = ?", true)
		}
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.Suspension{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch suspensions", nil))
	}

	var suspensions []models.Suspension
	if err := query.Order("created_at desc").Find(&suspensions).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch suspensions", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(hydrateSuspensions(suspensions),
		"Suspensions fetched successfully", finishPaging(meta, paging, len(suspensions))))
}

// Update godoc
// @Summary Update a suspension
// @Description Serve a match, extend the sanction or lift it (Admin/Staff only)
// @Tags suspensions
// @Accept  json
// @Produce  json
// @Param id path int true "Suspension ID"
// @Param suspension body dtos.SuspensionUpdateRequest true "Suspension data"
// @Success 200 {object} dtos.BaseResponse[dtos.SuspensionResponse]
// @Security Bearer
// @Router /staff/suspensions/{id} [patch]
func (h *SuspensionHandler) Update(c echo.Context) error {
	var suspension models.Suspension
	if err := db.DB.Preload("Player").First(&suspension, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Suspension not found", nil))
	}

	req := new(dtos.SuspensionUpdateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	before := suspension
	if req.MatchesCount != nil {
		suspension.MatchesCount = *req.MatchesCount
	}
	if req.MatchesServed != nil {
		suspension.MatchesServed = *req.MatchesServed
	}
	if req.IsActive != nil {
		suspension.IsActive = *req.IsActive
	}
	// A sanction closes itself once every match has been served.
	if suspension.MatchesServed >= suspension.MatchesCount {
		suspension.IsActive = false
	}

	if err := db.DB.Save(&suspension).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update suspension", nil))
	}

	utils.LogAction(currentUserID(c), "UPDATE_SUSPENSION", "Suspension", suspension.ID, before, suspension)

	if before.IsActive && !suspension.IsActive {
		notifySuspensionLifted(suspension)
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(hydrateSuspension(suspension), "Suspension updated successfully", nil))
}

// hydrateSuspensions fills in player and team names, which the model does not carry.
func hydrateSuspensions(suspensions []models.Suspension) []dtos.SuspensionResponse {
	out := make([]dtos.SuspensionResponse, len(suspensions))
	for i, s := range suspensions {
		out[i] = hydrateSuspension(s)
	}
	return out
}

func hydrateSuspension(s models.Suspension) dtos.SuspensionResponse {
	res := mappers.ToSuspensionResponse(s)

	if team, ok := squadOf(s.PlayerID, s.TournamentID); ok {
		res.TeamID = team.ID
		res.TeamName = team.Name
	}
	return res
}

// squadOf finds which squad a player represents in a tournament. A person can sit
// on several rosters, so the tournament is what narrows it to one.
func squadOf(playerID, tournamentID uint) (models.Team, bool) {
	var team models.Team
	err := db.DB.
		Joins("JOIN team_players tp ON tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Where("tp.player_id = ? AND teams.tournament_id = ?", playerID, tournamentID).
		First(&team).Error
	return team, err == nil
}

func notifySuspensionLifted(s models.Suspension) {
	var player models.Player
	if err := db.DB.First(&player, s.PlayerID).Error; err != nil {
		return
	}
	team, ok := squadOf(s.PlayerID, s.TournamentID)
	if !ok {
		return
	}
	notifications.GlobalService.Notify(team.ManagerID,
		fmt.Sprintf("La sanción de %s fue levantada. Ya puede ser alineado.", player.Name))
}
