package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type TournamentHandler struct{}

// GetAll godoc
// @Summary Get all tournaments
// @Description Get a list of all tournaments with their teams
// @Tags tournaments
// @Produce  json
// @Success 200 {array} models.Tournament
// @Router /api/tournaments [get]
func (h *TournamentHandler) GetAll(c echo.Context) error {
	var tournaments []models.Tournament
	if err := db.DB.Preload("Teams").Find(&tournaments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not fetch tournaments"})
	}
	return c.JSON(http.StatusOK, tournaments)
}

// GetByID godoc
// @Summary Get tournament by ID
// @Description Get details of a single tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} models.Tournament
// @Router /api/tournaments/{id} [get]
func (h *TournamentHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("Teams").First(&tournament, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Tournament not found"})
	}
	return c.JSON(http.StatusOK, tournament)
}

// Create godoc
// @Summary Create a tournament
// @Description Create a new tournament (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param tournament body models.Tournament true "Tournament data"
// @Success 201 {object} models.Tournament
// @Security ApiKeyAuth
// @Router /api/tournaments [post]
func (h *TournamentHandler) Create(c echo.Context) error {
	tournament := new(models.Tournament)
	if err := c.Bind(tournament); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	if err := db.DB.Create(tournament).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not create tournament"})
	}

	return c.JSON(http.StatusCreated, tournament)
}

// Update godoc
// @Summary Update a tournament
// @Description Update an existing tournament (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param tournament body models.Tournament true "Tournament update data"
// @Success 200 {object} models.Tournament
// @Security ApiKeyAuth
// @Router /api/tournaments/{id} [put]
func (h *TournamentHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.First(&tournament, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Tournament not found"})
	}

	if err := c.Bind(&tournament); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	db.DB.Save(&tournament)
	return c.JSON(http.StatusOK, tournament)
}

// Delete godoc
// @Summary Delete a tournament
// @Description Delete a tournament (Admin only)
// @Tags tournaments
// @Param id path int true "Tournament ID"
// @Success 204
// @Security ApiKeyAuth
// @Router /api/tournaments/{id} [delete]
func (h *TournamentHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if err := db.DB.Delete(&models.Tournament{}, id).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not delete tournament"})
	}
	return c.NoContent(http.StatusNoContent)
}
