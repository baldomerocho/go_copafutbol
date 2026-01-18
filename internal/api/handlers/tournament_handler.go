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

type TournamentHandler struct{}

// GetAll godoc
// @Summary Get all tournaments
// @Description Get a list of all tournaments with their teams and extra prices
// @Tags tournaments
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.TournamentResponse]
// @Router /public/tournaments [get]
func (h *TournamentHandler) GetAll(c echo.Context) error {
	var tournaments []models.Tournament
	if err := db.DB.Preload("ExtraPrices").Find(&tournaments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch tournaments", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTournamentResponseList(tournaments), "Tournaments fetched successfully", nil))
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
	id := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("ExtraPrices").First(&tournament, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament fetched successfully", nil))
}

// Create godoc
// @Summary Create a tournament
// @Description Create a new tournament (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param tournament body dtos.TournamentRequest true "Tournament data"
// @Success 201 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Security Bearer
// @Router /admin/tournaments [post]
func (h *TournamentHandler) Create(c echo.Context) error {
	req := new(dtos.TournamentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	tournament := mappers.ToTournamentModel(*req)
	if err := db.DB.Create(&tournament).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create tournament", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament created successfully", nil))
}

// Update godoc
// @Summary Update a tournament
// @Description Update an existing tournament (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param tournament body dtos.TournamentRequest true "Tournament update data"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentResponse]
// @Security Bearer
// @Router /staff/tournaments/{id} [put]
func (h *TournamentHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("ExtraPrices").First(&tournament, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	req := new(dtos.TournamentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	// Update fields
	updatedTournament := mappers.ToTournamentModel(*req)
	tournament.Name = updatedTournament.Name
	tournament.Description = updatedTournament.Description
	tournament.Location = updatedTournament.Location
	tournament.StartDate = updatedTournament.StartDate
	tournament.EndDate = updatedTournament.EndDate
	tournament.Status = updatedTournament.Status
	tournament.EnrollmentPrice = updatedTournament.EnrollmentPrice
	tournament.ExtraPrices = updatedTournament.ExtraPrices

	if err := db.DB.Session(&gorm.Session{FullSaveAssociations: true}).Save(&tournament).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update tournament", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToTournamentResponse(tournament), "Tournament updated successfully", nil))
}

// Delete godoc
// @Summary Delete a tournament
// @Description Delete a tournament (Admin only)
// @Tags tournaments
// @Param id path int true "Tournament ID"
// @Success 204
// @Security Bearer
// @Router /admin/tournaments/{id} [delete]
func (h *TournamentHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if err := db.DB.Delete(&models.Tournament{}, id).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete tournament", nil))
	}
	return c.NoContent(http.StatusNoContent)
}
