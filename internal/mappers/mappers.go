package mappers

import (
	"encoding/json"
	"strings"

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

// ApplyTournamentRequest copies every editable field from the request onto the
// model, filling in sane defaults for the numeric knobs a client may leave at
// zero. Create and Update share it so both paths accept the same payload.
func ApplyTournamentRequest(t *models.Tournament, req dtos.TournamentRequest) {
	t.Name = req.Name
	t.Season = req.Season
	t.Description = req.Description
	t.Location = req.Location
	t.LogoURL = req.LogoURL

	t.StartDate = req.StartDate
	t.EndDate = req.EndDate
	t.Type = defaultString(req.Type, models.TypeLeague)
	t.Status = defaultString(req.Status, models.TournamentDraft)

	t.DoubleRound = req.DoubleRound
	t.AdvancingCount = defaultInt(req.AdvancingCount, 2)
	t.KnockoutLegs = defaultInt(req.KnockoutLegs, 1)
	t.ThirdPlaceMatch = req.ThirdPlaceMatch

	t.PointsWin = defaultInt(req.PointsWin, 3)
	t.PointsDraw = defaultInt(req.PointsDraw, 1)
	t.PointsLoss = req.PointsLoss
	t.Tiebreakers = req.Tiebreakers

	t.FairPlayEnabled = req.FairPlayEnabled
	t.FairPlayYellowPenalty = defaultInt(req.FairPlayYellowPenalty, 1)
	t.FairPlayRedPenalty = defaultInt(req.FairPlayRedPenalty, 3)
	t.YellowCardThreshold = defaultInt(req.YellowCardThreshold, 3)
	t.YellowSuspensionGames = defaultInt(req.YellowSuspensionGames, 1)
	t.RedSuspensionGames = defaultInt(req.RedSuspensionGames, 1)

	t.KnockoutTiebreaks = req.KnockoutTiebreaks

	t.MinPlayersPerTeam = defaultInt(req.MinPlayersPerTeam, 7)
	t.MaxPlayersPerTeam = defaultInt(req.MaxPlayersPerTeam, 25)
	t.MinPlayerAge = req.MinPlayerAge
	t.MaxPlayerAge = req.MaxPlayerAge
	// An omitted policy must not read as a prohibition, so each one falls back to
	// the rule's own default rather than the zero value.
	t.PolicyOtherTeamSameTournament = defaultPolicy(req.PolicyOtherTeamSameTournament, models.PolicyBlocked)
	t.PolicyOtherActiveTournament = defaultPolicy(req.PolicyOtherActiveTournament, models.PolicyAllowed)
	t.PolicyMissingDocument = defaultPolicy(req.PolicyMissingDocument, models.PolicyAllowed)
	t.PolicyOutsideAgeRange = defaultPolicy(req.PolicyOutsideAgeRange, models.PolicyBlocked)
	t.Currency = defaultString(req.Currency, "GTQ")

	t.SchedulingDay = req.SchedulingDay
	t.SchedulingStartHour = defaultInt(req.SchedulingStartHour, 9)
	t.MatchDurationMinutes = defaultInt(req.MatchDurationMinutes, 90)
	t.SlotIntervalMinutes = defaultInt(req.SlotIntervalMinutes, 120)
	t.DaysBetweenRounds = defaultInt(req.DaysBetweenRounds, 7)

	t.RegistrationOpen = req.RegistrationOpen
	t.EnrollmentPrice = req.EnrollmentPrice
	t.MaxTeams = req.MaxTeams
	t.AllowLatePayment = req.AllowLatePayment
	t.PaymentDeadline = req.PaymentDeadline
}

func defaultInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func defaultString[T ~string](value, fallback T) T {
	if value == "" {
		return fallback
	}
	return value
}

func ToTournamentModel(req dtos.TournamentRequest) models.Tournament {
	var tournament models.Tournament
	ApplyTournamentRequest(&tournament, req)

	tournament.Fees = ToTournamentFeeModels(req.Fees)
	return tournament
}

// ToTournamentFeeModels turns rate card lines into rows, skipping the ones with
// no code — the code is what a waiver looks itself up by, so a nameless line
// could never be charged.
func ToTournamentFeeModels(fees []dtos.TournamentFeeRequest) []models.TournamentFee {
	rows := make([]models.TournamentFee, 0, len(fees))
	for _, fee := range fees {
		if strings.TrimSpace(fee.Code) == "" {
			continue
		}
		rows = append(rows, models.TournamentFee{
			Code:      strings.TrimSpace(fee.Code),
			Name:      fee.Name,
			Amount:    fee.Amount,
			Mandatory: fee.Mandatory,
		})
	}
	return rows
}

func defaultPolicy(value, fallback models.EligibilityPolicy) models.EligibilityPolicy {
	if value == "" {
		return fallback
	}
	return value
}

func ToTournamentResponse(tournament models.Tournament) dtos.TournamentResponse {
	fees := make([]dtos.TournamentFeeResponse, len(tournament.Fees))
	for i, fee := range tournament.Fees {
		fees[i] = dtos.TournamentFeeResponse{
			ID:        fee.ID,
			Code:      fee.Code,
			Name:      fee.Name,
			Amount:    fee.Amount,
			Mandatory: fee.Mandatory,
		}
	}
	return dtos.TournamentResponse{
		ID:          tournament.ID,
		Name:        tournament.Name,
		Season:      tournament.Season,
		Description: tournament.Description,
		Location:    tournament.Location,
		LogoURL:     tournament.LogoURL,

		StartDate: tournament.StartDate,
		EndDate:   tournament.EndDate,
		Status:    tournament.Status,
		Type:      tournament.Type,

		DoubleRound:     tournament.DoubleRound,
		AdvancingCount:  tournament.AdvancingCount,
		KnockoutLegs:    tournament.KnockoutLegs,
		ThirdPlaceMatch: tournament.ThirdPlaceMatch,

		PointsWin:   tournament.PointsWin,
		PointsDraw:  tournament.PointsDraw,
		PointsLoss:  tournament.PointsLoss,
		Tiebreakers: tournament.Tiebreakers,

		FairPlayEnabled:       tournament.FairPlayEnabled,
		FairPlayYellowPenalty: tournament.FairPlayYellowPenalty,
		FairPlayRedPenalty:    tournament.FairPlayRedPenalty,
		YellowCardThreshold:   tournament.YellowCardThreshold,
		YellowSuspensionGames: tournament.YellowSuspensionGames,
		RedSuspensionGames:    tournament.RedSuspensionGames,

		KnockoutTiebreaks: tournament.KnockoutTiebreaks,

		MinPlayersPerTeam: tournament.MinPlayersPerTeam,
		MaxPlayersPerTeam: tournament.MaxPlayersPerTeam,
		MinPlayerAge:      tournament.MinPlayerAge,
		MaxPlayerAge:      tournament.MaxPlayerAge,

		PolicyOtherTeamSameTournament: tournament.PolicyFor(models.RuleOtherTeamSameTournament),
		PolicyOtherActiveTournament:   tournament.PolicyFor(models.RuleOtherActiveTournament),
		PolicyMissingDocument:         tournament.PolicyFor(models.RuleMissingDocument),
		PolicyOutsideAgeRange:         tournament.PolicyFor(models.RuleOutsideAgeRange),

		SchedulingDay:        tournament.SchedulingDay,
		SchedulingStartHour:  tournament.SchedulingStartHour,
		MatchDurationMinutes: tournament.MatchDurationMinutes,
		SlotIntervalMinutes:  tournament.SlotIntervalMinutes,
		DaysBetweenRounds:    tournament.DaysBetweenRounds,

		RegistrationOpen: tournament.RegistrationOpen,
		EnrollmentPrice:  tournament.EnrollmentPrice,
		MaxTeams:         tournament.MaxTeams,
		AllowLatePayment: tournament.AllowLatePayment,
		PaymentDeadline:  tournament.PaymentDeadline,
		Currency:         tournament.Currency,
		Fees:             fees,

		TeamCount: len(tournament.Teams),
		CreatedAt: tournament.CreatedAt,
	}
}

func ToTournamentResponseList(tournaments []models.Tournament) []dtos.TournamentResponse {
	res := make([]dtos.TournamentResponse, len(tournaments))
	for i, t := range tournaments {
		res[i] = ToTournamentResponse(t)
	}
	return res
}

// Club Mappers
func ToClubModel(req dtos.ClubRequest) models.Club {
	return models.Club{
		Name:      req.Name,
		ShortName: req.ShortName,
		LogoURL:   req.LogoURL,
		Location:  req.Location,
		FoundedIn: req.FoundedIn,
		ManagerID: req.ManagerID,
	}
}

func ToClubResponse(club models.Club) dtos.ClubResponse {
	var manager *dtos.UserResponse
	if club.Manager.ID != 0 {
		m := ToUserResponse(club.Manager)
		manager = &m
	}

	return dtos.ClubResponse{
		ID:        club.ID,
		Name:      club.Name,
		ShortName: club.ShortName,
		LogoURL:   club.LogoURL,
		Location:  club.Location,
		FoundedIn: club.FoundedIn,
		ManagerID: club.ManagerID,
		Manager:   manager,
		Teams:     ToTeamResponseList(club.Teams),
		TeamCount: len(club.Teams),
		CreatedAt: club.CreatedAt,
	}
}

func ToClubResponseList(clubs []models.Club) []dtos.ClubResponse {
	res := make([]dtos.ClubResponse, len(clubs))
	for i, c := range clubs {
		res[i] = ToClubResponse(c)
	}
	return res
}

// Team Mappers
func ToTeamModel(req dtos.TeamRequest) models.Team {
	return models.Team{
		Name:         req.Name,
		Division:     req.Division,
		ClubID:       req.ClubID,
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

	var club *dtos.SimpleRelation
	if team.Club != nil && team.Club.ID != 0 {
		club = &dtos.SimpleRelation{ID: team.Club.ID, Name: team.Club.Name}
	}

	return dtos.TeamResponse{
		ID:           team.ID,
		Name:         team.Name,
		Division:     team.Division,
		ClubID:       team.ClubID,
		Club:         club,
		ManagerID:    team.ManagerID,
		TournamentID: team.TournamentID,
		Manager:      manager,
		Tournament:   ToSimpleRelation(team.Tournament),
		Roster:       ToRosterResponseList(team.Roster),
		PlayerCount:  len(team.Roster),
		CreatedAt:    team.CreatedAt,
		UpdatedAt:    team.UpdatedAt,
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
	player := models.Player{
		Name:      req.Name,
		BirthDate: req.BirthDate,
		Position:  req.Position,
		PhotoURL:  req.PhotoURL,
		Phone:     req.Phone,
	}
	// An empty document must stay NULL: Postgres allows many NULLs in a unique
	// index but only one empty string, so storing "" would collide.
	if doc := strings.TrimSpace(req.Document); doc != "" {
		player.Document = &doc
	}
	return player
}

func ToPlayerResponse(player models.Player) dtos.PlayerResponse {
	document := ""
	if player.Document != nil {
		document = *player.Document
	}

	return dtos.PlayerResponse{
		ID:        player.ID,
		Name:      player.Name,
		Document:  document,
		BirthDate: player.BirthDate,
		Age:       player.Age(),
		Position:  player.Position,
		PhotoURL:  player.PhotoURL,
		Phone:     player.Phone,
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

// Roster Mappers
func ToRosterResponse(entry models.TeamPlayer) dtos.RosterEntryResponse {
	// Callers that already know the squad skip the preload; the name stays empty
	// there because it would only repeat what the caller asked for.
	var teamName, division string
	if entry.Team != nil {
		teamName = entry.Team.Name
		division = entry.Team.Division
	}

	return dtos.RosterEntryResponse{
		ID:        entry.ID,
		TeamID:    entry.TeamID,
		TeamName:  teamName,
		Division:  division,
		PlayerID:  entry.PlayerID,
		Player:    ToPlayerResponse(entry.Player),
		Number:    entry.Number,
		Position:  entry.Position,
		IsCaptain: entry.IsCaptain,
		Active:    entry.Active,
		Eligible:  entry.Eligible,
	}
}

func ToRosterResponseList(entries []models.TeamPlayer) []dtos.RosterEntryResponse {
	res := make([]dtos.RosterEntryResponse, len(entries))
	for i, e := range entries {
		res[i] = ToRosterResponse(e)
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

// ToMonitoringTeamStatus works out what a team still owes. Every charge is a rate
// card line with a code, and every payment records the code it settles, so this
// matches them by name rather than guessing from the amount.
func ToMonitoringTeamStatus(team models.Team, tournament models.Tournament, payments []models.Payment) dtos.MonitoringTeamStatus {
	owed := []dtos.MissingPayment{{
		Name:   "Inscripción",
		Amount: tournament.EnrollmentPrice,
		Type:   string(models.PaymentTypeEnrollment),
	}}
	for _, fee := range tournament.MandatoryFees() {
		owed = append(owed, dtos.MissingPayment{
			Name:   fee.Name,
			Amount: fee.Amount,
			Type:   fee.Code,
		})
	}

	totalExpected := 0.0
	for _, charge := range owed {
		totalExpected += charge.Amount
	}

	totalPaid := 0.0
	settled := make(map[string]bool, len(owed))
	for _, p := range payments {
		if p.Status != models.PaymentApproved {
			continue
		}
		totalPaid += p.Amount
		switch {
		case p.Type == models.PaymentTypeEnrollment:
			settled[string(models.PaymentTypeEnrollment)] = true
		case p.FeeCode != "":
			settled[p.FeeCode] = true
		}
	}

	missing := make([]dtos.MissingPayment, 0, len(owed))
	for _, charge := range owed {
		if !settled[charge.Type] {
			missing = append(missing, charge)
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
	groupName := ""
	if match.Group != nil {
		groupName = match.Group.Name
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
		GroupName:          groupName,
		Stage:              string(match.Stage),
		Round:              match.Round,
		WentToExtraTime:    match.WentToExtraTime,
		WentToPenalties:    match.WentToPenalties,
		HomePenalties:      match.HomePenalties,
		AwayPenalties:      match.AwayPenalties,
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

// ToMatchEventResponse maps the row itself. TeamName and PlayerName are filled in
// by the handler, which batches the lookups instead of querying per event.
func ToMatchEventResponse(event models.MatchEvent) dtos.MatchEventResponse {
	return dtos.MatchEventResponse{
		ID:          event.ID,
		MatchID:     event.MatchID,
		TeamID:      event.TeamID,
		PlayerID:    event.PlayerID,
		Type:        event.Type,
		Minute:      event.Minute,
		Description: event.Description,
		FineAmount:  event.FineAmount,
		IsPaid:      event.IsPaid,
		CreatedAt:   event.CreatedAt,
	}
}

// Suspension Mappers
func ToSuspensionResponse(s models.Suspension) dtos.SuspensionResponse {
	return dtos.SuspensionResponse{
		ID:            s.ID,
		PlayerID:      s.PlayerID,
		PlayerName:    s.Player.Name,
		TournamentID:  s.TournamentID,
		MatchEventID:  s.MatchEventID,
		Reason:        s.Reason,
		MatchesCount:  s.MatchesCount,
		MatchesServed: s.MatchesServed,
		IsActive:      s.IsActive,
		EndDate:       s.EndDate,
		CreatedAt:     s.CreatedAt,
	}
}

// Group Mappers
func ToGroupResponse(group models.TournamentGroup) dtos.TournamentGroupResponse {
	return dtos.TournamentGroupResponse{
		ID:           group.ID,
		TournamentID: group.TournamentID,
		Name:         group.Name,
		Teams:        ToTeamResponseList(group.Teams),
		TeamCount:    len(group.Teams),
	}
}

func ToGroupResponseList(groups []models.TournamentGroup) []dtos.TournamentGroupResponse {
	res := make([]dtos.TournamentGroupResponse, len(groups))
	for i, g := range groups {
		res[i] = ToGroupResponse(g)
	}
	return res
}

// Field Mappers
func ToFieldModel(req dtos.FieldRequest) models.Field {
	return models.Field{
		Name:     req.Name,
		Location: req.Location,
		Capacity: req.Capacity,
	}
}

func ToFieldResponse(field models.Field) dtos.FieldResponse {
	return dtos.FieldResponse{
		ID:        field.ID,
		Name:      field.Name,
		Location:  field.Location,
		Capacity:  field.Capacity,
		CreatedAt: field.CreatedAt,
	}
}

func ToFieldResponseList(fields []models.Field) []dtos.FieldResponse {
	res := make([]dtos.FieldResponse, len(fields))
	for i, f := range fields {
		res[i] = ToFieldResponse(f)
	}
	return res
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
