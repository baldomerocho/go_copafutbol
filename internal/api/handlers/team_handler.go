package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type TeamHandler struct{}

// scopeToOwnedTeams narrows a team query to the caller's own teams when the
// caller is a manager. Staff and admin see every team. Route-level roles decide
// who may call an endpoint; this decides which rows they may touch.
func scopeToOwnedTeams(c echo.Context, query *gorm.DB) *gorm.DB {
	if isManager(c) {
		return query.Where("manager_id = ?", currentUserID(c))
	}
	return query
}

// loadOwnedTeam fetches a single team already scoped to the caller's ownership.
func loadOwnedTeam(c echo.Context, teamID string) (models.Team, error) {
	var team models.Team
	err := scopeToOwnedTeams(c, db.DB.Where("id = ?", teamID)).First(&team).Error
	return team, err
}

// Create godoc
// @Summary Create a team
// @Description Create a new team. Managers always become the owner of the team they create.
// @Tags teams
// @Accept  json
// @Produce  json
// @Param team body dtos.TeamRequest true "Team data"
// @Success 201 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams [post]
func (h *TeamHandler) Create(c echo.Context) error {
	req := new(dtos.TeamRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Team name is required", nil))
	}

	team := mappers.ToTeamModel(*req)
	if isManager(c) {
		team.ManagerID = currentUserID(c)
	}
	if team.ManagerID == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "A manager must be assigned to the team", nil))
	}

	if err := db.DB.Create(&team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create team", nil))
	}

	db.DB.Preload("Manager").Preload("Tournament").First(&team, team.ID)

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
	tournamentID := c.QueryParam("tournament_id")

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}

	var tournament models.Tournament
	if err := db.DB.Preload("ExtraPrices").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	if team.TournamentID != nil && *team.TournamentID == tournament.ID {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Team is already enrolled in this tournament", nil))
	}

	if !tournament.RegistrationOpen {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Registration is closed for this tournament", nil))
	}

	// Validate payments if late payment is NOT allowed
	if !tournament.AllowLatePayment {
		var enrollmentPayment models.Payment
		err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ?",
			team.ID, tournament.ID, models.PaymentTypeEnrollment, models.PaymentApproved).First(&enrollmentPayment).Error
		if err != nil {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Enrollment payment not approved or not found", nil))
		}

		for _, extra := range tournament.ExtraPrices {
			var extraPayment models.Payment
			err := db.DB.Where("team_id = ? AND tournament_id = ? AND type = ? AND status = ? AND amount >= ?",
				team.ID, tournament.ID, models.PaymentTypeExtra, models.PaymentApproved, extra.Amount).First(&extraPayment).Error
			if err != nil {
				return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Required extra payment for '"+extra.Name+"' not approved or insufficient", nil))
			}
		}
	}

	var enrolledCount int64
	db.DB.Model(&models.Team{}).Where("tournament_id = ?", tournament.ID).Count(&enrolledCount)
	if tournament.MaxTeams > 0 && int(enrolledCount) >= tournament.MaxTeams {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Tournament is full", nil))
	}

	team.TournamentID = &tournament.ID
	if err := db.DB.Save(&team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not enroll team", nil))
	}

	db.DB.Preload("Manager").Preload("Tournament").First(&team, team.ID)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team enrolled successfully", nil))
}

// Withdraw godoc
// @Summary Withdraw a team from its tournament
// @Description Remove the team from the tournament it is currently enrolled in (Staff/Admin only)
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /staff/teams/{id}/withdraw [post]
func (h *TeamHandler) Withdraw(c echo.Context) error {
	var team models.Team
	if err := db.DB.First(&team, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}

	if team.TournamentID == nil {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Team is not enrolled in any tournament", nil))
	}

	var playedMatches int64
	db.DB.Model(&models.Match{}).
		Where("tournament_id = ? AND (home_team_id = ? OR away_team_id = ?) AND status = ?",
			*team.TournamentID, team.ID, team.ID, models.MatchFinished).
		Count(&playedMatches)
	if playedMatches > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Team already played matches in this tournament", nil))
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM tournament_group_teams WHERE team_id = ?", team.ID).Error; err != nil {
			return err
		}
		if err := tx.Where("tournament_id = ? AND (home_team_id = ? OR away_team_id = ?)",
			*team.TournamentID, team.ID, team.ID).Delete(&models.Match{}).Error; err != nil {
			return err
		}
		team.TournamentID = nil
		return tx.Model(&team).Update("tournament_id", nil).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not withdraw team", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team withdrawn successfully", nil))
}

// GetMonitoring godoc
// @Summary Monitor enrolled teams and payments
// @Description Get a dashboard of all enrolled teams with their payment progress (Admin/Staff only)
// @Tags teams
// @Produce  json
// @Param tournament_id query int false "Filter by Tournament ID"
// @Param missing_only query bool false "Show only teams with missing payments"
// @Param fully_paid query bool false "Show only teams that are fully paid"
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

	monitoringResults := []dtos.MonitoringTeamStatus{}
	for _, team := range teams {
		if team.Tournament == nil {
			continue
		}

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
	req := new(dtos.PlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	if req.Number != 0 {
		var taken int64
		db.DB.Model(&models.Player{}).Where("team_id = ? AND number = ?", team.ID, req.Number).Count(&taken)
		if taken > 0 {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Another player on this team already wears that number", nil))
		}
	}

	player := mappers.ToPlayerModel(*req)
	player.TeamID = team.ID
	if err := db.DB.Create(&player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not add player", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player added successfully", nil))
}

