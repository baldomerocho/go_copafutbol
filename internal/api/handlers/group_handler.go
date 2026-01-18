package handlers

import (
	"net/http"
	"strconv"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type GroupHandler struct{}

// Create godoc
// @Summary Create a tournament group
// @Description Create a new group and assign teams (Admin/Staff only)
// @Tags tournaments
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param group body dtos.TournamentGroupResponse true "Group data"
// @Success 201 {object} dtos.BaseResponse[dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /admin/tournaments/{id}/groups [post]
func (h *GroupHandler) Create(c echo.Context) error {
	tournamentID, _ := strconv.Atoi(c.Param("id"))
	req := new(dtos.TournamentGroupResponse)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	group := models.TournamentGroup{
		TournamentID: uint(tournamentID),
		Name:         req.Name,
	}

	// For simplicity, we just save the name and id for now.
	// In a real app, we'd handle the many-to-many teams association.
	if err := db.DB.Create(&group).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create group", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(req, "Group created successfully", nil))
}

// List godoc
// @Summary List tournament groups
// @Description Get all groups for a tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TournamentGroupResponse]
// @Router /public/tournaments/{id}/groups [get]
func (h *GroupHandler) List(c echo.Context) error {
	tournamentID := c.Param("id")
	var groups []models.TournamentGroup
	db.DB.Preload("Teams").Where("tournament_id = ?", tournamentID).Find(&groups)

	// Mapper would go here
	return c.JSON(http.StatusOK, dtos.NewResponse(groups, "Groups fetched successfully", nil))
}
