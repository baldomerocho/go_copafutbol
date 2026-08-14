package handlers

import (
	"net/http"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type DashboardHandler struct{}

// GetAdminStats godoc
// @Summary Get admin dashboard statistics
// @Description Provides a high-level overview of the entire system
// @Tags dashboard
// @Produce json
// @Success 200 {object} dtos.BaseResponse[dtos.AdminDashboardResponse]
// @Security Bearer
// @Router /admin/dashboard [get]
func (h *DashboardHandler) GetAdminStats(c echo.Context) error {
	var stats dtos.AdminDashboardResponse

	db.DB.Model(&models.Tournament{}).Count(&stats.TotalTournaments)
	db.DB.Model(&models.Team{}).Count(&stats.TotalTeams)
	db.DB.Model(&models.User{}).Count(&stats.TotalUsers)

	var revenue float64
	db.DB.Model(&models.Payment{}).Where("status = ?", models.PaymentApproved).Select("SUM(amount)").Scan(&revenue)
	stats.TotalRevenue = revenue

	db.DB.Model(&models.Payment{}).Where("status = ?", models.PaymentPending).Count(&stats.PendingPayments)
	db.DB.Model(&models.Match{}).Where("status = ?", models.MatchLive).Count(&stats.ActiveMatches)

	return c.JSON(http.StatusOK, dtos.NewResponse(stats, "Admin stats fetched successfully", nil))
}

// GetStaffStats godoc
// @Summary Get staff dashboard statistics
// @Description Provides an operational overview for tournament staff
// @Tags dashboard
// @Produce json
// @Success 200 {object} dtos.BaseResponse[dtos.StaffDashboardResponse]
// @Security Bearer
// @Router /staff/dashboard [get]
func (h *DashboardHandler) GetStaffStats(c echo.Context) error {
	var stats dtos.StaffDashboardResponse

	db.DB.Model(&models.Tournament{}).Where("status = ?", "ongoing").Count(&stats.ActiveTournaments)
	db.DB.Model(&models.Match{}).Where("status = ?", models.MatchScheduled).Count(&stats.UpcomingMatches)
	db.DB.Model(&models.Payment{}).Where("status = ?", models.PaymentPending).Count(&stats.PendingPayments)
	db.DB.Model(&models.MatchEvent{}).Count(&stats.RecentEvents)

	return c.JSON(http.StatusOK, dtos.NewResponse(stats, "Staff stats fetched successfully", nil))
}

// GetManagerStats godoc
// @Summary Get manager dashboard statistics
// @Description Provides a personal overview for team managers
// @Tags dashboard
// @Produce json
// @Success 200 {object} dtos.BaseResponse[dtos.ManagerDashboardResponse]
// @Security Bearer
// @Router /manager/dashboard [get]
func (h *DashboardHandler) GetManagerStats(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	managerID := uint(userClaims["user_id"].(float64))

	var stats dtos.ManagerDashboardResponse

	db.DB.Model(&models.Team{}).Where("manager_id = ?", managerID).Count(&stats.MyTeams)

	// Registrations, not people: the same player on two of the manager's squads
	// counts once per squad, which is what a delegate expects to see.
	db.DB.Model(&models.TeamPlayer{}).
		Joins("join teams on teams.id = team_players.team_id").
		Where("teams.manager_id = ?", managerID).
		Count(&stats.TotalPlayers)

	db.DB.Model(&models.Match{}).
		Where("status = ? AND (home_team_id IN (select id from teams where manager_id = ?) OR away_team_id IN (select id from teams where manager_id = ?))",
			models.MatchScheduled, managerID, managerID).
		Count(&stats.UpcomingMatches)

	// Payment Status (simplified overall percentage)
	var totalExpected float64
	var totalPaid float64

	// This is complex to calculate accurately here without knowing tournament details,
	// so we'll do a simplified version based on approved vs pending payments for their teams.
	db.DB.Model(&models.Payment{}).Where("manager_id = ? AND status = ?", managerID, models.PaymentApproved).Select("SUM(amount)").Scan(&totalPaid)
	db.DB.Model(&models.Payment{}).Where("manager_id = ? AND status IN (?, ?)", managerID, models.PaymentPending, models.PaymentApproved).Select("SUM(amount)").Scan(&totalExpected)

	if totalExpected > 0 {
		stats.PaymentsStatus = (totalPaid / totalExpected) * 100
	} else {
		stats.PaymentsStatus = 100
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(stats, "Manager stats fetched successfully", nil))
}
