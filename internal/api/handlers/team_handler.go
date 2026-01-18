package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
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
// @Param team body dtos.TeamRequest true "Team data"
// @Success 201 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams [post]
func (h *TeamHandler) Create(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	req := new(dtos.TeamRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team := mappers.ToTeamModel(*req)
	if role == models.RoleManager {
		team.ManagerID = userID
		if err := db.DB.Create(&team).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create team", nil))
		}
	} else {
		if err := db.DB.Create(&team).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create team", nil))
		}
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToTeamResponse(team), "Team created successfully", nil))
}

// Enroll godoc
// @Summary Enroll team in a tournament
// @Description Enroll a team in a tournament. Validates payments unless 'allow_late_payment' is enabled in the tournament.
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Param tournament_id query int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams/{id}/enroll [post]
func (h *TeamHandler) Enroll(c echo.Context) error {
	teamID := c.Param("id")
	tournamentID := c.QueryParam("tournament_id")

	var team models.Team
	if err := db.DB.First(&team, teamID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}

	var tournament models.Tournament
	if err := db.DB.Preload("ExtraPrices").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	// Validate payments if late payment is NOT allowed
	if !tournament.AllowLatePayment {
		// Validate Enrollment Payment
		var enrollmentPayment models.Payment
		err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ?",
			team.ID, tournament.ID, models.PaymentTypeEnrollment, models.PaymentApproved).First(&enrollmentPayment).Error
		if err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Enrollment payment not approved or not found", nil))
		}

		// Validate Extra Prices Payments
		for _, extra := range tournament.ExtraPrices {
			var extraPayment models.Payment
			err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ? AND amount >= ?",
				team.ID, tournament.ID, models.PaymentTypeExtra, models.PaymentApproved, extra.Amount).First(&extraPayment).Error
			if err != nil {
				return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Required extra payment for '"+extra.Name+"' not approved or insufficient", nil))
			}
		}
	}

	// Proceed with enrollment (either payments are ok OR late payment is allowed)
	// Check capacity
	var enrolledCount int64
	db.DB.Model(&models.Team{}).Where("tournament_id = ?", tournament.ID).Count(&enrolledCount)
	if tournament.MaxTeams > 0 && int(enrolledCount) >= tournament.MaxTeams {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Tournament is full", nil))
	}

	team.TournamentID = &tournament.ID
	db.DB.Save(&team)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team enrolled successfully", nil))
}

// GetMonitoring godoc
// @Summary Monitor enrolled teams and payments
// @Description Get a dashboard of all enrolled teams with their payment progress (Admin/Staff only)
// @Tags teams
// @Produce  json
// @Param tournament_id query int false "Filter by Tournament ID"
// @Param missing_only query bool false "Show only teams with missing payments"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MonitoringTeamStatus]
// @Security Bearer
// @Router /staff/teams/monitoring [get]
func (h *TeamHandler) GetMonitoring(c echo.Context) error {
	tournamentID := c.QueryParam("tournament_id")
	missingOnly := c.QueryParam("missing_only") == "true"
	fullyPaidOnly := c.QueryParam("fully_paid") == "true"

	var teams []models.Team
	query := db.DB.Preload("Manager").Preload("Tournament.ExtraPrices").Where("tournament_id IS NOT NULL")

	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}

	if err := query.Find(&teams).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch monitoring data", nil))
	}

	var monitoringResults []dtos.MonitoringTeamStatus
	for _, team := range teams {
		var payments []models.Payment
		db.DB.Where("team_id = ? AND tournament_id = ?", team.ID, team.TournamentID).Find(&payments)

		status := mappers.ToMonitoringTeamStatus(team, *team.Tournament, payments)

		if missingOnly && status.IsFullyPaid {
			continue
		}

		if fullyPaidOnly && !status.IsFullyPaid {
			continue
		}

		monitoringResults = append(monitoringResults, status)
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(monitoringResults, "Monitoring data fetched successfully", nil))
}

// AddPlayer godoc
// @Summary Add a player to a team
// @Description Add a new player to a managed team
// @Tags teams
// @Accept  json
// @Produce  json
// @Param id path int true "Team ID"
// @Param player body dtos.PlayerRequest true "Player data"
// @Success 201 {object} dtos.BaseResponse[dtos.PlayerResponse]
// @Security Bearer
// @Router /manager/teams/{id}/players [post]
func (h *TeamHandler) AddPlayer(c echo.Context) error {
	teamID := c.Param("id")
	req := new(dtos.PlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	// Verify ownership
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))
	var team models.Team
	if role == models.RoleManager {
		if err := db.DB.Where("id = ? AND manager_id = ?", teamID, userID).First(&team).Error; err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
		}
	} else {
		if err := db.DB.First(&team, teamID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	}

	player := mappers.ToPlayerModel(*req)
	player.TeamID = team.ID
	if err := db.DB.Create(&player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not add player", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player added successfully", nil))
}

