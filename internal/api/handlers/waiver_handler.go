package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/baldomerocho/copafutbol/internal/utils"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// WaiverHandler owns authorisation requests: a delegate registers someone the
// tournament's rules would stop, and an organizer decides.
type WaiverHandler struct{}

// List godoc
// @Summary List authorisation requests
// @Description Requests to register a player the tournament's squad rules would
// @Description otherwise stop. Managers see only their own teams' requests.
// @Tags waivers
// @Produce  json
// @Param tournament_id query int false "Filter by tournament"
// @Param team_id query int false "Filter by team"
// @Param status query string false "Filter by status (pending, approved, rejected)"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.RegistrationWaiverResponse]
// @Security Bearer
// @Router /manager/waivers [get]
func (h *WaiverHandler) List(c echo.Context) error {
	query := db.DB.Model(&models.RegistrationWaiver{})

	// A manager may only see requests for squads they run.
	if isManager(c) {
		query = query.Where("team_id IN (?)",
			db.DB.Model(&models.Team{}).Select("id").Where("manager_id = ?", currentUserID(c)))
	}

	if tournamentID := strings.TrimSpace(c.QueryParam("tournament_id")); tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if teamID := strings.TrimSpace(c.QueryParam("team_id")); teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}
	if status := strings.TrimSpace(c.QueryParam("status")); status != "" {
		query = query.Where("status = ?", status)
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.RegistrationWaiver{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch requests", nil))
	}

	var waivers []models.RegistrationWaiver
	// Pending first: the list exists to be worked through, and a resolved request
	// is only ever read as history.
	if err := query.Preload("Player").Preload("Team").Preload("Tournament").
		Order("CASE WHEN status = 'pending' THEN 0 ELSE 1 END, created_at desc").
		Find(&waivers).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch requests", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(buildWaiverResponses(waivers),
		"Requests fetched successfully", finishPaging(meta, paging, len(waivers))))
}

// Approve godoc
// @Summary Approve an authorisation request
// @Description Authorises the registration. When the rate card charges for this
// @Description rule the charge is raised as a pending payment, and whether the
// @Description player can be fielded before it clears follows the tournament's own
// @Description late-payment rule — the same one that governs team enrollment.
// @Tags waivers
// @Accept  json
// @Produce  json
// @Param id path int true "Request ID"
// @Param body body dtos.RegistrationWaiverRequest false "Resolution notes"
// @Success 200 {object} dtos.BaseResponse[dtos.RegistrationWaiverResponse]
// @Security Bearer
// @Router /staff/waivers/{id}/approve [post]
func (h *WaiverHandler) Approve(c echo.Context) error {
	return resolveWaiver(c, models.WaiverApproved)
}

// Reject godoc
// @Summary Reject an authorisation request
// @Description Refuses the registration. The player stays on the squad list but
// @Description cannot be fielded; removing them is the delegate's call.
// @Tags waivers
// @Accept  json
// @Produce  json
// @Param id path int true "Request ID"
// @Param body body dtos.RegistrationWaiverRequest false "Resolution notes"
// @Success 200 {object} dtos.BaseResponse[dtos.RegistrationWaiverResponse]
// @Security Bearer
// @Router /staff/waivers/{id}/reject [post]
func (h *WaiverHandler) Reject(c echo.Context) error {
	return resolveWaiver(c, models.WaiverRejected)
}

func resolveWaiver(c echo.Context, outcome models.WaiverStatus) error {
	var waiver models.RegistrationWaiver
	if err := db.DB.Preload("Player").Preload("Team").Preload("Tournament").
		First(&waiver, c.Param("id")).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Request not found", nil))
	}

	if waiver.Status != models.WaiverPending {
		return c.JSON(http.StatusConflict,
			dtos.NewResponse[interface{}](nil, "This request was already resolved", nil))
	}

	req := new(dtos.RegistrationWaiverRequest)
	_ = c.Bind(req)

	var tournament models.Tournament
	db.DB.Preload("Fees").First(&tournament, waiver.TournamentID)

	before := waiver
	resolver := currentUserID(c)
	now := time.Now()
	waiver.Status = outcome
	waiver.Notes = req.Notes
	waiver.ResolvedBy = &resolver
	waiver.ResolvedAt = &now

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if outcome == models.WaiverApproved && waiver.FeeAmount > 0 {
			payment := models.Payment{
				ManagerID:    waiver.Team.ManagerID,
				TeamID:       waiver.TeamID,
				TournamentID: waiver.TournamentID,
				FeeCode:      waiver.Rule,
				Amount:       waiver.FeeAmount,
				Status:       models.PaymentPending,
				Type:         models.PaymentTypeWaiver,
			}
			if err := tx.Create(&payment).Error; err != nil {
				return err
			}
			waiver.PaymentID = &payment.ID
		}
		if err := tx.Save(&waiver).Error; err != nil {
			return err
		}
		return applyWaiverToRoster(tx, waiver, tournament)
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not resolve the request", nil))
	}

	utils.LogAction(resolver, "RESOLVE_WAIVER", "RegistrationWaiver", waiver.ID, before, waiver)
	notifyWaiver(waiver, tournament)

	return c.JSON(http.StatusOK, dtos.NewResponse(buildWaiverResponse(waiver),
		"Request resolved successfully", nil))
}

