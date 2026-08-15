package handlers

import (
	"net/http"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	tsvc "github.com/baldomerocho/copafutbol/internal/services/tournament"
	"github.com/baldomerocho/copafutbol/internal/utils"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type TournamentHandler struct{}

// GetAll godoc
// @Summary Get all tournaments
// @Description List tournaments, newest first. Filterable by status and type.
// @Tags tournaments
// @Produce  json
// @Param status query string false "Filter by status (draft, upcoming, ongoing, completed, canceled)"
// @Param type query string false "Filter by type (league, knockout, hybrid)"
// @Param season query string false "Filter by season"
// @Param search query string false "Filter by name"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TournamentResponse]
// @Router /public/tournaments [get]
func (h *TournamentHandler) GetAll(c echo.Context) error {
	query := db.DB.Preload("Fees").Preload("Teams")

	if status := c.QueryParam("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if kind := c.QueryParam("type"); kind != "" {
		query = query.Where("type = ?", kind)
	}
	if season := c.QueryParam("season"); season != "" {
		query = query.Where("season = ?", season)
	}
	if search := strings.TrimSpace(c.QueryParam("search")); search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	// The public listing never exposes drafts; the admin console asks for them
	// explicitly through the status filter.
	if !isStaffOrAdmin(c) && c.QueryParam("status") == "" {
		query = query.Where("status <> ?", models.TournamentDraft)
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.Tournament{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch tournaments", nil))
	}

	var tournaments []models.Tournament
	if err := query.Order("start_date desc, id desc").Find(&tournaments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch tournaments", nil))
	}
	response := mappers.ToTournamentResponseList(tournaments)
	for i, tournament := range tournaments {
		if tournament.Status == models.TournamentCompleted {
			response[i].Podium = tsvc.ToPodiumResponse(tsvc.Winners(tournament))
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(response,
		"Tournaments fetched successfully", finishPaging(meta, paging, len(tournaments))))
}

// GetByID godoc
// @Summary Get tournament by ID
// @Description Get details of a single tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Router /public/tournaments/{id} [get]
func (h *TournamentHandler) GetByID(c echo.Context) error {
	var tournament models.Tournament
	if err := db.DB.Preload("Fees").Preload("Teams").First(&tournament, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}
	// Groups are what tells the podium a league table has a single winner rather
	// than one per group.
	db.DB.Where("tournament_id = ?", tournament.ID).Find(&tournament.Groups)

	response := mappers.ToTournamentResponse(tournament)
	response.Podium = tsvc.ToPodiumResponse(tsvc.Winners(tournament))

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Tournament fetched successfully", nil))
}

// Create godoc
// @Summary Create a tournament
// @Description Create a new tournament with its full rule set (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param tournament body dtos.TournamentRequest true "Tournament data"
// @Success 201 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Security Bearer
// @Router /admin/tournaments [post]
// @Router /staff/tournaments [post]
func (h *TournamentHandler) Create(c echo.Context) error {
	req := new(dtos.TournamentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Tournament name is required", nil))
	}

	tournament := mappers.ToTournamentModel(*req)
	if err := db.DB.Create(&tournament).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create tournament", nil))
	}

	utils.LogAction(currentUserID(c), "CREATE_TOURNAMENT", "Tournament", tournament.ID, nil, tournament)

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament created successfully", nil))
}

// Update godoc
// @Summary Update a tournament
// @Description Update an existing tournament and its rule set (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param tournament body dtos.TournamentRequest true "Tournament update data"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Security Bearer
// @Router /staff/tournaments/{id} [put]
// @Router /admin/tournaments/{id} [put]
func (h *TournamentHandler) Update(c echo.Context) error {
	var tournament models.Tournament
	if err := db.DB.Preload("Fees").First(&tournament, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	req := new(dtos.TournamentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	before := tournament
	mappers.ApplyTournamentRequest(&tournament, *req)

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// The rate card is replaced wholesale: the client always sends the full list.
		// Unscoped, or a code deleted earlier keeps its row and collides with the
		// unique index the next time the same code is added.
		if err := tx.Unscoped().Where("tournament_id = ?", tournament.ID).
			Delete(&models.TournamentFee{}).Error; err != nil {
			return err
		}
		tournament.Fees = mappers.ToTournamentFeeModels(req.Fees)
		for i := range tournament.Fees {
			tournament.Fees[i].TournamentID = tournament.ID
		}
		return tx.Session(&gorm.Session{FullSaveAssociations: true}).Save(&tournament).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update tournament", nil))
	}

	utils.LogAction(currentUserID(c), "UPDATE_TOURNAMENT", "Tournament", tournament.ID, before, tournament)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament updated successfully", nil))
}

// Delete godoc
// @Summary Delete a tournament
// @Description Delete a tournament together with its groups, matches and fixtures (Admin only)
// @Tags tournaments
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Security Bearer
// @Router /admin/tournaments/{id} [delete]
func (h *TournamentHandler) Delete(c echo.Context) error {
	var tournament models.Tournament
	if err := db.DB.First(&tournament, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var matchIDs []uint
		tx.Model(&models.Match{}).Where("tournament_id = ?", tournament.ID).Pluck("id", &matchIDs)

		if len(matchIDs) > 0 {
			if err := tx.Where("match_id IN ?", matchIDs).Delete(&models.MatchEvent{}).Error; err != nil {
				return err
			}
			if err := tx.Where("match_id IN ?", matchIDs).Delete(&models.MatchLineup{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("tournament_id = ?", tournament.ID).Delete(&models.Match{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tournament_id = ?", tournament.ID).Delete(&models.Suspension{}).Error; err != nil {
			return err
		}

		var groupIDs []uint
		tx.Model(&models.TournamentGroup{}).Where("tournament_id = ?", tournament.ID).Pluck("id", &groupIDs)
		if len(groupIDs) > 0 {
			if err := tx.Exec("DELETE FROM tournament_group_teams WHERE tournament_group_id IN ?", groupIDs).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("tournament_id = ?", tournament.ID).Delete(&models.TournamentGroup{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("tournament_id = ?", tournament.ID).
			Delete(&models.TournamentFee{}).Error; err != nil {
			return err
		}
		if err := tx.Where("tournament_id = ?", tournament.ID).
			Delete(&models.RegistrationWaiver{}).Error; err != nil {
			return err
		}
		// Teams survive the tournament; they are only unlinked from it.
		if err := tx.Model(&models.Team{}).Where("tournament_id = ?", tournament.ID).Update("tournament_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(&tournament).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete tournament", nil))
	}

	utils.LogAction(currentUserID(c), "DELETE_TOURNAMENT", "Tournament", tournament.ID, tournament, nil)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament deleted successfully", nil))
}
