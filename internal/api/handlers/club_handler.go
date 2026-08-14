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

type ClubHandler struct{}

// scopeToOwnedClubs narrows a club query to the caller's own clubs when the
// caller is a manager, mirroring how teams are scoped.
func scopeToOwnedClubs(c echo.Context, query *gorm.DB) *gorm.DB {
	if isManager(c) {
		return query.Where("manager_id = ?", currentUserID(c))
	}
	return query
}

// GetAll godoc
// @Summary List clubs
// @Description Institutions and the squads they field. Managers see only their own.
// @Tags clubs
// @Produce  json
// @Param search query string false "Filter by name"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page"
// @Success 200 {object} dtos.BaseResponse[[]dtos.ClubResponse]
// @Security Bearer
// @Router /manager/clubs [get]
func (h *ClubHandler) GetAll(c echo.Context) error {
	query := db.DB.Preload("Manager").Preload("Teams").Preload("Teams.Tournament")

	if search := c.QueryParam("search"); search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(scopeToOwnedClubs(c, query), &models.Club{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch clubs", nil))
	}

	var clubs []models.Club
	if err := query.Order("name asc").Find(&clubs).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch clubs", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToClubResponseList(clubs),
		"Clubs fetched successfully", finishPaging(meta, paging, len(clubs))))
}

// GetByID godoc
// @Summary Get a club
// @Description Club detail with every squad it fields
// @Tags clubs
// @Produce  json
// @Param id path int true "Club ID"
// @Success 200 {object} dtos.BaseResponse[dtos.ClubResponse]
// @Router /public/clubs/{id} [get]
func (h *ClubHandler) GetByID(c echo.Context) error {
	var club models.Club
	err := db.DB.Preload("Manager").Preload("Teams").Preload("Teams.Tournament").
		First(&club, c.Param("id")).Error
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Club not found", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToClubResponse(club), "Club fetched successfully", nil))
}

// Create godoc
// @Summary Create a club
// @Description Register an institution. Managers become the club's own contact.
// @Tags clubs
// @Accept  json
// @Produce  json
// @Param club body dtos.ClubRequest true "Club data"
// @Success 201 {object} dtos.BaseResponse[dtos.ClubResponse]
// @Security Bearer
// @Router /manager/clubs [post]
func (h *ClubHandler) Create(c echo.Context) error {
	req := new(dtos.ClubRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Club name is required", nil))
	}

	club := mappers.ToClubModel(*req)
	if isManager(c) || club.ManagerID == 0 {
		club.ManagerID = currentUserID(c)
	}

	if err := db.DB.Create(&club).Error; err != nil {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "A club with that name already exists", nil))
	}

	db.DB.Preload("Manager").First(&club, club.ID)

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToClubResponse(club), "Club created successfully", nil))
}

// Update godoc
// @Summary Update a club
// @Tags clubs
// @Accept  json
// @Produce  json
// @Param id path int true "Club ID"
// @Param club body dtos.ClubRequest true "Club data"
// @Success 200 {object} dtos.BaseResponse[dtos.ClubResponse]
// @Security Bearer
// @Router /manager/clubs/{id} [put]
func (h *ClubHandler) Update(c echo.Context) error {
	req := new(dtos.ClubRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var club models.Club
	if err := scopeToOwnedClubs(c, db.DB.Where("id = ?", c.Param("id"))).First(&club).Error; err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	if req.Name != "" {
		club.Name = req.Name
	}
	club.ShortName = req.ShortName
	club.LogoURL = req.LogoURL
	club.Location = req.Location
	club.FoundedIn = req.FoundedIn
	if !isManager(c) && req.ManagerID != 0 {
		club.ManagerID = req.ManagerID
	}

	if err := db.DB.Save(&club).Error; err != nil {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Could not update the club — the name may be taken", nil))
	}

	db.DB.Preload("Manager").Preload("Teams").First(&club, club.ID)

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToClubResponse(club), "Club updated successfully", nil))
}

// Delete godoc
// @Summary Delete a club
// @Description Delete a club that has no squads left
// @Tags clubs
// @Produce  json
// @Param id path int true "Club ID"
// @Success 200 {object} dtos.BaseResponse[dtos.ClubResponse]
// @Security Bearer
// @Router /admin/clubs/{id} [delete]
func (h *ClubHandler) Delete(c echo.Context) error {
	var club models.Club
	if err := scopeToOwnedClubs(c, db.DB.Where("id = ?", c.Param("id"))).First(&club).Error; err != nil {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You don't have permission to manage this club", nil))
	}

	var squads int64
	db.DB.Model(&models.Team{}).Where("club_id = ?", club.ID).Count(&squads)
	if squads > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil,
			"The club still fields squads. Delete them first.", nil))
	}

	if err := db.DB.Delete(&club).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete the club", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToClubResponse(club), "Club deleted successfully", nil))
}
