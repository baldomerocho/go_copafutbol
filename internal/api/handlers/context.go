package handlers

import (
	"math/rand"

	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// shuffleTeams randomizes a slice in place, used when an organizer asks for a
// random draw instead of a seeded one.
func shuffleTeams(teams []models.Team) {
	rand.Shuffle(len(teams), func(i, j int) {
		teams[i], teams[j] = teams[j], teams[i]
	})
}

// claims returns the JWT claims stored by middleware.JWTMiddleware, or nil on
// routes that are not behind the middleware. Callers must tolerate the nil case:
// a bare type assertion panics and takes the whole request down.
func claims(c echo.Context) jwt.MapClaims {
	claims, ok := c.Get("user").(jwt.MapClaims)
	if !ok {
		return nil
	}
	return claims
}

// currentUserID returns the authenticated user's ID, or 0 when unauthenticated.
func currentUserID(c echo.Context) uint {
	cl := claims(c)
	if cl == nil {
		return 0
	}
	id, ok := cl["user_id"].(float64)
	if !ok {
		return 0
	}
	return uint(id)
}

// currentRole returns the authenticated user's role, or an empty role when
// unauthenticated.
func currentRole(c echo.Context) models.UserRole {
	cl := claims(c)
	if cl == nil {
		return ""
	}
	role, ok := cl["role"].(string)
	if !ok {
		return ""
	}
	return models.UserRole(role)
}

// isManager reports whether the caller is a plain team manager, the role that
// gets its rows scoped to what it owns.
func isManager(c echo.Context) bool {
	return currentRole(c) == models.RoleManager
}

// isAdmin reports whether the caller is an administrator.
func isAdmin(c echo.Context) bool {
	return currentRole(c) == models.RoleAdmin
}

// isStaffOrAdmin reports whether the caller runs the competition, as opposed to
// a team manager or an anonymous visitor.
func isStaffOrAdmin(c echo.Context) bool {
	role := currentRole(c)
	return role == models.RoleStaff || role == models.RoleAdmin
}
