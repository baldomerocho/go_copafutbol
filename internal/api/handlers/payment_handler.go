package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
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

	req := new(dtos.PaymentRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	payment := mappers.ToPaymentModel(*req)
	payment.ManagerID = userID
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
// @Success 200 {object} dtos.BaseResponse[[]dtos.PaymentResponse]
// @Security Bearer
// @Router /manager/payments [get]
func (h *PaymentHandler) GetAll(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))
	role := models.UserRole(userClaims["role"].(string))

	var payments []models.Payment
	query := db.DB

	if role == models.RoleManager {
		query = query.Where("manager_id = ?", userID)
	}

	if err := query.Find(&payments).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch payments", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponseList(payments), "Payments fetched successfully", nil))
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

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToPaymentResponse(payment), "Payment status updated successfully", nil))
}
