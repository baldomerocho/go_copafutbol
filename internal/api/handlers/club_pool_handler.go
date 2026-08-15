package handlers

import (
	"net/http"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/roster"
	"github.com/labstack/echo/v4"
)

// ClubPoolHandler owns the club's books — the fifty-odd people a club can draw on.
//
// This is the layer that persists. A tournament entry copies from here and then
// freezes, which is what makes "who was in the squad three tournaments ago" a
// question with an answer, and what stops a delegate retyping the same fifty
// people every season.
type ClubPoolHandler struct{}

// loadOwnedClub fetches a club already scoped to the caller's ownership, so a
// manager cannot read or edit another club's books.
func loadOwnedClub(c echo.Context, clubID string) (models.Club, error) {
	query := db.DB.Where("id = ?", clubID)
	if isManager(c) {
		query = query.Where("manager_id = ?", currentUserID(c))
	}
	var club models.Club
	err := query.First(&club).Error
	return club, err
}

// List godoc
// @Summary List the club's players
// @Description Everyone on the club's books, with the tournaments each is
// @Description currently entered in.
// @Tags clubs
// @Produce  json
// @Param id path int true "Club ID"
// @Param include_inactive query bool false "Include people who left the club"
// @Success 200 {object} dtos.BaseResponse[[]dtos.ClubPlayerResponse]
// @Security Bearer
// @Router /manager/clubs/{id}/players [get]
func (h *ClubPoolHandler) List(c echo.Context) error {
	club, err := loadOwnedClub(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	query := db.DB.Preload("Player").Where("club_id = ?", club.ID)
	if c.QueryParam("include_inactive") != "true" {
		query = query.Where("active = ?", true)
	}

	var pool []models.ClubPlayer
	if err := query.Order("number asc, id asc").Find(&pool).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch the club squad", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildPoolResponses(pool),
		"Club squad fetched successfully", nil))
}

// Add godoc
// @Summary Add a player to the club
// @Description Puts someone on the club's books. Name an existing person by id or
// @Description document, or supply the details to create them.
// @Tags clubs
// @Accept  json
// @Produce  json
// @Param id path int true "Club ID"
// @Param player body dtos.ClubPlayerRequest true "Player"
// @Success 201 {object} dtos.BaseResponse[dtos.ClubPlayerResponse]
// @Security Bearer
// @Router /manager/clubs/{id}/players [post]
func (h *ClubPoolHandler) Add(c echo.Context) error {
	club, err := loadOwnedClub(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	req := new(dtos.ClubPlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	player, err := resolvePlayer(dtos.RosterEntryRequest{
		PlayerID:  req.PlayerID,
		Name:      req.Name,
		Document:  req.Document,
		BirthDate: req.BirthDate,
		Phone:     req.Phone,
		Position:  req.Position,
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, err.Error(), nil))
	}

	var existing models.ClubPlayer
	if err := db.DB.Where("club_id = ? AND player_id = ?", club.ID, player.ID).First(&existing).Error; err == nil {
		return c.JSON(http.StatusConflict,
			dtos.NewResponse[interface{}](nil, player.Name+" is already on this club's books", nil))
	}

	entry := models.ClubPlayer{
		ClubID:   club.ID,
		PlayerID: player.ID,
		Position: firstNonEmpty(req.Position, player.Position),
		Number:   req.Number,
		Active:   true,
	}
	if err := db.DB.Create(&entry).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not add the player", nil))
	}

	entry.Player = player
	return c.JSON(http.StatusCreated, dtos.NewResponse(buildPoolResponses([]models.ClubPlayer{entry})[0],
		"Player added to the club", nil))
}

// Update godoc
// @Summary Update a club player
// @Description Change the club shirt number, position, or mark that they left.
// @Tags clubs
// @Accept  json
// @Produce  json
// @Param id path int true "Club ID"
// @Param player_id path int true "Player ID"
// @Param player body dtos.ClubPlayerRequest true "Player"
// @Success 200 {object} dtos.BaseResponse[dtos.ClubPlayerResponse]
// @Security Bearer
// @Router /manager/clubs/{id}/players/{player_id} [put]
func (h *ClubPoolHandler) Update(c echo.Context) error {
	club, err := loadOwnedClub(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	req := new(dtos.ClubPlayerRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var entry models.ClubPlayer
	if err := db.DB.Preload("Player").
		Where("club_id = ? AND player_id = ?", club.ID, c.Param("player_id")).
		First(&entry).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "That player is not on this club's books", nil))
	}

	entry.Number = req.Number
	entry.Position = firstNonEmpty(req.Position, entry.Position)
	if req.Active != nil {
		entry.Active = *req.Active
	}

	if err := db.DB.Save(&entry).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update the player", nil))
	}

	// The person's own details belong to them, not to the club, but the club is
	// where a delegate naturally edits them.
	if strings.TrimSpace(req.Name) != "" {
		db.DB.Model(&entry.Player).Updates(map[string]interface{}{
			"name":      req.Name,
			"phone":     req.Phone,
			"photo_url": req.PhotoURL,
		})
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildPoolResponses([]models.ClubPlayer{entry})[0],
		"Player updated successfully", nil))
}

