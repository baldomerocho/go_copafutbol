package handlers

import (
	"net/http"
	"strconv"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type GroupHandler struct{}

// loadGroup fetches a group and verifies it belongs to the tournament in the path,
// so a group id from another tournament cannot be edited through this route.
func loadGroup(tournamentID, groupID string) (models.TournamentGroup, error) {
	var group models.TournamentGroup
	err := db.DB.Preload("Teams").
		Where("id = ? AND tournament_id = ?", groupID, tournamentID).
		First(&group).Error
	return group, err
}

// assignTeams replaces a group's membership. Teams must be enrolled in the same
// tournament, and a team may only belong to one group at a time.
func assignTeams(tx *gorm.DB, group *models.TournamentGroup, teamIDs []uint) error {
	if err := tx.Exec("DELETE FROM tournament_group_teams WHERE tournament_group_id = ?", group.ID).Error; err != nil {
		return err
	}
	if len(teamIDs) == 0 {
		group.Teams = nil
		return nil
	}

	var teams []models.Team
	if err := tx.Where("id IN ? AND tournament_id = ?", teamIDs, group.TournamentID).Find(&teams).Error; err != nil {
		return err
	}

	// Drop each team from any other group of this tournament before adding it here.
	ids := make([]uint, len(teams))
	for i, t := range teams {
		ids[i] = t.ID
	}
	if len(ids) > 0 {
		err := tx.Exec(`DELETE FROM tournament_group_teams
			WHERE team_id IN ?
			  AND tournament_group_id IN (SELECT id FROM tournament_groups WHERE tournament_id = ?)`,
			ids, group.TournamentID).Error
		if err != nil {
			return err
		}
	}

	if err := tx.Model(group).Association("Teams").Replace(teams); err != nil {
		return err
	}
	group.Teams = teams
	return nil
}

// List godoc
// @Summary List tournament groups
// @Description Get all groups of a tournament with their teams
// @Tags groups
// @Produce  json
// @Param id path int true "Tournament ID"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TournamentGroupResponse]
// @Router /public/tournaments/{id}/groups [get]
func (h *GroupHandler) List(c echo.Context) error {
	var groups []models.TournamentGroup
	if err := db.DB.Preload("Teams").
		Where("tournament_id = ?", c.Param("id")).
		Order("name asc").Find(&groups).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch groups", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToGroupResponseList(groups), "Groups fetched successfully", nil))
}

// Create godoc
// @Summary Create a tournament group
// @Description Create a group and optionally assign its teams (Admin/Staff only)
// @Tags groups
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param group body dtos.TournamentGroupRequest true "Group data"
// @Success 201 {object} dtos.BaseResponse[dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/groups [post]
func (h *GroupHandler) Create(c echo.Context) error {
	tournamentID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid tournament id", nil))
	}

	req := new(dtos.TournamentGroupRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Group name is required", nil))
	}

	var tournament models.Tournament
	if err := db.DB.First(&tournament, tournamentID).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Tournament not found", nil))
	}

	group := models.TournamentGroup{
		TournamentID: uint(tournamentID),
		Name:         req.Name,
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&group).Error; err != nil {
			return err
		}
		return assignTeams(tx, &group, req.TeamIDs)
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not create group", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToGroupResponse(group), "Group created successfully", nil))
}

// Update godoc
// @Summary Rename a tournament group
// @Description Update a group's name and optionally its teams (Admin/Staff only)
// @Tags groups
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param group_id path int true "Group ID"
// @Param group body dtos.TournamentGroupRequest true "Group data"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/groups/{group_id} [put]
func (h *GroupHandler) Update(c echo.Context) error {
	group, err := loadGroup(c.Param("id"), c.Param("group_id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Group not found", nil))
	}

	req := new(dtos.TournamentGroupRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if req.Name != "" {
			group.Name = req.Name
			if err := tx.Model(&group).Update("name", req.Name).Error; err != nil {
				return err
			}
		}
		if req.TeamIDs != nil {
			return assignTeams(tx, &group, req.TeamIDs)
		}
		return nil
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update group", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToGroupResponse(group), "Group updated successfully", nil))
}

