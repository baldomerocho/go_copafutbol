package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type SettingHandler struct{}

// GetAll godoc
// @Summary Get all system settings
// @Description Get a list of all system and provider configurations (Admin only)
// @Tags settings
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.SettingResponse]
// @Security Bearer
// @Router /admin/settings [get]
func (h *SettingHandler) GetAll(c echo.Context) error {
	var settings []models.Setting
	if err := db.DB.Find(&settings).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "General settings fetch error", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToSettingResponseList(settings), "Settings fetched successfully", nil))
}

// GetByKey godoc
// @Summary Get setting detail
// @Description Get specific configuration (Admin only)
// @Tags settings
// @Produce  json
// @Param key path string true "Setting key"
// @Success 200 {object} dtos.BaseResponse[dtos.SettingResponse]
// @Security Bearer
// @Router /admin/settings/{key} [get]
func (h *SettingHandler) GetByKey(c echo.Context) error {
	key := c.Param("key")
	var setting models.Setting
	if err := db.DB.Where("key = ?", key).First(&setting).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Setting not found: "+key, nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToSettingResponse(setting), "Setting fetched successfully", nil))
}

// GetAppConfig godoc
// @Summary Get public application configuration
// @Description Get branding, logo and currency settings
// @Tags settings
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[dtos.SettingAppPublicResponse]
// @Router /public/settings/app [get]
func (h *SettingHandler) GetAppConfig(c echo.Context) error {
	var setting models.Setting
	// Using hardcoded key to ensure public access is restricted to 'app'
	if err := db.DB.Where("key = ?", "app").First(&setting).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "System not yet configured. Please contact admin.", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToSettingAppPublicResponse(setting), "App configuration fetched successfully", nil))
}

// GetCatalogs godoc
// @Summary Get public application configuration
// @Description Get branding, logo and currency settings
// @Tags settings
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[dtos.SettingAppPublicResponse]
// @Router /public/settings/catalogs [get]
func (h *SettingHandler) GetCatalogs(c echo.Context) error {
	var setting models.Setting
	// Using hardcoded key to ensure public access is restricted to 'app'
	if err := db.DB.Where("key = ?", "catalogs").First(&setting).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "System not yet configured. Please contact admin.", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToSettingAppPublicResponse(setting), "App configuration fetched successfully", nil))
}

// Upsert godoc
// @Summary Create or update a setting
// @Description Create or update a system configuration (Admin only)
// @Tags settings
// @Accept  json
// @Produce  json
// @Param setting body dtos.SettingRequest true "Setting data"
// @Success 200 {object} dtos.BaseResponse[dtos.SettingResponse]
// @Security Bearer
// @Router /admin/settings [post]
func (h *SettingHandler) Upsert(c echo.Context) error {
	req := new(dtos.SettingRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var setting models.Setting
	db.DB.Where("key = ?", req.Key).First(&setting)

	if setting.ID == 0 {
		setting = mappers.ToSettingModel(*req)
		if err := db.DB.Create(&setting).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create setting", nil))
		}
	} else {
		setting.Metadata = mappers.ToSettingModel(*req).Metadata
		if err := db.DB.Save(&setting).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update setting", nil))
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToSettingResponse(setting), "Setting saved successfully", nil))
}
