package mappers

import (
	"encoding/json"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/models"
)

// User Mappers
func ToUserResponse(user models.User) dtos.UserResponse {
	return dtos.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
}

func ToUserResponseList(users []models.User) []dtos.UserResponse {
	res := make([]dtos.UserResponse, len(users))
	for i, u := range users {
		res[i] = ToUserResponse(u)
	}
	return res
}

// Tournament Mappers
func ToTournamentModel(req dtos.TournamentRequest) models.Tournament {
	extraPrices := make([]models.TournamentExtraPrice, len(req.ExtraPrices))
	for i, ep := range req.ExtraPrices {
		extraPrices[i] = models.TournamentExtraPrice{
			Name:   ep.Name,
			Amount: ep.Amount,
		}
	}
	return models.Tournament{
		Name:                req.Name,
		Description:         req.Description,
		Location:            req.Location,
		StartDate:           req.StartDate,
		EndDate:             req.EndDate,
		Status:              req.Status,
		Type:                req.Type,
		FairPlayEnabled:     req.FairPlayEnabled,
		SchedulingDay:       req.SchedulingDay,
		SchedulingStartHour: req.SchedulingStartHour,
		EnrollmentPrice:     req.EnrollmentPrice,
		MaxTeams:            req.MaxTeams,
		AllowLatePayment:    req.AllowLatePayment,
		PaymentDeadline:     req.PaymentDeadline,
		YellowCardThreshold: req.YellowCardThreshold,
		AdvancingCount:      req.AdvancingCount,
		ExtraPrices:         extraPrices,
	}
}

func ToTournamentResponse(tournament models.Tournament) dtos.TournamentResponse {
	extraPrices := make([]dtos.TournamentExtraPriceResponse, len(tournament.ExtraPrices))
	for i, ep := range tournament.ExtraPrices {
		extraPrices[i] = dtos.TournamentExtraPriceResponse{
			ID:     ep.ID,
			Name:   ep.Name,
			Amount: ep.Amount,
		}
	}
	return dtos.TournamentResponse{
		ID:                  tournament.ID,
		Name:                tournament.Name,
		Description:         tournament.Description,
		Location:            tournament.Location,
		StartDate:           tournament.StartDate,
		EndDate:             tournament.EndDate,
		Status:              tournament.Status,
		Type:                tournament.Type,
		FairPlayEnabled:     tournament.FairPlayEnabled,
		SchedulingDay:       tournament.SchedulingDay,
		SchedulingStartHour: tournament.SchedulingStartHour,
		EnrollmentPrice:     tournament.EnrollmentPrice,
		MaxTeams:            tournament.MaxTeams,
		AllowLatePayment:    tournament.AllowLatePayment,
		PaymentDeadline:     tournament.PaymentDeadline,
		YellowCardThreshold: tournament.YellowCardThreshold,
		AdvancingCount:      tournament.AdvancingCount,
		ExtraPrices:         extraPrices,
		CreatedAt:           tournament.CreatedAt,
	}
}

func ToTournamentResponseList(tournaments []models.Tournament) []dtos.TournamentResponse {
	res := make([]dtos.TournamentResponse, len(tournaments))
	for i, t := range tournaments {
		res[i] = ToTournamentResponse(t)
	}
	return res
}

// Team Mappers
func ToTeamModel(req dtos.TeamRequest) models.Team {
	return models.Team{
		Name:         req.Name,
		ManagerID:    req.ManagerID,
		TournamentID: req.TournamentID,
	}
}

func ToSimpleRelation(item any) dtos.SimpleRelation {
	var res dtos.SimpleRelation
	b, _ := json.Marshal(item)
	json.Unmarshal(b, &res)
	return res
}

func ToTeamResponse(team models.Team) dtos.TeamResponse {
	var manager *dtos.UserResponse
	if team.Manager.ID != 0 {
		m := ToUserResponse(team.Manager)
		manager = &m
	}
	return dtos.TeamResponse{
		ID:           team.ID,
		Name:         team.Name,
		ManagerID:    team.ManagerID,
		TournamentID: team.TournamentID,
		Manager:      manager,
		CreatedAt:    team.CreatedAt,
		UpdatedAt:    team.UpdatedAt,
		Players:      ToPlayerResponseList(team.Players),
		Tournament:   ToSimpleRelation(team.Tournament),
	}
}