// SetTeams godoc
// @Summary Replace the teams of a group
// @Description Set the full membership of a group in one call (Admin/Staff only)
// @Tags groups
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param group_id path int true "Group ID"
// @Param teams body dtos.GroupTeamsRequest true "Team IDs"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/groups/{group_id}/teams [put]
func (h *GroupHandler) SetTeams(c echo.Context) error {
	group, err := loadGroup(c.Param("id"), c.Param("group_id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Group not found", nil))
	}

	req := new(dtos.GroupTeamsRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		return assignTeams(tx, &group, req.TeamIDs)
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not assign teams", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToGroupResponse(group), "Teams assigned successfully", nil))
}

// AutoAssign godoc
// @Summary Distribute enrolled teams into groups
// @Description Create N groups and spread every enrolled team across them, snake-style (Admin/Staff only)
// @Tags groups
// @Accept  json
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param config body dtos.AutoAssignGroupsRequest true "Group count"
// @Success 200 {object} dtos.BaseResponse[[]dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/groups/auto [post]
func (h *GroupHandler) AutoAssign(c echo.Context) error {
	tournamentID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid tournament id", nil))
	}

	req := new(dtos.AutoAssignGroupsRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}
	if req.GroupCount < 1 {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "At least one group is required", nil))
	}

	var teams []models.Team
	if err := db.DB.Where("tournament_id = ?", tournamentID).Order("name asc").Find(&teams).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch teams", nil))
	}
	if len(teams) < req.GroupCount {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "There are fewer enrolled teams than groups", nil))
	}

	if req.Shuffle {
		shuffleTeams(teams)
	}

	var matchCount int64
	db.DB.Model(&models.Match{}).Where("tournament_id = ?", tournamentID).Count(&matchCount)
	if matchCount > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "The fixture is already generated. Clear it before regrouping teams.", nil))
	}

	groups := make([]models.TournamentGroup, req.GroupCount)
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Start from a clean slate so repeated runs stay idempotent.
		var existing []uint
		tx.Model(&models.TournamentGroup{}).Where("tournament_id = ?", tournamentID).Pluck("id", &existing)
		if len(existing) > 0 {
			if err := tx.Exec("DELETE FROM tournament_group_teams WHERE tournament_group_id IN ?", existing).Error; err != nil {
				return err
			}
			if err := tx.Where("tournament_id = ?", tournamentID).Delete(&models.TournamentGroup{}).Error; err != nil {
				return err
			}
		}

		for i := range groups {
			groups[i] = models.TournamentGroup{
				TournamentID: uint(tournamentID),
				Name:         "Grupo " + string(rune('A'+i)),
			}
			if err := tx.Create(&groups[i]).Error; err != nil {
				return err
			}
		}

		// Snake distribution keeps group strength even when the team list is seeded.
		buckets := make([][]uint, req.GroupCount)
		for i, team := range teams {
			round := i / req.GroupCount
			slot := i % req.GroupCount
			if round%2 == 1 {
				slot = req.GroupCount - 1 - slot
			}
			buckets[slot] = append(buckets[slot], team.ID)
		}

		for i := range groups {
			if err := assignTeams(tx, &groups[i], buckets[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not distribute teams", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToGroupResponseList(groups), "Teams distributed successfully", nil))
}

// Delete godoc
// @Summary Delete a tournament group
// @Description Delete a group. Refuses when matches were already generated for it (Admin/Staff only)
// @Tags groups
// @Produce  json
// @Param id path int true "Tournament ID"
// @Param group_id path int true "Group ID"
// @Success 200 {object} dtos.BaseResponse[dtos.TournamentGroupResponse]
// @Security Bearer
// @Router /staff/tournaments/{id}/groups/{group_id} [delete]
func (h *GroupHandler) Delete(c echo.Context) error {
	group, err := loadGroup(c.Param("id"), c.Param("group_id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "Group not found", nil))
	}

	var matchCount int64
	db.DB.Model(&models.Match{}).Where("group_id = ?", group.ID).Count(&matchCount)
	if matchCount > 0 {
		return c.JSON(http.StatusConflict, dtos.NewResponse[interface{}](nil, "Group has matches and cannot be deleted", nil))
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM tournament_group_teams WHERE tournament_group_id = ?", group.ID).Error; err != nil {
			return err
		}
		return tx.Delete(&group).Error
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete group", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToGroupResponse(group), "Group deleted successfully", nil))
}
