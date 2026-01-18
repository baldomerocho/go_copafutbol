package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type LineupHandler struct{}

// SetPosition godoc
// @Summary Set player position for a match
// @Description Managers can define positions for their players in a specific match
// @Tags matches
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param team_id path int true "Team ID"
// @Param lineup body dtos.LineupRequest true "Lineup data"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /manager/matches/{id}/teams/{team_id}/lineup [post]
func (h *LineupHandler) SetPosition(c echo.Context) error {
	matchID := c.Param("id")
	teamID := c.Param("team_id")

	req := new(dtos.LineupRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	// Verify manager ownership
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	var team models.Team
	if err := db.DB.First(&team, teamID).Error; err != nil || team.ManagerID != userID {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	// Check for active suspensions
	var suspension models.Suspension
	if team.TournamentID != nil {
		db.DB.Where("player_id = ? AND tournament_id = ? AND is_active = true", req.PlayerID, *team.TournamentID).First(&suspension)
		if suspension.ID != 0 {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Player is currently suspended: "+suspension.Reason, nil))
		}
	}

	var lineup models.MatchLineup
	db.DB.Where("match_id = ? AND team_id = ? AND player_id = ?", matchID, teamID, req.PlayerID).First(&lineup)

	lineup.Position = req.Position
	db.DB.Save(&lineup)

	return c.JSON(http.StatusOK, dtos.NewResponse[string]("OK", "Position set successfully", nil))
}
