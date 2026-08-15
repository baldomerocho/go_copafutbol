package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/roster"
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
	if err := db.DB.Preload("Fees").First(&tournament, tournamentID).Error; err != nil {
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

		// Each mandatory rate card line is matched by its code, so two lines that
		// happen to cost the same are no longer settled by a single payment.
		for _, fee := range tournament.MandatoryFees() {
			var paid models.Payment
			err := db.DB.Where("team_id = ? AND tournament_id = ? AND fee_code = ? AND status = ? AND amount >= ?",
				team.ID, tournament.ID, fee.Code, models.PaymentApproved, fee.Amount).First(&paid).Error
			if err != nil {
				return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil,
					"Required payment for '"+fee.Name+"' not approved or insufficient", nil))
			}
		}
	}

	// A squad short of the minimum cannot be fielded, so it cannot be enrolled.
	if enough, count := roster.MeetsMinimum(team.ID, tournament); !enough {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil,
			fmt.Sprintf("The squad has %d registered players and the tournament requires %d",
				count, tournament.MinPlayersPerTeam), nil))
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
// @Summary Register a player on a squad
// @Description Put a player on the squad's roster. Pass player_id for someone already
// @Description in the system, or their details to create and register them in one call —
// @Description the identity document decides whether the person already exists.
// @Tags rosters
// @Accept  json
// @Produce  json
// @Param id path int true "Team ID"
// @Param player body dtos.RosterEntryRequest true "Roster entry"
// @Success 201 {object} dtos.BaseResponse[dtos.RosterEntryResponse]
// @Security Bearer
// @Router /manager/teams/{id}/players [post]
func (h *TeamHandler) AddPlayer(c echo.Context) error {
	req := new(dtos.RosterEntryRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	player, err := resolvePlayer(*req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, err.Error(), nil))
	}

	entry, err := roster.Register(team, tournamentOf(team), roster.Entry{
		PlayerID:  player.ID,
		Number:    req.Number,
		Position:  req.Position,
		IsCaptain: req.IsCaptain,
		Reason:    req.Reason,
	})
	if err != nil {
		if roster.IsRejection(err) {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, err.Error(), nil))
		}
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not register the player", nil))
	}

	response := buildRosterEntry(entry)

	// 202 rather than 201 when the squad rules need an organizer to sign off: the
	// row exists, but the player cannot be fielded until someone decides.
	if !entry.Eligible {
		return c.JSON(http.StatusAccepted, dtos.NewResponse(response,
			"Player registered, pending authorisation", nil))
	}
	return c.JSON(http.StatusCreated, dtos.NewResponse(response, "Player registered successfully", nil))
}

// UpdatePlayer godoc
// @Summary Update a roster entry
// @Description Change a registered player's shirt number, position or captaincy
// @Tags rosters
// @Accept  json
// @Produce  json
// @Param id path int true "Team ID"
// @Param player_id path int true "Player ID"
// @Param player body dtos.RosterEntryRequest true "Roster entry"
// @Success 200 {object} dtos.BaseResponse[dtos.RosterEntryResponse]
// @Security Bearer
// @Router /manager/teams/{id}/players/{player_id} [put]
func (h *TeamHandler) UpdatePlayer(c echo.Context) error {
	req := new(dtos.RosterEntryRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}

	playerID, err := strconv.ParseUint(c.Param("player_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid player id", nil))
	}

	// The person's own details — name, document, birth date — are edited here too,
	// so a delegate can correct a typo without a second screen.
	if req.Name != "" || req.Document != "" || req.BirthDate != nil || req.Phone != "" {
		var player models.Player
		if err := db.DB.First(&player, playerID).Error; err == nil {
			if req.Name != "" {
				player.Name = req.Name
			}
			if doc := strings.TrimSpace(req.Document); doc != "" {
				player.Document = &doc
			}
			if req.BirthDate != nil {
				player.BirthDate = req.BirthDate
			}
			if req.Phone != "" {
				player.Phone = req.Phone
			}
			if err := db.DB.Save(&player).Error; err != nil {
				return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil,
					"Could not save the player — the identity document may already belong to someone else", nil))
			}
		}
	}

	entry, err := roster.Update(team.ID, uint(playerID), roster.Entry{
		Number:    req.Number,
		Position:  req.Position,
		IsCaptain: req.IsCaptain,
	})
	if err != nil {
		if roster.IsRejection(err) {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, err.Error(), nil))
		}
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update the roster entry", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToRosterResponse(entry), "Roster entry updated successfully", nil))
}

// GetPlayers godoc
// @Summary Get a squad's roster
// @Description Registered players of a squad, ordered by shirt number
// @Tags rosters
// @Produce  json
// @Param id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.RosterEntryResponse]
// @Router /public/teams/{id}/players [get]
func (h *TeamHandler) GetPlayers(c echo.Context) error {
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid team id", nil))
	}

	entries, err := roster.Of(uint(teamID))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch the roster", nil))
	}

	response := mappers.ToRosterResponseList(entries)
	markSuspended(response)
	markWaivers(uint(teamID), response)

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Roster fetched successfully", nil))
}

// resolvePlayer finds the person the request refers to, creating them when the
// caller supplied details instead of an id. Matching on the document is what
// keeps one human from ending up as two records.
func resolvePlayer(req dtos.RosterEntryRequest) (models.Player, error) {
	if req.PlayerID != 0 {
		var player models.Player
		if err := db.DB.First(&player, req.PlayerID).Error; err != nil {
			return models.Player{}, errors.New("That player does not exist")
		}
		return player, nil
	}

	if existing, found := roster.FindByDocument(req.Document); found {
		return existing, nil
	}

	if strings.TrimSpace(req.Name) == "" {
		return models.Player{}, errors.New("A player id or a name is required")
	}

	player := mappers.ToPlayerModel(dtos.PlayerRequest{
		Name:      req.Name,
		Document:  req.Document,
		BirthDate: req.BirthDate,
		Position:  req.Position,
		Phone:     req.Phone,
	})
	if err := db.DB.Create(&player).Error; err != nil {
		return models.Player{}, errors.New("Could not create the player — the identity document may already be registered")
	}
	return player, nil
}

