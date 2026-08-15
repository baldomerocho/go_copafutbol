package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type PaymentHandler struct{}

// Create godoc
// @Summary Register a payment
// @Description Create a new payment record (Manager only)
// @Tags payments
// @Accept  json
// @Produce  json
// @Param payment body dtos.PaymentRequest true "Payment data"
// @Success 201 {object} dtos.BaseResponse[dtos.PaymentResponse]
// @Security Bearer
// @Router /manager/payments [post]
func (h *PaymentHandler) Create(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	req := new(dtos.PaymentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	// Verify team ownership if manager
	var team models.Team
	if err := db.DB.First(&team, req.TeamID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Team not found", nil))
	}

	if role == models.RoleManager && team.ManagerID != userID {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You do not have permission to register payments for this team", nil))
	}

	payment := mappers.ToPaymentModel(*req)
	payment.ManagerID = team.ManagerID
	payment.Status = models.PaymentPending

	// Fetch tournament to validate deadline and capacity
	var tournament models.Tournament
	if err := db.DB.First(&tournament, req.TournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	if req.Type == models.PaymentTypeEnrollment {
		// Validate Deadline
		if tournament.PaymentDeadline != nil && time.Now().After(*tournament.PaymentDeadline) {
			payment.Status = models.PaymentRejected
		}

		// Validate Capacity (Only if not already enrolled)
		var team models.Team
		db.DB.First(&team, req.TeamID)
		if team.TournamentID == nil || *team.TournamentID != tournament.ID {
			var enrolledCount int64
			db.DB.Model(&models.Team{}).Where("tournament_id = ?", tournament.ID).Count(&enrolledCount)
			if tournament.MaxTeams > 0 && int(enrolledCount) >= tournament.MaxTeams {
				payment.Status = models.PaymentRejected
			}
		}
	} else if req.Type == models.PaymentTypeFine && req.MatchEventID != nil {
		var fine models.MatchEvent
		if err := db.DB.First(&fine, req.MatchEventID).Error; err != nil {
			return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Fine not found", nil))
		}
		// Linking fine amount if not provided
		if payment.Amount == 0 {
			payment.Amount = fine.FineAmount
		}
	}

	if err := db.DB.Create(&payment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not register payment", nil))
	}

	msg := "Payment registered successfully"
	if payment.Status == models.PaymentRejected {
		msg = "Payment registered but automatically rejected (deadline passed or tournament full)"
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToPaymentResponse(payment), msg, nil))
}

// GetAll godoc
// @Summary List all payments
// @Description List payments based on user role
// @Tags payments
// @Produce  json
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by type"
// @Param tournament_id query int false "Filter by tournament"
// @Param search query string false "Filter by team, tournament or reference"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.PaymentResponse]
// @Security Bearer
// @Router /manager/payments [get]
// paymentFilters applies the caller's scope and the query filters. Summary and
// listing share it so the headline amounts always describe the same set of rows
// the table is paging through.
func paymentFilters(c echo.Context, query *gorm.DB, role models.UserRole, userID uint) *gorm.DB {
	if role == models.RoleManager {
		query = query.Where("manager_id = ?", userID)
	}
	if status := strings.TrimSpace(c.QueryParam("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if kind := strings.TrimSpace(c.QueryParam("type")); kind != "" {
		query = query.Where("type = ?", kind)
	}
	if tournamentID := strings.TrimSpace(c.QueryParam("tournament_id")); tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	// The team and tournament names live on other tables, which is exactly what the
	// box on screen searches, so the filter has to reach them.
	if search := strings.TrimSpace(c.QueryParam("search")); search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"external_id ILIKE ?"+
				" OR team_id IN (SELECT id FROM teams WHERE name ILIKE ?)"+
				" OR tournament_id IN (SELECT id FROM tournaments WHERE name ILIKE ?)",
			like, like, like)
	}
	return query
}

// Summary godoc
// @Summary Payment totals
// @Description Amounts by status over every payment matching the filters, not just
// @Description the page on screen — the headline figures would otherwise be wrong.
// @Tags payments
// @Produce  json
// @Param status query string false "Filter by status"
// @Param type query string false "Filter by type"
// @Param tournament_id query int false "Filter by tournament"
// @Param search query string false "Filter by team, tournament or reference"
// @Success 200 {object} dtos.BaseResponse[dtos.PaymentSummaryResponse]
// @Security Bearer
// @Router /manager/payments/summary [get]
func (h *PaymentHandler) Summary(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var rows []struct {
		Status models.PaymentStatus
		Total  float64
		Count  int64
	}
	if err := paymentFilters(c, db.DB.Model(&models.Payment{}), role, userID).
		Select("status, SUM(amount) as total, COUNT(*) as count").
		Group("status").
		Scan(&rows).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not summarise payments", nil))
	}

	summary := dtos.PaymentSummaryResponse{}
	for _, row := range rows {
		summary.Count += row.Count
		switch row.Status {
		case models.PaymentApproved:
			summary.Approved = row.Total
		case models.PaymentPending:
			summary.Pending = row.Total
		case models.PaymentRejected:
			summary.Rejected = row.Total
		}
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(summary, "Payment summary fetched successfully", nil))
}

