package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/roster"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type LineupHandler struct{}

// lineupContext resolves the match and team in the path and checks the caller may
// touch that team's lineup. Managers may only set their own team's lineup;
// staff and admin may set either side's.
func lineupContext(c echo.Context) (models.Match, models.Team, error) {
	var match models.Match
	if err := db.DB.First(&match, c.Param("id")).Error; err != nil {
		return match, models.Team{}, echo.NewHTTPError(http.StatusNotFound, "Match not found")
	}

	var team models.Team
	if err := db.DB.First(&team, c.Param("team_id")).Error; err != nil {
		return match, team, echo.NewHTTPError(http.StatusNotFound, "Team not found")
	}

	if team.ID != match.HomeTeamID && team.ID != match.AwayTeamID {
		return match, team, echo.NewHTTPError(http.StatusBadRequest, "That team does not play this match")
	}

	if isManager(c) && team.ManagerID != currentUserID(c) {
		return match, team, echo.NewHTTPError(http.StatusForbidden, "You don't have permission to manage this team")
	}

	return match, team, nil
}

func lineupError(c echo.Context, err error) error {
	if httpErr, ok := err.(*echo.HTTPError); ok {
		message, _ := httpErr.Message.(string)
		return c.JSON(httpErr.Code, dtos.NewResponse[interface{}](nil, message, nil))
	}
	return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Unexpected error", nil))
}

// unauthorisedNames returns the listed players whose squad entry is not eligible —
// an authorisation still pending, or approved but unpaid where the tournament
// demands the money first.
func unauthorisedNames(teamID uint, playerIDs []uint) []string {
	if len(playerIDs) == 0 {
		return nil
	}

	var names []string
	db.DB.Model(&models.TeamPlayer{}).
		Select("players.name").
		Joins("JOIN players ON players.id = team_players.player_id").
		Where("team_players.team_id = ? AND team_players.player_id IN ? AND team_players.eligible = ?",
			teamID, playerIDs, false).
		Pluck("players.name", &names)
	return names
}

// activeSuspensionPlayerIDs returns which of the given players are currently
// serving a sanction in this tournament.
func activeSuspensionPlayerIDs(tournamentID uint, playerIDs []uint) map[uint]bool {
	suspended := map[uint]bool{}
	if len(playerIDs) == 0 {
		return suspended
	}

	var ids []uint
	db.DB.Model(&models.Suspension{}).
		Where("tournament_id = ? AND is_active = ? AND player_id IN ?", tournamentID, true, playerIDs).
		Pluck("player_id", &ids)

	for _, id := range ids {
		suspended[id] = true
	}
	return suspended
}

// Get godoc
// @Summary Get a team's lineup for a match
// @Description Players listed for the match, flagging anyone under an active sanction
// @Tags lineups
// @Produce  json
// @Param id path int true "Match ID"
// @Param team_id path int true "Team ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.LineupResponse]
// @Security Bearer
// @Router /manager/matches/{id}/teams/{team_id}/lineup [get]
func (h *LineupHandler) Get(c echo.Context) error {
	match, team, err := lineupContext(c)
	if err != nil {
		return lineupError(c, err)
	}

	var lineups []models.MatchLineup
	if err := db.DB.Where("match_id = ? AND team_id = ?", match.ID, team.ID).Find(&lineups).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch lineup", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildLineupResponses(match.TournamentID, lineups), "Lineup fetched successfully", nil))
}

// SetLineup godoc
// @Summary Replace a team's lineup
// @Description Set the full lineup for a match in one call. Rejects suspended players.
// @Tags lineups
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param team_id path int true "Team ID"
// @Param lineup body dtos.LineupBulkRequest true "Lineup data"
// @Success 200 {object} dtos.BaseResponse[[]dtos.LineupResponse]
// @Security Bearer
// @Router /manager/matches/{id}/teams/{team_id}/lineup [put]
func (h *LineupHandler) SetLineup(c echo.Context) error {
	match, team, err := lineupContext(c)
	if err != nil {
		return lineupError(c, err)
	}

	if match.Status == models.MatchFinished {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "The match is already finished", nil))
	}

	req := new(dtos.LineupBulkRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	playerIDs := make([]uint, 0, len(req.Players))
	for _, p := range req.Players {
		playerIDs = append(playerIDs, p.PlayerID)
	}

	// Every listed player must belong to this team.
	var validCount int64
	db.DB.Model(&models.TeamPlayer{}).Where("team_id = ? AND player_id IN ?", team.ID, playerIDs).Count(&validCount)
	if len(playerIDs) > 0 && int(validCount) != len(playerIDs) {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "The lineup includes players that do not belong to this team", nil))
	}

	// A player waiting on an organizer's authorisation is on the squad list but
	// cannot take the field, so the lineup is where that has to be caught.
	if names := unauthorisedNames(team.ID, playerIDs); len(names) > 0 {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil,
			"These players are pending authorisation and cannot be listed: "+joinNames(names), nil))
	}

	suspended := activeSuspensionPlayerIDs(match.TournamentID, playerIDs)
	if len(suspended) > 0 {
		var names []string
		var players []models.Player
		db.DB.Where("id IN ?", mapKeys(suspended)).Find(&players)
		for _, p := range players {
			names = append(names, p.Name)
		}
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil,
			"These players are suspended and cannot be listed: "+joinNames(names), nil))
	}

	var lineups []models.MatchLineup
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("match_id = ? AND team_id = ?", match.ID, team.ID).Delete(&models.MatchLineup{}).Error; err != nil {
			return err
		}
		for _, p := range req.Players {
			lineup := models.MatchLineup{
				MatchID:  match.ID,
				TeamID:   team.ID,
				PlayerID: p.PlayerID,
				Position: p.Position,
				Starter:  p.Starter,
			}
			if err := tx.Create(&lineup).Error; err != nil {
				return err
			}
			lineups = append(lineups, lineup)
		}
		return nil
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save lineup", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildLineupResponses(match.TournamentID, lineups), "Lineup saved successfully", nil))
}