func ToTeamResponseList(teams []models.Team) []dtos.TeamResponse {
	res := make([]dtos.TeamResponse, len(teams))
	for i, t := range teams {
		res[i] = ToTeamResponse(t)
	}
	return res
}

// Player Mappers
func ToPlayerModel(req dtos.PlayerRequest) models.Player {
	return models.Player{
		Name:   req.Name,
		Number: req.Number,
	}
}

func ToPlayerResponse(player models.Player) dtos.PlayerResponse {
	return dtos.PlayerResponse{
		ID:        player.ID,
		Name:      player.Name,
		TeamID:    player.TeamID,
		Number:    player.Number,
		CreatedAt: player.CreatedAt,
	}
}

func ToPlayerResponseList(players []models.Player) []dtos.PlayerResponse {
	res := make([]dtos.PlayerResponse, len(players))
	for i, p := range players {
		res[i] = ToPlayerResponse(p)
	}
	return res
}

// Payment Mappers
func ToPaymentModel(req dtos.PaymentRequest) models.Payment {
	return models.Payment{
		TeamID:       req.TeamID,
		TournamentID: req.TournamentID,
		Amount:       req.Amount,
		ExternalID:   req.ExternalID,
		Type:         req.Type,
		MatchEventID: req.MatchEventID,
	}
}

func ToPaymentResponse(payment models.Payment) dtos.PaymentResponse {
	return dtos.PaymentResponse{
		ID:           payment.ID,
		ManagerID:    payment.ManagerID,
		TeamID:       payment.TeamID,
		TournamentID: payment.TournamentID,
		Amount:       payment.Amount,
		ExternalID:   payment.ExternalID,
		Status:       payment.Status,
		Type:         payment.Type,
		MatchEventID: payment.MatchEventID,
		CreatedAt:    payment.CreatedAt,
		Team:         ToSimpleRelation(payment.Team),
		Tournament:   ToSimpleRelation(payment.Tournament),
	}
}

func ToPaymentResponseList(payments []models.Payment) []dtos.PaymentResponse {
	res := make([]dtos.PaymentResponse, len(payments))
	for i, p := range payments {
		res[i] = ToPaymentResponse(p)
	}
	return res
}

func ToMonitoringTeamStatus(team models.Team, tournament models.Tournament, payments []models.Payment) dtos.MonitoringTeamStatus {
	totalExpected := tournament.EnrollmentPrice
	for _, ep := range tournament.ExtraPrices {
		totalExpected += ep.Amount
	}

	totalPaid := 0.0
	paidEnrollment := false
	paidExtraNames := make(map[string]bool)

	for _, p := range payments {
		if p.Status == models.PaymentApproved {
			totalPaid += p.Amount
			if p.Type == models.PaymentTypeEnrollment {
				paidEnrollment = true
			} else {
				// This is a simplification, ideally we'd track which extra price it matches
				// For now let's assume if it matches the amount of any extra price, it's that one.
				// In a real app we'd link payment to TournamentExtraPrice ID.
			}
		}
	}

	missing := []dtos.MissingPayment{}

	// Complex logic for missing: identifying which extra prices are missing
	// Since we don't have ID link, we use Name
	if !paidEnrollment {
		missing = append(missing, dtos.MissingPayment{
			Name:   "Enrollment Fee",
			Amount: tournament.EnrollmentPrice,
			Type:   "enrollment",
		})
	}

	// For extra prices, we'll check approved payments that match the type and amount
	for _, ep := range tournament.ExtraPrices {
		found := false
		for _, p := range payments {
			if p.Type == models.PaymentTypeExtra && p.Status == models.PaymentApproved && p.Amount >= ep.Amount && !paidExtraNames[ep.Name] {
				paidExtraNames[ep.Name] = true
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, dtos.MissingPayment{
				Name:   ep.Name,
				Amount: ep.Amount,
				Type:   "extra",
			})
		}
	}

	percentage := 0.0
	if totalExpected > 0 {
		percentage = (totalPaid / totalExpected) * 100
		if percentage > 100 {
			percentage = 100
		}
	}

	return dtos.MonitoringTeamStatus{
		TeamID:           team.ID,
		TeamName:         team.Name,
		ManagerName:      team.Manager.Name,
		TournamentName:   tournament.Name,
		TotalExpected:    totalExpected,
		TotalPaid:        totalPaid,
		StatusPercentage: percentage,
		MissingPayments:  missing,
		IsFullyPaid:      percentage >= 100,
	}
}

