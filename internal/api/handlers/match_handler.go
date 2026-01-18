package handlers

import (
	"net/http"
	"sort"

	"time"

	"fmt"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/baldomerocho/copafutbol/internal/services/notifications"
	"github.com/baldomerocho/copafutbol/internal/utils"
	"github.com/labstack/echo/v4"
)

type MatchHandler struct{}

// Create godoc
// @Summary Schedule a match
// @Description Create a new match record (Admin/Staff only)
// @Tags matches
// @Accept  json
// @Produce  json
// @Param match body dtos.MatchRequest true "Match data"
// @Success 201 {object} dtos.BaseResponse[dtos.MatchResponse]
// @Security Bearer
// @Router /staff/matches [post]
func (h *MatchHandler) Create(c echo.Context) error {
	req := new(dtos.MatchRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	match := mappers.ToMatchModel(*req)

	// Validate Field Overlap
	if match.FieldID != nil {
		var overlap int64
		// Assume match duration is 90 mins
		endTime := match.EstimatedStartTime.Add(90 * time.Minute)
		db.DB.Model(&models.Match{}).
			Where("field_id = ? AND status != ?", match.FieldID, models.MatchFinished).
			Where("estimated_start_time < ? AND datetime(estimated_start_time, '+90 minutes') > ?", endTime, match.EstimatedStartTime).
			Count(&overlap)

		if overlap > 0 {
			return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Field is already occupied at this time", nil))
		}
	}

	if err := db.DB.Create(&match).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not schedule match", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToMatchResponse(match), "Match scheduled successfully", nil))
}

// Update godoc
// @Summary Update match details
// @Description Update score, status, or times (Staff/Admin only)
// @Tags matches
// @Accept  json
// @Produce  json
// @Param id path int true "Match ID"
// @Param match body dtos.MatchUpdateRequest true "Update data"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchResponse]
// @Security Bearer
// @Router /staff/matches/{id} [patch]
func (h *MatchHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var match models.Match
	if err := db.DB.First(&match, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	req := new(dtos.MatchUpdateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if req.ActualStartTime != nil {
		match.ActualStartTime = req.ActualStartTime
	}
	if req.Status != "" {
		match.Status = req.Status
	}
	match.ExtraMinutes = req.ExtraMinutes
	match.HomeScore = req.HomeScore
	match.AwayScore = req.AwayScore

	db.DB.Save(&match)
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponse(match), "Match updated successfully", nil))
}

// GetAll godoc
// @Summary List matches
// @Description Get a list of matches with optional filters
// @Tags matches
// @Produce  json
// @Param tournament_id query int false "Tournament ID"
// @Param team_id query int false "Team ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches [get]
func (h *MatchHandler) GetAll(c echo.Context) error {
	tournamentID := c.QueryParam("tournament_id")
	if tournamentID == "" {
		tournamentID = c.Param("id")
	}
	teamID := c.QueryParam("team_id")

	var matches []models.Match
	query := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field")

	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if teamID != "" {
		query = query.Where("home_team_id = ? OR away_team_id = ?", teamID, teamID)
	}

	if err := query.Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch matches", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches), "Matches fetched successfully", nil))
}

// GetLive godoc
// @Summary List live matches
// @Description Get all matches currently in progress
// @Tags matches
// @Produce  json
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches/live [get]
func (h *MatchHandler) GetLive(c echo.Context) error {
	var matches []models.Match
	if err := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").
		Where("status = ?", models.MatchLive).Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch live matches", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches), "Live matches fetched successfully", nil))
}

// GetFinished godoc
// @Summary List finished matches
// @Description Get all matches that have concluded
// @Tags matches
// @Produce  json
// @Param tournament_id query int false "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches/finished [get]
func (h *MatchHandler) GetFinished(c echo.Context) error {
	tournamentID := c.QueryParam("tournament_id")
	var matches []models.Match
	query := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Where("status = ?", models.MatchFinished)
	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if err := query.Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch finished matches", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches), "Finished matches fetched successfully", nil))
}

// GetUpcoming godoc
// @Summary List upcoming matches
// @Description Get all scheduled matches
// @Tags matches
// @Produce  json
// @Param tournament_id query int false "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches/upcoming [get]
func (h *MatchHandler) GetUpcoming(c echo.Context) error {
	tournamentID := c.QueryParam("tournament_id")
	var matches []models.Match
	query := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Where("status IN (?, ?)", models.MatchScheduled, models.MatchRescheduled)
	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if err := query.Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch upcoming matches", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches), "Upcoming matches fetched successfully", nil))
}

// GetCanceled godoc
// @Summary List canceled matches
// @Description Get all matches that were canceled
// @Tags matches
// @Produce  json
// @Param tournament_id query int false "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.MatchResponse]
// @Router /public/matches/canceled [get]
func (h *MatchHandler) GetCanceled(c echo.Context) error {
	tournamentID := c.QueryParam("tournament_id")
	var matches []models.Match
	query := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Field").Where("status = ?", models.MatchCanceled)
	if tournamentID != "" {
		query = query.Where("tournament_id = ?", tournamentID)
	}
	if err := query.Find(&matches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch canceled matches", nil))
	}
	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToMatchResponseList(matches), "Canceled matches fetched successfully", nil))
}