// applyWaiverToRoster decides whether the player can now be fielded.
//
// A rejected request never frees them. An approved one frees them straight away
// unless the tournament insists on payment up front — the same rule that governs
// team enrollment, so an organizer configures their money policy once.
//
// The player is only freed when *every* request against them is settled: one
// approval does not override a second rule still waiting.
func applyWaiverToRoster(tx *gorm.DB, waiver models.RegistrationWaiver, tournament models.Tournament) error {
	if waiver.Status != models.WaiverApproved {
		return nil
	}

	var blocking int64
	if err := tx.Model(&models.RegistrationWaiver{}).
		Where("team_id = ? AND player_id = ? AND status = ?",
			waiver.TeamID, waiver.PlayerID, models.WaiverPending).
		Count(&blocking).Error; err != nil {
		return err
	}
	if blocking > 0 {
		return nil
	}

	if !tournament.AllowLatePayment && waiver.FeeAmount > 0 {
		// The charge has to clear first; approving the payment is what frees them.
		return nil
	}

	return tx.Model(&models.TeamPlayer{}).
		Where("team_id = ? AND player_id = ?", waiver.TeamID, waiver.PlayerID).
		Update("eligible", true).Error
}

// releaseWaiverPlayer frees a player once the charge for their authorisation is
// approved. Called from the payment handler, which is where that happens.
func releaseWaiverPlayer(paymentID uint) {
	var waiver models.RegistrationWaiver
	if err := db.DB.Where("payment_id = ?", paymentID).First(&waiver).Error; err != nil {
		return
	}

	var tournament models.Tournament
	db.DB.First(&tournament, waiver.TournamentID)

	var blocking int64
	db.DB.Model(&models.RegistrationWaiver{}).
		Where("team_id = ? AND player_id = ? AND status = ?",
			waiver.TeamID, waiver.PlayerID, models.WaiverPending).
		Count(&blocking)
	if blocking > 0 {
		return
	}

	db.DB.Model(&models.TeamPlayer{}).
		Where("team_id = ? AND player_id = ?", waiver.TeamID, waiver.PlayerID).
		Update("eligible", true)
}

func notifyWaiver(waiver models.RegistrationWaiver, tournament models.Tournament) {
	if notifications.GlobalService == nil || waiver.Team == nil {
		return
	}

	verb := "aprobada"
	if waiver.Status == models.WaiverRejected {
		verb = "rechazada"
	}
	message := "La solicitud para inscribir a " + waiver.Player.Name + " en " +
		waiver.Team.Name + " fue " + verb + "."
	if waiver.Status == models.WaiverApproved && waiver.FeeAmount > 0 && !tournament.AllowLatePayment {
		message += " Podrá ser alineado cuando se apruebe el pago correspondiente."
	}
	notifications.GlobalService.Notify(waiver.Team.ManagerID, message)
}

func buildWaiverResponse(waiver models.RegistrationWaiver) dtos.RegistrationWaiverResponse {
	return buildWaiverResponses([]models.RegistrationWaiver{waiver})[0]
}

func buildWaiverResponses(waivers []models.RegistrationWaiver) []dtos.RegistrationWaiverResponse {
	responses := make([]dtos.RegistrationWaiverResponse, len(waivers))
	if len(waivers) == 0 {
		return responses
	}

	// The payment status is what tells a delegate whether an approved request has
	// actually freed the player, so it is worth one batched lookup.
	paymentIDs := make([]uint, 0, len(waivers))
	for _, w := range waivers {
		if w.PaymentID != nil {
			paymentIDs = append(paymentIDs, *w.PaymentID)
		}
	}
	statuses := make(map[uint]models.PaymentStatus, len(paymentIDs))
	if len(paymentIDs) > 0 {
		var payments []models.Payment
		db.DB.Select("id", "status").Where("id IN ?", paymentIDs).Find(&payments)
		for _, p := range payments {
			statuses[p.ID] = p.Status
		}
	}

	for i, w := range waivers {
		response := dtos.RegistrationWaiverResponse{
			ID:           w.ID,
			TournamentID: w.TournamentID,
			TeamID:       w.TeamID,
			PlayerID:     w.PlayerID,
			PlayerName:   w.Player.Name,
			Rule:         w.Rule,
			Detail:       w.Detail,
			Reason:       w.Reason,
			Status:       w.Status,
			FeeAmount:    w.FeeAmount,
			Notes:        w.Notes,
			ResolvedAt:   w.ResolvedAt,
			CreatedAt:    w.CreatedAt,
			PaymentID:    w.PaymentID,
		}
		if w.Team != nil {
			response.TeamName = w.Team.Name
		}
		if w.Tournament != nil {
			response.TournamentName = w.Tournament.Name
			response.Currency = w.Tournament.Currency
		}
		if w.PaymentID != nil {
			response.PaymentStatus = string(statuses[*w.PaymentID])
		}
		responses[i] = response
	}
	return responses
}