// GetPlayers godoc
// @Summary Get players of a team
// @Description List all players of a specific team
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.PlayerResponse]
// @Router /public/teams/{id}/players [get]
func (h *TeamHandler) GetPlayers(c echo.Context) error {
	teamID := c.Param("id")
	var players []models.Player
	if err := db.DB.Where("team_id = ?", teamID).Find(&players).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch players", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponseList(players), "Players fetched successfully", nil))
}

// GetAll godoc
// @Summary List manager's teams
// @Description Get all teams managed by the authenticated user
// @Tags teams
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams [get]
func (h *TeamHandler) GetAll(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var teams []models.Team
	if role == models.RoleManager {
		if err := db.DB.Preload("Manager").Preload("Tournament").Preload("Players").Where("manager_id = ?", userID).Find(&teams).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch your teams", nil))
		}
	} else {
		if err := db.DB.Preload("Manager").Preload("Tournament").Preload("Players").Find(&teams).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponseList(teams), "Teams fetched successfully", nil))
}

// GetByID godoc
// @Summary Get team by ID
// @Description Get a specific team by ID
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Router /public/teams/{id} [get]
func (h *TeamHandler) GetByID(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	teamID := c.Param("id")
	role := models.UserRole(userClaims["role"].(string))
	var team models.Team
	if role == models.RoleManager {
		if err := db.DB.Preload("Manager").Preload("Tournament").Preload("Players").Where("id = ? AND manager_id = ?", teamID, userID).First(&team).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	} else {
		if err := db.DB.Preload("Manager").Preload("Tournament").Preload("Players").First(&team, teamID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team fetched successfully", nil))
}

// Update godoc
// @Summary Update a team
// @Description Update a specific team by ID
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Param team body dtos.TeamRequest true "Team data"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams/{id} [put]
func (h *TeamHandler) Update(c echo.Context) error {
	teamID := c.Param("id")
	req := new(dtos.TeamRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	// Verify ownership
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))
	var team models.Team
	if role == models.RoleManager {
		if err := db.DB.Where("id = ? AND manager_id = ?", teamID, userID).First(&team).Error; err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
		}
	} else {
		if err := db.DB.First(&team, teamID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	}

	team.Name = req.Name
	if role == models.RoleAdmin || role == models.RoleStaff {
		team.TournamentID = req.TournamentID
		team.ManagerID = req.ManagerID
	}

	if err := db.DB.Save(&team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update team", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team updated successfully", nil))
}

// Delete godoc
// @Summary Delete a team
// @Description Delete a specific team by ID
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams/{id} [delete]
func (h *TeamHandler) Delete(c echo.Context) error {
	teamID := c.Param("id")
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))
	var team models.Team
	if role == models.RoleManager {
		if err := db.DB.Where("id = ? AND manager_id = ?", teamID, userID).First(&team).Error; err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
		}
	} else {
		if err := db.DB.First(&team, teamID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	}

	if err := db.DB.Delete(&team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete team", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team deleted successfully", nil))
}

// RemovePlayer godoc
// @Summary Remove a player from a team
// @Description Remove a specific player from a team
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Param player_id path int true "Player ID"
// @Success 200 {object} dtos.BaseResponse[dtos.PlayerResponse]
// @Security Bearer
// @Router /manager/teams/{id}/players/{player_id} [delete]
func (h *TeamHandler) RemovePlayer(c echo.Context) error {
	teamID := c.Param("id")
	playerID := c.Param("player_id")
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var team models.Team
	if role == models.RoleManager {
		if err := db.DB.Where("id = ? AND manager_id = ?", teamID, userID).First(&team).Error; err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
		}
	} else {
		if err := db.DB.First(&team, teamID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
		}
	}

	var player models.Player
	if err := db.DB.First(&player, playerID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found", nil))
	}

	if player.TeamID != team.ID {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found in this team", nil))
	}

	if err := db.DB.Delete(&player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not remove player", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player removed successfully", nil))
}