// SetPosition godoc
// @Summary Add or move a single player in the lineup
// @Description Set one player's position for a match, creating the entry when missing
// @Tags lineups
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param team_id path int true "Team ID"
// @Param lineup body dtos.LineupRequest true "Lineup data"
// @Success 200 {object} dtos.BaseResponse[dtos.LineupResponse]
// @Security Bearer
// @Router /manager/matches/{id}/teams/{team_id}/lineup [post]
func (h *LineupHandler) SetPosition(c echo.Context) error {
	match, team, err := lineupContext(c)
	if err != nil {
		return lineupError(c, err)
	}

	req := new(dtos.LineupRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if !roster.Contains(team.ID, req.PlayerID) {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "That player is not registered with this team", nil))
	}

	if activeSuspensionPlayerIDs(match.TournamentID, []uint{req.PlayerID})[req.PlayerID] {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Player is currently suspended", nil))
	}

	if len(unauthorisedNames(team.ID, []uint{req.PlayerID})) > 0 {
		return c.JSON(http.StatusForbidden,
			dtos.NewResponse[interface{}](nil, "Player is pending authorisation and cannot be listed", nil))
	}

	var lineup models.MatchLineup
	err = db.DB.Where("match_id = ? AND team_id = ? AND player_id = ?", match.ID, team.ID, req.PlayerID).
		First(&lineup).Error

	lineup.MatchID = match.ID
	lineup.TeamID = team.ID
	lineup.PlayerID = req.PlayerID
	lineup.Position = req.Position
	lineup.Starter = req.Starter

	if err != nil {
		err = db.DB.Create(&lineup).Error
	} else {
		err = db.DB.Save(&lineup).Error
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save the lineup entry", nil))
	}

	responses := buildLineupResponses(match.TournamentID, []models.MatchLineup{lineup})
	return c.JSON(http.StatusOK, dtos.NewResponse(responses[0], "Position set successfully", nil))
}

// RemovePlayer godoc
// @Summary Remove a player from the lineup
// @Description Take a player out of a match lineup
// @Tags lineups
// @Produce  json
// @Param id path int true "Match ID"
// @Param team_id path int true "Team ID"
// @Param player_id path int true "Player ID"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /manager/matches/{id}/teams/{team_id}/lineup/{player_id} [delete]
func (h *LineupHandler) RemovePlayer(c echo.Context) error {
	match, team, err := lineupContext(c)
	if err != nil {
		return lineupError(c, err)
	}

	result := db.DB.Where("match_id = ? AND team_id = ? AND player_id = ?", match.ID, team.ID, c.Param("player_id")).
		Delete(&models.MatchLineup{})
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not remove the player", nil))
	}
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "That player is not in the lineup", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse("OK", "Player removed from lineup", nil))
}

// buildLineupResponses enriches lineup rows with player names, numbers and the
// suspension flag the UI needs to grey a row out.
func buildLineupResponses(tournamentID uint, lineups []models.MatchLineup) []dtos.LineupResponse {
	out := make([]dtos.LineupResponse, 0, len(lineups))
	if len(lineups) == 0 {
		return out
	}

	playerIDs := make([]uint, len(lineups))
	for i, l := range lineups {
		playerIDs[i] = l.PlayerID
	}

	var players []models.Player
	db.DB.Where("id IN ?", playerIDs).Find(&players)
	byID := make(map[uint]models.Player, len(players))
	for _, p := range players {
		byID[p.ID] = p
	}

	suspended := activeSuspensionPlayerIDs(tournamentID, playerIDs)

	for _, l := range lineups {
		player := byID[l.PlayerID]
		out = append(out, dtos.LineupResponse{
			ID:           l.ID,
			MatchID:      l.MatchID,
			PlayerID:     l.PlayerID,
			PlayerName:   player.Name,
			PlayerNumber: player.Number,
			TeamID:       l.TeamID,
			Position:     l.Position,
			Starter:      l.Starter,
			Suspended:    suspended[l.PlayerID],
		})
	}
	return out
}

func mapKeys(m map[uint]bool) []uint {
	keys := make([]uint, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func joinNames(names []string) string {
	result := ""
	for i, n := range names {
		if i > 0 {
			result += ", "
		}
		result += n
	}
	return result
}