// Remove godoc
// @Summary Take a player off the club's books
// @Description Removes them from the pool. Past tournament entries keep them, so
// @Description no history is lost.
// @Tags clubs
// @Produce  json
// @Param id path int true "Club ID"
// @Param player_id path int true "Player ID"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /manager/clubs/{id}/players/{player_id} [delete]
func (h *ClubPoolHandler) Remove(c echo.Context) error {
	club, err := loadOwnedClub(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	result := db.DB.Where("club_id = ? AND player_id = ?", club.ID, c.Param("player_id")).
		Delete(&models.ClubPlayer{})
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not remove the player", nil))
	}
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "That player is not on this club's books", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse("removed", "Player removed from the club", nil))
}

// CopyToTeam godoc
// @Summary Enter club players into a tournament squad
// @Description Registers people from the club's books onto one of its teams. This
// @Description is what a new season looks like: pick from the pool instead of
// @Description retyping fifty players. Anyone the tournament's rules stop is
// @Description reported back rather than silently skipped, and anyone who needs an
// @Description organizer's authorisation is registered pending one.
// @Tags clubs
// @Accept  json
// @Produce  json
// @Param id path int true "Club ID"
// @Param team_id path int true "Team ID"
// @Param body body dtos.CopyPoolRequest true "Players to enter"
// @Success 200 {object} dtos.BaseResponse[dtos.CopyPoolResponse]
// @Security Bearer
// @Router /manager/clubs/{id}/players/copy/{team_id} [post]
func (h *ClubPoolHandler) CopyToTeam(c echo.Context) error {
	club, err := loadOwnedClub(c, c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	team, err := loadOwnedTeam(c, c.Param("team_id"))
	if err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this team", nil))
	}
	if team.ClubID == nil || *team.ClubID != club.ID {
		return c.JSON(http.StatusBadRequest,
			dtos.NewResponse[interface{}](nil, "That team does not belong to this club", nil))
	}

	req := new(dtos.CopyPoolRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	query := db.DB.Preload("Player").Where("club_id = ? AND active = ?", club.ID, true)
	if len(req.PlayerIDs) > 0 {
		query = query.Where("player_id IN ?", req.PlayerIDs)
	}

	var pool []models.ClubPlayer
	if err := query.Order("number asc, id asc").Find(&pool).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not read the club squad", nil))
	}

	tournament := tournamentOf(team)
	result := dtos.CopyPoolResponse{Skipped: []dtos.CopyPoolSkip{}}
	taken := takenNumbers(team.ID)

	for _, member := range pool {
		if roster.Contains(team.ID, member.PlayerID) {
			result.AlreadyOn++
			continue
		}

		entry, err := roster.Register(team, tournament, roster.Entry{
			PlayerID: member.PlayerID,
			Number:   nextFreeNumber(taken, member.Number),
			Position: member.Position,
			Reason:   req.Reason,
		})
		if err != nil {
			result.Skipped = append(result.Skipped, dtos.CopyPoolSkip{
				PlayerID:   member.PlayerID,
				PlayerName: member.Player.Name,
				Reason:     err.Error(),
			})
			continue
		}

		taken[entry.Number] = true
		if entry.Eligible {
			result.Registered++
		} else {
			result.PendingApproval++
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(result, "Club squad entered into the team", nil))
}

// takenNumbers reads the shirt numbers already in use on a squad.
func takenNumbers(teamID uint) map[int]bool {
	var numbers []int
	db.DB.Model(&models.TeamPlayer{}).Where("team_id = ?", teamID).Pluck("number", &numbers)

	taken := make(map[int]bool, len(numbers))
	for _, n := range numbers {
		taken[n] = true
	}
	return taken
}

// nextFreeNumber keeps the club number when it is free and finds the next one
// when it is not, so importing a squad never fails halfway over a clash.
func nextFreeNumber(taken map[int]bool, preferred int) int {
	if preferred > 0 && !taken[preferred] {
		return preferred
	}
	for n := 1; n < 200; n++ {
		if !taken[n] {
			return n
		}
	}
	return 0
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// buildPoolResponses lists, for each person, the tournaments they are currently
// entered in — the thing a delegate needs to see before committing them again.
func buildPoolResponses(pool []models.ClubPlayer) []dtos.ClubPlayerResponse {
	responses := make([]dtos.ClubPlayerResponse, len(pool))
	if len(pool) == 0 {
		return responses
	}

	ids := make([]uint, len(pool))
	for i, member := range pool {
		ids[i] = member.PlayerID
	}

	type registration struct {
		PlayerID uint
		Name     string
	}
	var rows []registration
	db.DB.Model(&models.TeamPlayer{}).
		Select("team_players.player_id, tournaments.name").
		Joins("JOIN teams ON teams.id = team_players.team_id AND teams.deleted_at IS NULL").
		Joins("JOIN tournaments ON tournaments.id = teams.tournament_id AND tournaments.deleted_at IS NULL").
		Where("team_players.player_id IN ? AND team_players.deleted_at IS NULL AND tournaments.status IN (?, ?)",
			ids, models.TournamentOngoing, models.TournamentUpcoming).
		Scan(&rows)

	entered := make(map[uint][]string, len(rows))
	for _, row := range rows {
		entered[row.PlayerID] = append(entered[row.PlayerID], row.Name)
	}

	for i, member := range pool {
		names := entered[member.PlayerID]
		if names == nil {
			names = []string{}
		}
		responses[i] = dtos.ClubPlayerResponse{
			ID:           member.ID,
			ClubID:       member.ClubID,
			PlayerID:     member.PlayerID,
			Player:       mappers.ToPlayerResponse(member.Player),
			Position:     member.Position,
			Number:       member.Number,
			Active:       member.Active,
			RegisteredIn: names,
		}
	}
	return responses
}