// GetByID godoc
// @Summary Get match details
// @Description Get full details of a match including events and lineups
// @Tags matches
// @Produce  json
// @Param id path int true "Match ID"
// @Success 200 {object} dtos.BaseResponse[dtos.MatchDetailsResponse]
// @Router /public/matches/{id} [get]
func (h *MatchHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	var match models.Match
	if err := db.DB.Preload("HomeTeam").Preload("AwayTeam").Preload("Events").Preload("Lineups").First(&match, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Match not found", nil))
	}

	details := dtos.MatchDetailsResponse{
		Match: mappers.ToMatchResponse(match),
	}

	for _, e := range match.Events {
		details.Events = append(details.Events, mappers.ToMatchEventResponse(e))
	}
	for _, l := range match.Lineups {
		details.Lineups = append(details.Lineups, mappers.ToLineupResponse(l))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(details, "Match details fetched successfully", nil))
}

// GetStandings godoc
// @Summary Get tournament standings
// @Description Calculate and return the standings table for a tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[dtos.StandingsResponse]
// @Router /public/tournaments/{id}/standings [get]
func (h *MatchHandler) GetStandings(c echo.Context) error {
	tournamentID := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("Teams").Preload("Groups.Teams").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	response := dtos.StandingsResponse{
		TournamentID:   tournament.ID,
		TournamentName: tournament.Name,
	}

	if len(tournament.Groups) > 0 {
		for _, g := range tournament.Groups {
			entries := h.CalculateGroupStandingsFiltered(tournament, &g.ID, g.Teams)
			response.Groups = append(response.Groups, dtos.GroupStandings{
				GroupName: g.Name,
				Entries:   entries,
			})
		}
	} else {
		entries := h.CalculateGroupStandingsFiltered(tournament, nil, tournament.Teams)
		response.Groups = append(response.Groups, dtos.GroupStandings{
			GroupName: "General",
			Entries:   entries,
		})
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(response, "Standings calculated successfully", nil))
}

