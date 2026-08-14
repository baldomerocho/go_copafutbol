package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type FieldHandler struct{}

// Create godoc
// @Summary Create a field
// @Description Register a new venue/field (Admin/Staff only)
// @Tags fields
// @Accept  json
// @Produce  json
// @Param field body dtos.FieldRequest true "Field data"
// @Success 201 {object} dtos.BaseResponse[dtos.FieldResponse]
// @Security Bearer
// @Router /admin/fields [post]
// @Router /staff/fields [post]
func (h *FieldHandler) Create(c echo.Context) error {
	req := new(dtos.FieldRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	field := mappers.ToFieldModel(*req)
	if err := db.DB.Create(&field).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create field", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToFieldResponse(field), "Field created successfully", nil))
}

// GetAll godoc
// @Summary List all fields
// @Description Get all registered venues
// @Tags fields
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.FieldResponse]
// @Router /public/fields [get]
func (h *FieldHandler) GetAll(c echo.Context) error {
	var fields []models.Field
	if err := db.DB.Order("name asc").Find(&fields).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch fields", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToFieldResponseList(fields), "Fields fetched successfully", nil))
}

// GetByID godoc
// @Summary Get a field
// @Description Get a single venue by ID
// @Tags fields
// @Produce  json
// @Param id path int true "Field ID"
// @Success 200 {object} dtos.BaseResponse[dtos.FieldResponse]
// @Router /public/fields/{id} [get]
func (h *FieldHandler) GetByID(c echo.Context) error {
	var field models.Field
	if err := db.DB.First(&field, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Field not found", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToFieldResponse(field), "Field fetched successfully", nil))
}

// Update godoc
// @Summary Update a field
// @Description Update an existing venue (Admin/Staff only)
// @Tags fields
// @Accept  json
// @Produce  json
// @Param id path int true "Field ID"
// @Param field body dtos.FieldRequest true "Field data"
// @Success 200 {object} dtos.BaseResponse[dtos.FieldResponse]
// @Security Bearer
// @Router /admin/fields/{id} [put]
// @Router /staff/fields/{id} [put]
func (h *FieldHandler) Update(c echo.Context) error {
	req := new(dtos.FieldRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var field models.Field
	if err := db.DB.First(&field, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Field not found", nil))
	}

	field.Name = req.Name
	field.Location = req.Location
	field.Capacity = req.Capacity

	if err := db.DB.Save(&field).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update field", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToFieldResponse(field), "Field updated successfully", nil))
}

// Delete godoc
// @Summary Delete a field
// @Description Delete a venue. Refuses when it still has matches assigned (Admin/Staff only)
// @Tags fields
// @Produce  json
// @Param id path int true "Field ID"
// @Success 200 {object} dtos.BaseResponse[dtos.FieldResponse]
// @Security Bearer
// @Router /admin/fields/{id} [delete]
// @Router /staff/fields/{id} [delete]
func (h *FieldHandler) Delete(c echo.Context) error {
	var field models.Field
	if err := db.DB.First(&field, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Field not found", nil))
	}

	var assigned int64
	db.DB.Model(&models.Match{}).Where("field_id = ?", field.ID).Count(&assigned)
	if assigned > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Field has matches assigned and cannot be deleted", nil))
	}

	if err := db.DB.Delete(&field).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete field", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToFieldResponse(field), "Field deleted successfully", nil))
}
