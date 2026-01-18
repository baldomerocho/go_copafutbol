package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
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
func (h *FieldHandler) Create(c echo.Context) error {
	req := new(dtos.FieldRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	field := models.Field{
		Name:     req.Name,
		Location: req.Location,
		Capacity: req.Capacity,
	}

	if err := db.DB.Create(&field).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create field", nil))
	}

	response := dtos.FieldResponse{
		ID:        field.ID,
		Name:      field.Name,
		Location:  field.Location,
		Capacity:  field.Capacity,
		CreatedAt: field.CreatedAt,
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(response, "Field created successfully", nil))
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
	db.DB.Find(&fields)

	response := make([]dtos.FieldResponse, len(fields))
	for i, f := range fields {
		response[i] = dtos.FieldResponse{
			ID:        f.ID,
			Name:      f.Name,
			Location:  f.Location,
			Capacity:  f.Capacity,
			CreatedAt: f.CreatedAt,
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Fields fetched successfully", nil))
}