// tournamentOf loads the competition a squad is enrolled in, or a zero value when
// it is not enrolled yet — in which case only squad-local rules apply.
func tournamentOf(team models.Team) models.Tournament {
	if team.TournamentID == nil {
		return models.Tournament{}
	}

	// The rate card comes along: a waiver copies its fee from it at the moment the
	// request is raised.
	var tournament models.Tournament
	db.DB.Preload("Fees").First(&tournament, *team.TournamentID)
	return tournament
}

// buildRosterEntry maps one entry and attaches the authorisation that is holding
// it back, if any.
func buildRosterEntry(entry models.TeamPlayer) dtos.RosterEntryResponse {
	response := mappers.ToRosterResponse(entry)
	list := []dtos.RosterEntryResponse{response}
	markSuspended(list)
	markWaivers(entry.TeamID, list)
	return list[0]
}

// markWaivers explains why a squad member cannot be fielded. Without it an entry
// with eligible=false is a dead end on screen: the delegate sees a greyed-out row
// and no reason for it.
func markWaivers(teamID uint, entries []dtos.RosterEntryResponse) {
	if len(entries) == 0 {
		return
	}

	ids := make([]uint, len(entries))
	for i, e := range entries {
		ids[i] = e.PlayerID
	}

	var waivers []models.RegistrationWaiver
	db.DB.Where("team_id = ? AND player_id IN ?", teamID, ids).
		Order("created_at desc").
		Find(&waivers)

	// Newest first, so the first one seen per player is the current one, and a
	// pending request always wins over an older resolved one.
	latest := make(map[uint]models.RegistrationWaiver, len(waivers))
	for _, w := range waivers {
		if existing, seen := latest[w.PlayerID]; seen && existing.Status == models.WaiverPending {
			continue
		}
		latest[w.PlayerID] = w
	}

	for i := range entries {
		if w, ok := latest[entries[i].PlayerID]; ok {
			entries[i].WaiverStatus = string(w.Status)
			entries[i].WaiverRule = w.Rule
		}
	}
}

// markSuspended flags roster entries whose player is serving a sanction, so the
// squad list shows who cannot be fielded.
func markSuspended(entries []dtos.RosterEntryResponse) {
	if len(entries) == 0 {
		return
	}

	ids := make([]uint, len(entries))
	for i, e := range entries {
		ids[i] = e.PlayerID
	}

	var suspended []uint
	db.DB.Model(&models.Suspension{}).
		Where("is_active = ? AND player_id IN ?", true, ids).
		Pluck("player_id", &suspended)

	active := make(map[uint]bool, len(suspended))
	for _, id := range suspended {
		active[id] = true
	}
	for i := range entries {
		entries[i].Suspended = active[entries[i].PlayerID]
	}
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
	if err := db.DB.Preload("Roster").Preload("Roster.Player").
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
	// The club comes along: a public team page names the institution behind the
	// squad, not just the squad.
	var team models.Team
	if err := db.DB.Preload("Club").Preload("Tournament").Preload("Roster").Preload("Roster.Player").
		First(&team, c.Param("id")).Error; err != nil {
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
// @Param search query string false "Filter by team, division or club name"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TeamResponse]
// @Security Bearer
// @Router /manager/teams [get]
func (h *TeamHandler) GetAll(c echo.Context) error {
	query := db.DB.Preload("Manager").Preload("Club").Preload("Tournament").Preload("Roster").Preload("Roster.Player")

	if tournamentID := c.QueryParam("tournament_id"); tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if c.QueryParam("unassigned") == "true" {
		query = query.Where("tournament_id IS NULL")
	}
	// The club name lives on another table, so the search has to reach it; a plain
	// WHERE on teams would silently stop matching what the column shows.
	if search := strings.TrimSpace(c.QueryParam("search")); search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"teams.name ILIKE ? OR teams.division ILIKE ? OR teams.club_id IN (SELECT id FROM clubs WHERE name ILIKE ?)",
			like, like, like)
	}

	paging := pagingFrom(c)
	scoped, meta, err := applyPaging(scopeToOwnedTeams(c, query), &models.Team{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
	}

	var teams []models.Team
	if err := scoped.Order("name asc").Find(&teams).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTeamResponseList(teams),
		"Teams fetched successfully", finishPaging(meta, paging, len(teams))))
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
	query := db.DB.Preload("Manager").Preload("Club").Preload("Tournament").Preload("Roster").Preload("Roster.Player").Where("id = ?", c.Param("id"))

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

	db.DB.Preload("Manager").Preload("Club").Preload("Tournament").Preload("Roster").Preload("Roster.Player").First(&team, team.ID)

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
		// Only the squad goes: the people on it are their own rows and may be
		// registered elsewhere. Leaving the entries behind would show the squad as a
		// ghost on every one of those players' cards.
		if err := tx.Where("team_id = ?", team.ID).Delete(&models.TeamPlayer{}).Error; err != nil {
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

	playerID, err := strconv.ParseUint(c.Param("player_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid player id", nil))
	}

	// The person stays in the system; only their registration with this squad goes.
	if err := roster.Remove(team.ID, uint(playerID)); err != nil {
		if roster.IsRejection(err) {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, err.Error(), nil))
		}
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not remove the player", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse("OK", "Player removed from the squad", nil))
}
