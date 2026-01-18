package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type AuditHandler struct{}

// GetAll godoc
// @Summary Get all audit logs
// @Description Retrieve system-wide audit logs (Admin only)
// @Tags admin
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.AuditLogResponse]
// @Security Bearer
// @Router /admin/audit-logs [get]
func (h *AuditHandler) GetAll(c echo.Context) error {
	var logs []models.AuditLog
	db.DB.Preload("User").Order("timestamp DESC").Find(&logs)

	response := make([]dtos.AuditLogResponse, len(logs))
	for i, l := range logs {
		response[i] = dtos.AuditLogResponse{
			ID:        l.ID,
			UserEmail: l.User.Email,
			Action:    l.Action,
			Entity:    l.Entity,
			EntityID:  l.EntityID,
			OldValue:  l.OldValue,
			NewValue:  l.NewValue,
			Timestamp: l.Timestamp,
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Audit logs fetched successfully", nil))
}
