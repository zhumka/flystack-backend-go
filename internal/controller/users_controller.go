package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/service"
)

// UsersController — админское управление пользователями (§6.11).
type UsersController struct {
	users *service.UsersService
}

func NewUsersController(users *service.UsersService) *UsersController {
	return &UsersController{users: users}
}

type updateUserRequest struct {
	Role     *string `json:"role"`
	IsActive *bool   `json:"is_active"`
}

// List — GET /api/admin/users.
func (ctrl *UsersController) List(c *gin.Context) {
	users, err := ctrl.users.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// Update — PATCH /api/admin/users/:id (роль и/или блокировка).
func (ctrl *UsersController) Update(c *gin.Context) {
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := ctrl.users.Update(c.Request.Context(), c.Param("id"), req.Role, req.IsActive)
	if errors.Is(err, service.ErrInvalidRole) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"})
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}
	c.JSON(http.StatusOK, user)
}
