package handlers

import (
	"net/http"
	"strings"

	"github.com/baldomerocho/copafutbol/internal/api/dtos"
	"github.com/baldomerocho/copafutbol/internal/db"
	"github.com/baldomerocho/copafutbol/internal/mappers"
	"github.com/baldomerocho/copafutbol/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct{}

// GetAll godoc
// @Summary List users
// @Description Get a list of users. If called by Staff, it only returns Managers.
// @Tags users
// @Produce json
// @Param role query string false "Filter by role"
// @Param search query string false "Filter by name or email"
// @Param page query int false "Page number"
// @Param per_page query int false "Rows per page (max 200)"
// @Success 200 {object} dtos.BaseResponse[[]dtos.UserResponse]
// @Security Bearer
// @Router /admin/users [get]
// @Router /staff/managers [get]
func (h *UserHandler) GetAll(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	role := userClaims["role"].(string)
	filterRole := c.QueryParam("role")

	query := db.DB
	if role == "staff" {
		query = query.Where("role = ?", models.RoleManager)
	} else if filterRole != "" {
		query = query.Where("role = ?", filterRole)
	}
	if search := strings.TrimSpace(c.QueryParam("search")); search != "" {
		like := "%" + search + "%"
		query = query.Where("name ILIKE ? OR email ILIKE ?", like, like)
	}

	paging := pagingFrom(c)
	query, meta, err := applyPaging(query, &models.User{}, paging)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch users", nil))
	}

	var users []models.User
	if err := query.Order("name asc").Find(&users).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not fetch users", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponseList(users),
		"Users fetched successfully", finishPaging(meta, paging, len(users))))
}

// GetByID godoc
// @Summary Get user detail
// @Description Get a specific user by ID
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /admin/users/{id} [get]
// @Router /staff/managers/{id} [get]
func (h *UserHandler) GetByID(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := c.Param("id")
	role := userClaims["role"].(string)

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	if role == "staff" && user.Role != models.RoleManager {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "You can only manage managers", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponse(user), "User fetched successfully", nil))
}

// Create godoc
// @Summary Create a user
// @Description Create a new user (Staff can only create Managers)
// @Tags users
// @Accept json
// @Produce json
// @Param user body dtos.UserCreateRequest true "User data"
// @Success 201 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /admin/users [post]
// @Router /staff/managers [post]
func (h *UserHandler) Create(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	role := userClaims["role"].(string)
	req := new(dtos.UserCreateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	if role == "staff" && req.Role != models.RoleManager {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Staff can only create managers", nil))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not hash password", nil))
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     req.Role,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "User already exists or DB error", nil))
	}

	return c.JSON(http.StatusCreated, dtos.NewResponse(mappers.ToUserResponse(user), "User created successfully", nil))
}

// Update godoc
// @Summary Update a user
// @Description Update a user (Staff can only update Managers)
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body dtos.UserUpdateRequest true "User data"
// @Success 200 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /admin/users/{id} [put]
// @Router /staff/managers/{id} [put]
func (h *UserHandler) Update(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := c.Param("id")
	role := userClaims["role"].(string)
	req := new(dtos.UserUpdateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	if role == "staff" && user.Role != models.RoleManager {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Staff can only update managers", nil))
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Role != nil {
		if role == "staff" && *req.Role != models.RoleManager {
			return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Staff can only set role to manager", nil))
		}
		user.Role = *req.Role
	}
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not hash password", nil))
		}
		user.Password = string(hashedPassword)
	}

	if err := db.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update user", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponse(user), "User updated successfully", nil))
}

// Delete godoc
// @Summary Delete a user
// @Description Delete a user (Staff can only delete Managers)
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dtos.BaseResponse[any]
// @Security Bearer
// @Router /admin/users/{id} [delete]
// @Router /staff/managers/{id} [delete]
func (h *UserHandler) Delete(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := c.Param("id")
	role := userClaims["role"].(string)

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	if role == "staff" && user.Role != models.RoleManager {
		return c.JSON(http.StatusForbidden, dtos.NewResponse[interface{}](nil, "Staff can only delete managers", nil))
	}

	if err := db.DB.Delete(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not delete user", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse[interface{}](nil, "User deleted successfully", nil))
}

// GetProfile godoc
// @Summary Get profile
// @Description Get profile of the authenticated user
// @Tags users
// @Produce json
// @Success 200 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /profile [get]
func (h *UserHandler) GetProfile(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := userClaims["user_id"].(float64)

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponse(user), "User fetched successfully", nil))
}

// UpdateProfile godoc
// @Summary Update profile
// @Description Update profile of the authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Param user body dtos.UserUpdateProfileRequest true "User data"
// @Success 200 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /profile [put]
func (h *UserHandler) UpdateProfile(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := userClaims["user_id"].(float64)
	req := new(dtos.UserUpdateProfileRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	if err := db.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update user", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponse(user), "User updated successfully", nil))
}

// UpdatePassword godoc
// @Summary Update password
// @Description Update password of the authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Param user body dtos.UserUpdatePasswordRequest true "User data"
// @Success 200 {object} dtos.BaseResponse[dtos.UserResponse]
// @Security Bearer
// @Router /profile/password [put]
func (h *UserHandler) UpdatePassword(c echo.Context) error {
	userClaims := c.Get("user").(jwt.MapClaims)
	id := userClaims["user_id"].(float64)
	req := new(dtos.UserUpdatePasswordRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, dtos.NewResponse[interface{}](nil, "Invalid request", nil))
	}

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, dtos.NewResponse[interface{}](nil, "User not found", nil))
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		return c.JSON(http.StatusUnauthorized, dtos.NewResponse[interface{}](nil, "Invalid current password", nil))
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not hash new password", nil))
	}

	user.Password = string(hashedPassword)

	if err := db.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dtos.NewResponse[interface{}](nil, "Could not update password", nil))
	}

	return c.JSON(http.StatusOK, dtos.NewResponse(mappers.ToUserResponse(user), "Password updated successfully", nil))
}