func (h *PaymentHandler) GetAll(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var payments []models.Payment
	query := paymentFilters(c, db.DB, role, userID)

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.Payment{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch payments", nil))
	}

	if err := query.
		Preload("Team", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		Preload("Tournament", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		Order("created_at desc").
		Find(&payments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch payments", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponseList(payments),
		"Payments fetched successfully", finishPaging(meta, paging, len(payments))))
}

type UpdatePaymentStatusRequest struct {
	Status models.PaymentStatus `json:"status" validate:"required" example:"approved"`
}

// UpdateStatus godoc
// @Summary Update payment status
// @Description Update the status of a payment (Admin/Staff only)
// @Tags payments
// @Accept  json
// @Produce  json
// @Param id path int true "Payment ID"
// @Param body body UpdatePaymentStatusRequest true "Status update"
// @Success 200 {object} dtos.BaseResponse[dtos.PaymentResponse]
// @Security Bearer
// @Router /staff/payments/{id}/status [put]
func (h *PaymentHandler) UpdateStatus(c echo.Context) error {
	id := c.Param("id")
	req := new(UpdatePaymentStatusRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var payment models.Payment
	if err := db.DB.First(&payment, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Payment not found", nil))
	}

	payment.Status = req.Status
	db.DB.Save(&payment)

	// Notify Manager
	msg := fmt.Sprintf("El estado de tu pago por %.2f ha sido actualizado a: %s", payment.Amount, payment.Status)
	notifications.GlobalService.Notify(payment.ManagerID, msg)

	// If it's a fine payment and it's approved, mark the fine as paid
	if payment.Type == models.PaymentTypeFine && payment.MatchEventID != nil && payment.Status == models.PaymentApproved {
		db.DB.Model(&models.MatchEvent{}).Where("id = ?", payment.MatchEventID).Update("is_paid", true)
	}

	// Paying for an authorisation is what frees the player in a tournament that
	// demands the money up front.
	if payment.Type == models.PaymentTypeWaiver && payment.Status == models.PaymentApproved {
		releaseWaiverPlayer(payment.ID)
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponse(payment), "Payment status updated successfully", nil))
}

// GetByID godoc
// @Summary Get payment details
// @Description Get full details of a payment (Admin/Staff only)
// @Tags payments
// @Produce  json
// @Param id path int true "Payment ID"
// @Success 200 {object} dtos.BaseResponse[dtos.PaymentResponse]
// @Security Bearer
// @Router /staff/payments/{id} [get]
func (h *PaymentHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var payment models.Payment
	if err := db.DB.First(&payment, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Payment not found", nil))
	}

	// Managers can only see their own payments
	if role == models.RoleManager && payment.ManagerID != userID {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Access denied", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponse(payment), "Payment fetched successfully", nil))
}

// Update godoc
// @Summary Update payment details
// @Description Update payment amount or external reference (Admin/Staff only)
// @Tags payments
// @Accept  json
// @Produce  json
// @Param id path int true "Payment ID"
// @Param payment body dtos.PaymentRequest true "Payment data"
// @Success 200 {object} dtos.BaseResponse[dtos.PaymentResponse]
// @Security Bearer
// @Router /staff/payments/{id} [put]
func (h *PaymentHandler) Update(c echo.Context) error {
	id := c.Param("id")
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	req := new(dtos.PaymentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var payment models.Payment
	if err := db.DB.First(&payment, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Payment not found", nil))
	}

	// Only owners, staff or admin can update
	if role == models.RoleManager && payment.ManagerID != userID {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Access denied", nil))
	}

	// Update fields
	payment.Amount = req.Amount
	payment.ExternalID = req.ExternalID
	payment.Type = req.Type

	if err := db.DB.Save(&payment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update payment", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponse(payment), "Payment updated successfully", nil))
}

// Delete godoc
// @Summary Delete a payment
// @Description Delete a payment record (Admin/Staff only)
// @Tags payments
// @Param id path int true "Payment ID"
// @Success 204 "No Content"
// @Security Bearer
// @Router /staff/payments/{id} [delete]
func (h *PaymentHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var payment models.Payment
	if err := db.DB.First(&payment, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Payment not found", nil))
	}

	// Only owners, staff or admin can delete
	if role == models.RoleManager && payment.ManagerID != userID {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Access denied", nil))
	}

	if err := db.DB.Delete(&payment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete payment", nil))
	}

	return c.NoContent(http.StatusNoContent)
}