// Match Mappers
func ToMatchModel(req dtos.MatchRequest) models.Match {
	return models.Match{
		TournamentID:       req.TournamentID,
		HomeTeamID:         req.HomeTeamID,
		AwayTeamID:         req.AwayTeamID,
		FieldID:            req.FieldID,
		GroupID:            req.GroupID,
		Stage:              models.MatchStage(req.Stage),
		EstimatedStartTime: req.EstimatedStartTime,
		Status:             models.MatchScheduled,
	}
}

func ToMatchResponse(match models.Match) dtos.MatchResponse {
	homeName := ""
	if match.HomeTeam != nil {
		homeName = match.HomeTeam.Name
	}
	awayName := ""
	if match.AwayTeam != nil {
		awayName = match.AwayTeam.Name
	}
	fieldName := ""
	if match.Field != nil {
		fieldName = match.Field.Name
	}

	return dtos.MatchResponse{
		ID:                 match.ID,
		TournamentID:       match.TournamentID,
		HomeTeamID:         match.HomeTeamID,
		AwayTeamID:         match.AwayTeamID,
		HomeTeamName:       homeName,
		AwayTeamName:       awayName,
		FieldID:            match.FieldID,
		FieldName:          fieldName,
		GroupID:            match.GroupID,
		Stage:              string(match.Stage),
		EstimatedStartTime: match.EstimatedStartTime,
		ActualStartTime:    match.ActualStartTime,
		ExtraMinutes:       match.ExtraMinutes,
		Status:             match.Status,
		HomeScore:          match.HomeScore,
		AwayScore:          match.AwayScore,
		CreatedAt:          match.CreatedAt,
	}
}

func ToMatchResponseList(matches []models.Match) []dtos.MatchResponse {
	res := make([]dtos.MatchResponse, len(matches))
	for i, m := range matches {
		res[i] = ToMatchResponse(m)
	}
	return res
}

func ToMatchEventModel(req dtos.MatchEventRequest) models.MatchEvent {
	return models.MatchEvent{
		TeamID:      req.TeamID,
		PlayerID:    req.PlayerID,
		Type:        req.Type,
		Minute:      req.Minute,
		Description: req.Description,
		FineAmount:  req.FineAmount,
	}
}

func ToMatchEventResponse(event models.MatchEvent) dtos.MatchEventResponse {
	teamName := ""
	if event.TeamID != 0 {
		// This requires preloading
	}
	playerName := ""
	return dtos.MatchEventResponse{
		ID:          event.ID,
		TeamID:      event.TeamID,
		TeamName:    teamName,
		PlayerID:    event.PlayerID,
		PlayerName:  playerName,
		Type:        event.Type,
		Minute:      event.Minute,
		Description: event.Description,
		FineAmount:  event.FineAmount,
	}
}

func ToLineupResponse(lineup models.MatchLineup) dtos.LineupResponse {
	return dtos.LineupResponse{
		PlayerID: lineup.PlayerID,
		TeamID:   lineup.TeamID,
		Position: lineup.Position,
	}
}

func ToSettingModel(req dtos.SettingRequest) models.Setting {
	b, err := json.Marshal(req.Metadata)
	if err != nil {
		return models.Setting{}
	}
	return models.Setting{
		Key:      req.Key,
		Metadata: string(b),
	}
}

func ToSettingResponse(setting models.Setting) dtos.SettingResponse {
	var metadata map[string]interface{}
	json.Unmarshal([]byte(setting.Metadata), &metadata)
	return dtos.SettingResponse{
		ID:       setting.ID,
		Key:      setting.Key,
		Metadata: metadata,
	}
}

func ToSettingAppPublicResponse(setting models.Setting) dtos.SettingAppPublicResponse {
	var metadata map[string]interface{}
	json.Unmarshal([]byte(setting.Metadata), &metadata)
	return dtos.SettingAppPublicResponse{
		Metadata: metadata,
	}
}

func ToSettingResponseList(settings []models.Setting) []dtos.SettingResponse {
	var response []dtos.SettingResponse
	for _, s := range settings {
		response = append(response, ToSettingResponse(s))
	}
	return response
}
