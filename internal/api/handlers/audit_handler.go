package handlers

import (
	"net/http"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
)

type AuditHandler struct{}

// GetAll godoc
// @Summary Get all audit logs
// @Description Retrieve system-wide audit logs (Admin only). This table only grows,
// @Description so it is paginated and filterable by entity and by actor.
// @Tags admin
// @Produce  json
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Param entity query string false "Filter by entity, e.g. match"
// @Param action query string false "Filter by action"
// @Param user_id query int false "Filter by the user who acted"
// @Success 200 {object} dtos.BaseResponse[[]dtos.AuditLogResponse]
// @Security Bearer
// @Router /admin/audit-logs [get]
func (h *AuditHandler) GetAll(c echo.Context) error {
	query := db.DB.Model(&models.AuditLog{})

	if entity := strings.TrimSpace(c.QueryParam("entity")); entity != "" {
		query = query.Where("entity = ?", entity)
	}
	if action := strings.TrimSpace(c.QueryParam("action")); action != "" {
		query = query.Where("action = ?", action)
	}
	if userID := strings.TrimSpace(c.QueryParam("user_id")); userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.AuditLog{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch audit logs", nil))
	}

	var logs []models.AuditLog
	if err := query.Preload("User").Order("timestamp DESC").Find(&logs).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch audit logs", nil))
	}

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

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Audit logs fetched successfully",
		finishPaging(meta, paging, len(response))))
}