func (h *MatchHandler) CalculateGroupStandingsFiltered(tournament models.Tournament, groupID *uint, teams []models.Team) []dtos.StandingsEntry {
	var matches []models.Match
	query := db.DB.Preload("Events").Where("tournament_id = ? AND status = ?", tournament.ID, models.MatchFinished)
	if groupID != nil {
		query = query.Where("group_id = ?", *groupID)
	}
	query.Find(&matches)

	stats := make(map[uint]*dtos.StandingsEntry)
	for _, team := range teams {
		stats[team.ID] = &dtos.StandingsEntry{
			TeamID:   team.ID,
			TeamName: team.Name,
		}
	}

	for _, m := range matches {
		home := stats[m.HomeTeamID]
		away := stats[m.AwayTeamID]

		if home == nil || away == nil {
			continue
		}

		home.MatchesPlayed++
		away.MatchesPlayed++
		home.GoalsFor += m.HomeScore
		home.GoalsAgainst += m.AwayScore
		away.GoalsFor += m.AwayScore
		away.GoalsAgainst += m.HomeScore

		if m.HomeScore > m.AwayScore {
			home.Wins++
			home.Points += 3
			away.Losses++
		} else if m.AwayScore > m.HomeScore {
			away.Wins++
			away.Points += 3
			home.Losses++
		} else {
			home.Draws++
			home.Points += 1
			away.Draws++
			away.Points += 1
		}

		if tournament.FairPlayEnabled {
			for _, e := range m.Events {
				switch e.Type {
				case models.EventYellowCard:
					if e.TeamID == m.HomeTeamID {
						home.YellowCards++
						home.FairPlayScore -= 1
					} else {
						away.YellowCards++
						away.FairPlayScore -= 1
					}
				case models.EventRedCard:
					if e.TeamID == m.HomeTeamID {
						home.RedCards++
						home.FairPlayScore -= 3
					} else {
						away.RedCards++
						away.FairPlayScore -= 3
					}
				}
			}
		}
	}

	var entries []dtos.StandingsEntry
	for _, entry := range stats {
		entry.GoalDifference = entry.GoalsFor - entry.GoalsAgainst
		entries = append(entries, *entry)
	}

	// Sort logic
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Points != entries[j].Points {
			return entries[i].Points > entries[j].Points
		}
		if entries[i].GoalDifference != entries[j].GoalDifference {
			return entries[i].GoalDifference > entries[j].GoalDifference
		}
		if entries[i].GoalsFor != entries[j].GoalsFor {
			return entries[i].GoalsFor > entries[j].GoalsFor
		}
		return entries[i].FairPlayScore > entries[j].FairPlayScore
	})

	// Mark advancing zone
	for i := 0; i < len(entries) && i < tournament.AdvancingCount; i++ {
		entries[i].IsAdvancing = true
	}

	return entries
}

