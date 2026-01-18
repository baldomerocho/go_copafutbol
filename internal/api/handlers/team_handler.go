package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type TeamHandler struct{}

// Create godoc
// @Summary Create a team
// @Description Create a new team managed by the authenticated user
// @Tags teams
// @Accept  json
// @Produce  json
// @Param team body models.Team true "Team data"
// @Success 201 {object} models.Team
// @Security BearerAuth
// @Router /teams [post]
func (h *TeamHandler) Create(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))

	team := new(models.Team)
	if err := c.Bind(team); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	team.ManagerID = userID
	if err := db.DB.Create(team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not create team"})
	}

	return c.JSON(http.StatusCreated, team)
}

// Enroll godoc
// @Summary Enroll team in a tournament
// @Description Enroll a team in a tournament if all required payments are approved
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Param tournament_id query int true "Tournament ID"
// @Success 200 {object} models.Team
// @Security BearerAuth
// @Router /teams/{id}/enroll [post]
func (h *TeamHandler) Enroll(c echo.Context) error {
	teamID := c.Param("id")
	tournamentID := c.QueryParam("tournament_id")

	var team models.Team
	if err := db.DB.First(&team, teamID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Team not found"})
	}

	var tournament models.Tournament
	if err := db.DB.Preload("ExtraPrices").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Tournament not found"})
	}

	// Validate Enrollment Payment
	var enrollmentPayment models.Payment
	err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ?",
		team.ID, tournament.ID, models.PaymentTypeEnrollment, models.PaymentApproved).First(&enrollmentPayment).Error
	if err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"message": "Enrollment payment not approved or not found"})
	}

	// Validate Extra Prices Payments
	for _, extra := range tournament.ExtraPrices {
		var extraPayment models.Payment
		err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ? AND amount >= ?",
			team.ID, tournament.ID, models.PaymentTypeExtra, models.PaymentApproved, extra.Amount).First(&extraPayment).Error
		if err != nil {
			return c.JSON(http.StatusForbidden, map[string]string{"message": "Required extra payment for '" + extra.Name + "' not approved or insufficient"})
		}
	}

	// All payments approved, proceed with enrollment
	team.TournamentID = &tournament.ID
	db.DB.Save(&team)

	return c.JSON(http.StatusOK, team)
}

// AddPlayer godoc
// @Summary Add a player to a team
// @Description Add a new player to a managed team
// @Tags teams
// @Accept  json
// @Produce  json
// @Param id path int true "Team ID"
// @Param player body models.Player true "Player data"
// @Success 201 {object} models.Player
// @Security BearerAuth
// @Router /teams/{id}/players [post]
func (h *TeamHandler) AddPlayer(c echo.Context) error {
	teamID := c.Param("id")
	player := new(models.Player)
	if err := c.Bind(player); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	// Verify ownership
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	var team models.Team
	if err := db.DB.First(&team, teamID).Error; err != nil || team.ManagerID != userID {
		return c.JSON(http.StatusForbidden, map[string]string{"message": "You don't have permission to manage this team"})
	}

	player.TeamID = team.ID
	if err := db.DB.Create(player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not add player"})
	}

	return c.JSON(http.StatusCreated, player)
}

// GetPlayers godoc
// @Summary Get players of a team
// @Description List all players of a specific team
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {array} models.Player
// @Router /teams/{id}/players [get]
func (h *TeamHandler) GetPlayers(c echo.Context) error {
	teamID := c.Param("id")
	var players []models.Player
	if err := db.DB.Where("team_id = ?", teamID).Find(&players).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not fetch players"})
	}
	return c.JSON(http.StatusOK, players)
}
