package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/services/cache"
	"github.com/labstack/echo/v4"
)

// Health godoc
// @Summary Service health
// @Description Reports whether the API is up and the database answers
// @Tags system
// @Produce json
// @Success 200 {object} dtos.BaseResponse[map[string]string]
// @Failure 503 {object} dtos.BaseResponse[map[string]string]
// @Router /health [get]
func Health(c echo.Context) error {
	status := map[string]string{"api": "ok", "database": "ok", "cache": cache.Backend()}

	sqlDB, err := db.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		status["database"] = "unreachable"
		return c.JSON(http.StatusServiceUnavailable, dtos.NewResponse(status, "Service degraded", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(status, "Service healthy", nil))
}
