package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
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
// @Param payment body models.Payment true "Payment data"
// @Success 201 {object} models.Payment
// @Security BearerAuth
// @Router /payments [post]
func (h *PaymentHandler) Create(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	userID := uint(userClaims["user_id"].(float64))

	payment := new(models.Payment)
	if err := c.Bind(payment); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	payment.ManagerID = userID
	payment.Status = models.PaymentPending

	if err := db.DB.Create(payment).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not register payment"})
	}

	return c.JSON(http.StatusCreated, payment)
}

// GetAll godoc
// @Summary List all payments
// @Description List payments based on user role
// @Tags payments
// @Produce  json
// @Success 200 {array} models.Payment
// @Security BearerAuth
// @Router /payments [get]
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
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Could not fetch payments"})
	}

	return c.JSON(http.StatusOK, payments)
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
// @Success 200 {object} models.Payment
// @Security BearerAuth
// @Router /payments/{id}/status [put]
func (h *PaymentHandler) UpdateStatus(c echo.Context) error {
	id := c.Param("id")
	req := new(UpdatePaymentStatusRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request"})
	}

	var payment models.Payment
	if err := db.DB.First(&payment, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Payment not found"})
	}

	payment.Status = req.Status
	db.DB.Save(&payment)

	return c.JSON(http.StatusOK, payment)
}
