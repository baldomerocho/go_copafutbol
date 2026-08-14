package handlers

import (
	"net/http"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type PlayerHandler struct{}

// Search godoc
// @Summary Search players
// @Description Find a person by name or identity document before registering them,
// @Description so the same human does not end up as two records.
// @Tags players
// @Produce  json
// @Param search query string false "Name or document"
// @Param document query string false "Exact identity document"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page"
// @Success 200 {object} dtos.BaseResponse[[]dtos.PlayerResponse]
// @Security Bearer
// @Router /manager/players [get]
func (h *PlayerHandler) Search(c echo.Context) error {
	query := db.DB.Model(&models.Player{})

	if document := strings.TrimSpace(c.QueryParam("document")); document != "" {
		query = query.Where("document = ?", document)
	}
	if search := strings.TrimSpace(c.QueryParam("search")); search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR document ILIKE ?", like, like)
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.Player{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not search players", nil))
	}

	var players []models.Player
	if err := query.Order("name asc").Find(&players).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not search players", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponseList(players),
		"Players fetched successfully", finishPaging(meta, paging, len(players))))
}

// GetByID godoc
// @Summary Get a player
// @Tags players
// @Produce  json
// @Param id path int true "Player ID"
// @Success 200 {object} dtos.BaseResponse[dtos.PlayerResponse]
// @Router /public/players/{id} [get]
func (h *PlayerHandler) GetByID(c echo.Context) error {
	var player models.Player
	if err := db.DB.First(&player, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player fetched successfully", nil))
}

// Update godoc
// @Summary Update a player's details
// @Description Correct the person's own data. Their shirt number belongs to the roster entry.
// @Tags players
// @Accept  json
// @Produce  json
// @Param id path int true "Player ID"
// @Param player body dtos.PlayerRequest true "Player data"
// @Success 200 {object} dtos.BaseResponse[dtos.PlayerResponse]
// @Security Bearer
// @Router /manager/players/{id} [put]
func (h *PlayerHandler) Update(c echo.Context) error {
	req := new(dtos.PlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var player models.Player
	if err := db.DB.First(&player, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found", nil))
	}

	if req.Name != "" {
		player.Name = req.Name
	}
	if doc := strings.TrimSpace(req.Document); doc != "" {
		player.Document = &doc
	}
	if req.BirthDate != nil {
		player.BirthDate = req.BirthDate
	}
	if req.Position != "" {
		player.Position = req.Position
	}
	player.PhotoURL = req.PhotoURL
	player.Phone = req.Phone

	if err := db.DB.Save(&player).Error; err != nil {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil,
			"Could not save — that identity document already belongs to another player", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPlayerResponse(player), "Player updated successfully", nil))
}

// Profile godoc
// @Summary Get a player's card
// @Description Who the player is, the squads they are registered with, and what
// @Description they have done in each tournament.
// @Tags players
// @Produce  json
// @Param id path int true "Player ID"
// @Success 200 {object} dtos.BaseResponse[dtos.PlayerProfileResponse]
// @Router /public/players/{id}/profile [get]
func (h *PlayerHandler) Profile(c echo.Context) error {
	var player models.Player
	if err := db.DB.First(&player, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Player not found", nil))
	}

	// Joining teams drops entries whose squad was deleted, so a disbanded team never
	// shows up as a nameless row on the card.
	var entries []models.TeamPlayer
	db.DB.Preload("Player").Preload("Team").
		Joins("JOIN teams ON teams.id = team_players.team_id AND teams.deleted_at IS NULL").
		Where("team_players.player_id = ?", player.ID).
		Find(&entries)

	// One record per tournament the player has appeared in.
	var tournamentIDs []uint
	db.DB.Model(&models.Team{}).
		Joins("JOIN team_players tp ON tp.team_id = teams.id AND tp.deleted_at IS NULL").
		Where("tp.player_id = ? AND teams.tournament_id IS NOT NULL", player.ID).
		Distinct().Pluck("teams.tournament_id", &tournamentIDs)

	records := make([]dtos.PlayerStatsResponse, 0, len(tournamentIDs))
	totals := dtos.PlayerStatsResponse{
		PlayerID:   player.ID,
		PlayerName: player.Name,
		Position:   player.Position,
	}

	for _, tournamentID := range tournamentIDs {
		stats := playerStats(tournamentID, playerStatsFilter{PlayerID: player.ID})
		if len(stats) == 0 {
			continue
		}

		record := stats[0]
		records = append(records, record)

		totals.MatchesPlayed += record.MatchesPlayed
		totals.Goals += record.Goals
		totals.PenaltyGoals += record.PenaltyGoals
		totals.OwnGoals += record.OwnGoals
		totals.Assists += record.Assists
		totals.Yellows += record.Yellows
		totals.Reds += record.Reds
		totals.Fouls += record.Fouls
	}
	totals.GoalsPerMatch = perMatch(totals.Goals, totals.MatchesPlayed)

	squads := mappers.ToRosterResponseList(entries)
	markSuspended(squads)

	profile := dtos.PlayerProfileResponse{
		Player:  mappers.ToPlayerResponse(player),
		Squads:  squads,
		Records: records,
		Totals:  totals,
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(profile, "Player profile fetched successfully", nil))
}