// GenerateFixtures godoc
// @Summary Generate tournament fixtures
// @Description Automatically generate match schedule (Admin/Staff only)
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /admin/tournaments/{id}/generate-fixtures [post]
func (h *MatchHandler) GenerateFixtures(c echo.Context) error {
	tournamentID := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("Teams").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	teams := tournament.Teams
	if len(teams) < 2 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "At least 2 teams are required to generate fixtures", nil))
	}

	var fields []models.Field
	db.DB.Find(&fields)
	if len(fields) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "No fields available to assign", nil))
	}

	currentDate := tournament.StartDate
	// Adjust to the next SchedulingDay
	for int(currentDate.Weekday()) != tournament.SchedulingDay {
		currentDate = currentDate.AddDate(0, 0, 1)
	}

	var generatedMatches []models.Match

	if len(tournament.Groups) > 0 {
		// Group Stage Generation
		for _, group := range tournament.Groups {
			// Preload teams for current group
			var groupTeams []models.Team
			db.DB.Model(&group).Association("Teams").Find(&groupTeams)

			if len(groupTeams) < 2 {
				continue
			}

			n := len(groupTeams)
			teamIDs := make([]uint, n)
			for i, t := range groupTeams {
				teamIDs[i] = t.ID
			}

			if n%2 != 0 {
				teamIDs = append(teamIDs, 0)
				n++
			}

			rounds := n - 1
			matchesPerRound := n / 2

			for r := 0; r < rounds; r++ {
				roundTime := currentDate.AddDate(0, 0, r*7)
				roundTime = time.Date(roundTime.Year(), roundTime.Month(), roundTime.Day(), tournament.SchedulingStartHour, 0, 0, 0, roundTime.Location())

				for i := 0; i < matchesPerRound; i++ {
					homeIdx := (r + i) % (n - 1)
					awayIdx := (n - 1 - i + r) % (n - 1)
					if i == 0 {
						homeIdx = n - 1
					}

					homeID := teamIDs[homeIdx]
					awayID := teamIDs[awayIdx]

					if homeID != 0 && awayID != 0 {
						fieldID := fields[i%len(fields)].ID
						groupID := group.ID
						match := models.Match{
							TournamentID:       tournament.ID,
							GroupID:            &groupID,
							Stage:              models.StageGroup,
							HomeTeamID:         homeID,
							AwayTeamID:         awayID,
							FieldID:            &fieldID,
							EstimatedStartTime: roundTime.Add(time.Duration(i/len(fields)) * 2 * time.Hour),
							Status:             models.MatchScheduled,
						}
						generatedMatches = append(generatedMatches, match)
					}
				}
			}
		}
	} else {
		// Traditional League Generation
		n := len(teams)
		teamIDs := make([]uint, n)
		for i, t := range teams {
			teamIDs[i] = t.ID
		}

		if n%2 != 0 {
			teamIDs = append(teamIDs, 0)
			n++
		}

		rounds := n - 1
		matchesPerRound := n / 2

		for r := 0; r < rounds; r++ {
			roundTime := currentDate.AddDate(0, 0, r*7)
			roundTime = time.Date(roundTime.Year(), roundTime.Month(), roundTime.Day(), tournament.SchedulingStartHour, 0, 0, 0, roundTime.Location())

			for i := 0; i < matchesPerRound; i++ {
				homeIdx := (r + i) % (n - 1)
				awayIdx := (n - 1 - i + r) % (n - 1)
				if i == 0 {
					homeIdx = n - 1
				}

				homeID := teamIDs[homeIdx]
				awayID := teamIDs[awayIdx]

				if homeID != 0 && awayID != 0 {
					fieldID := fields[i%len(fields)].ID
					match := models.Match{
						TournamentID:       tournament.ID,
						Stage:              models.StageGroup,
						HomeTeamID:         homeID,
						AwayTeamID:         awayID,
						FieldID:            &fieldID,
						EstimatedStartTime: roundTime.Add(time.Duration(i/len(fields)) * 2 * time.Hour),
						Status:             models.MatchScheduled,
					}
					generatedMatches = append(generatedMatches, match)
				}
			}
		}
	}

	if err := db.DB.Create(&generatedMatches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save fixtures", nil))
	}

	utils.LogAction(0, "GENERATE_FIXTURES", "Tournament", tournament.ID, nil, "Fixtures generated")

	// Notify Managers
	notificationMsg := fmt.Sprintf("Calendario generado para el torneo %s. ¡Revisa tus fechas!", tournament.Name)
	for _, team := range tournament.Teams {
		notifications.GlobalService.Notify(team.ManagerID, notificationMsg)
	}

	return c.JSON(http.StatusOK, dtos.NewResponse("OK", "Fixtures generated successfully", nil))
}

// GenerateKnockout godoc
// @Summary Generate knockout brackets
// @Description Create brackets based on group stage results (Admin/Staff only)
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[string]
// @Security Bearer
// @Router /admin/tournaments/{id}/generate-knockout [post]
func (h *MatchHandler) GenerateKnockout(c echo.Context) error {
	tournamentID := c.Param("id")
	var tournament models.Tournament
	if err := db.DB.Preload("Groups").First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	if len(tournament.Groups) == 0 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Tournament has no groups", nil))
	}

	var advancingTeams []uint
	for _, group := range tournament.Groups {
		// Calculate standings for this group
		entries := h.calculateGroupStandings(tournament.ID, group.ID)

		// Take top N teams
		count := tournament.AdvancingCount
		if count > len(entries) {
			count = len(entries)
		}
		for i := 0; i < count; i++ {
			advancingTeams = append(advancingTeams, entries[i].TeamID)
		}
	}

	if len(advancingTeams) < 2 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Not enough advancing teams to generate brackets", nil))
	}

	// Simple Bracket logic (pairing 1st vs X, etc. - simplified pairing)
	// For MVP: Pair sequential advancing teams as matches
	var generatedMatches []models.Match
	nextMatchTime := time.Now().AddDate(0, 0, 7) // Schedule in a week

	for i := 0; i < len(advancingTeams); i += 2 {
		if i+1 < len(advancingTeams) {
			match := models.Match{
				TournamentID:       tournament.ID,
				Stage:              models.StageQuarter, // Defaulting to Quarter, logic could be smarter
				HomeTeamID:         advancingTeams[i],
				AwayTeamID:         advancingTeams[i+1],
				EstimatedStartTime: nextMatchTime,
				Status:             models.MatchScheduled,
			}
			generatedMatches = append(generatedMatches, match)
		}
	}

	if err := db.DB.Create(&generatedMatches).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not save brackets", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse("OK", "Brackets generated successfully", nil))
}