// UpdatePlayer godoc
// @Summary Update a player
// @Description Update name or shirt number of a player on a managed team
// @Tags teams
// @Accept  json
// @Produce  json
// @Param id path int true "Team ID"
// @Param player_id path int true "Player ID"
// @Param player body dtos.PlayerRequest true "Player data"
// @Success 200 {object} dtos.BaseResponse[dtos.PlayerResponse]
// @Security Bearer
// @Router /manager/teams/{id}/players/{player_id} [put]
func (h *TeamHandler) UpdatePlayer(c echo.Context) error {
	req := new(dtos.PlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	var player models.Player
	if err := db.DB.Where("id = ? AND team_id = ?", c.Param("player_id"), team.ID).First(&player).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found in this team", nil))
	}

	if req.Number != 0 && req.Number != player.Number {
		var taken int64
		db.DB.Model(&models.Player{}).
			Where("team_id = ? AND number = ? AND id <> ?", team.ID, req.Number, player.ID).
			Count(&taken)
		if taken > 0 {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Another player on this team already wears that number", nil))
		}
	}

	if req.Name != "" {
		player.Name = req.Name
	}
	if req.Number != 0 {
		player.Number = req.Number
	}

	if err := db.DB.Save(&player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update player", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player updated successfully", nil))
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
	var players []models.Player
	if err := db.DB.Where("team_id = ?", c.Param("id")).Order("number asc").Find(&players).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch players", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponseList(players), "Players fetched successfully", nil))
}

// GetPublicTeams godoc
// @Summary List teams of a tournament
// @Description Public roster of teams enrolled in a tournament
// @Tags teams
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TeamResponse]
// @Router /public/tournaments/{id}/teams [get]
func (h *TeamHandler) GetPublicTeams(c echo.Context) error {
	var teams []models.Team
	if err := db.DB.Preload("Players").
		Where("tournament_id = ?", c.Param("id")).
		Order("name asc").Find(&teams).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponseList(teams), "Teams fetched successfully", nil))
}

// GetPublicByID godoc
// @Summary Get a team publicly
// @Description Team detail with its squad, without authentication
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Router /public/teams/{id} [get]
func (h *TeamHandler) GetPublicByID(c echo.Context) error {
	var team models.Team
	if err := db.DB.Preload("Tournament").Preload("Players").First(&team, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team fetched successfully", nil))
}

// GetAll godoc
// @Summary List teams
// @Description Managers get only their own teams; staff and admin get all of them.
// @Tags teams
// @Produce  json
// @Param tournament_id query int false "Filter by tournament"
// @Param unassigned query bool false "Only teams not enrolled in any tournament"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams [get]
func (h *TeamHandler) GetAll(c echo.Context) error {
	query := db.DB.Preload("Manager").Preload("Tournament").Preload("Players")

	if tournamentID := c.QueryParam("tournament_id"); tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if c.QueryParam("unassigned") == "true" {
		query = query.Where("tournament_id IS NULL")
	}

	var teams []models.Team
	if err := scopeToOwnedTeams(c, query).Order("name asc").Find(&teams).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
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
// @Security Bearer
// @Router /manager/teams/{id} [get]
func (h *TeamHandler) GetByID(c echo.Context) error {
	var team models.Team
	query := db.DB.Preload("Manager").Preload("Tournament").Preload("Players").Where("id = ?", c.Param("id"))

	if err := scopeToOwnedTeams(c, query).First(&team).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team fetched successfully", nil))
}

// Update godoc
// @Summary Update a team
// @Description Update a team. Managers may only rename their own team; staff and admin may also reassign manager and tournament.
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Param team body dtos.TeamRequest true "Team data"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams/{id} [put]
func (h *TeamHandler) Update(c echo.Context) error {
	req := new(dtos.TeamRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	if req.Name != "" {
		team.Name = req.Name
	}
	if !isManager(c) {
		team.TournamentID = req.TournamentID
		if req.ManagerID != 0 {
			team.ManagerID = req.ManagerID
		}
	}

	if err := db.DB.Save(&team).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update team", nil))
	}

	db.DB.Preload("Manager").Preload("Tournament").Preload("Players").First(&team, team.ID)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponse(team), "Team updated successfully", nil))
}

// Delete godoc
// @Summary Delete a team
// @Description Delete a team and its players. Refuses when the team already has matches.
// @Tags teams
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams/{id} [delete]
func (h *TeamHandler) Delete(c echo.Context) error {
	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	var matchCount int64
	db.DB.Model(&models.Match{}).Where("home_team_id = ? OR away_team_id = ?", team.ID, team.ID).Count(&matchCount)
	if matchCount > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Team has matches scheduled and cannot be deleted. Withdraw it from the tournament instead.", nil))
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM tournament_group_teams WHERE team_id = ?", team.ID).Error; err != nil {
			return err
		}
		if err := tx.Where("team_id = ?", team.ID).Delete(&models.Player{}).Error; err != nil {
			return err
		}
		return tx.Delete(&team).Error
	})
	if err != nil {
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
	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	var player models.Player
	if err := db.DB.Where("id = ? AND team_id = ?", c.Param("player_id"), team.ID).First(&player).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found in this team", nil))
	}

	if err := db.DB.Delete(&player).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not remove player", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player removed successfully", nil))
}