func (h *MatchHandler) calculateGroupStandings(tournamentID uint, groupID uint) []dtos.StandingsEntry {
	var group models.TournamentGroup
	db.DB.Preload("Teams").First(&group, groupID)

	var matches []models.Match
	db.DB.Preload("Events").Where("tournament_id = ? AND group_id = ? AND status = ?", tournamentID, groupID, models.MatchFinished).Find(&matches)

	stats := make(map[uint]*dtos.StandingsEntry)
	for _, team := range group.Teams {
		stats[team.ID] = &dtos.StandingsEntry{TeamID: team.ID, TeamName: team.Name}
	}

	for _, m := range matches {
		home := stats[m.HomeTeamID]
		away := stats[m.AwayTeamID]
		if home == nil || away == nil {
			continue
		}

		home.MatchesPlayed++
		away.MatchesPlayed++
		home.GoalsFor += m.HomeScore
		home.GoalsAgainst += m.AwayScore
		away.GoalsFor += m.AwayScore
		away.GoalsAgainst += m.HomeScore

		if m.HomeScore > m.AwayScore {
			home.Wins++
			home.Points += 3
			away.Losses++
		} else if m.AwayScore > m.HomeScore {
			away.Wins++
			away.Points += 3
			home.Losses++
		} else {
			home.Draws++
			home.Points += 1
			away.Draws++
			away.Points += 1
		}
	}

	var entries []dtos.StandingsEntry
	for _, entry := range stats {
		entry.GoalDifference = entry.GoalsFor - entry.GoalsAgainst
		entries = append(entries, *entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Points != entries[j].Points {
			return entries[i].Points > entries[j].Points
		}
		return entries[i].GoalDifference > entries[j].GoalDifference
	})

	return entries
}

// GetPlayerStats godoc
// @Summary Get player statistics
// @Description Get top scorers and card leaders for a tournament
// @Tags tournaments
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.PlayerStatsResponse]
// @Router /public/tournaments/{id}/player-stats [get]
func (h *MatchHandler) GetPlayerStats(c echo.Context) error {
	tournamentID := c.Param("id")

	var stats []dtos.PlayerStatsResponse
	db.DB.Table("match_events").
		Select("players.id as player_id, players.name as player_name, teams.name as team_name, "+
			"COUNT(CASE WHEN match_events.type = 'goal' THEN 1 END) as goals, "+
			"COUNT(CASE WHEN match_events.type = 'yellow_card' THEN 1 END) as yellows, "+
			"COUNT(CASE WHEN match_events.type = 'red_card' THEN 1 END) as reds").
		Joins("join matches on matches.id = match_events.match_id").
		Joins("join players on players.id = match_events.player_id").
		Joins("join teams on teams.id = match_events.team_id").
		Where("matches.tournament_id = ?", tournamentID).
		Group("players.id, players.name, teams.name").
		Order("goals DESC, yellows ASC").
		Scan(&stats)

	return c.JSON(http.StatusOK, dtos.NewResponse(stats, "Player stats fetched successfully", nil))
}
