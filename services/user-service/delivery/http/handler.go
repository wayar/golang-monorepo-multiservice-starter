package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/response"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/usecase"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	userUsecase *usecase.UserUsecase
}

// NewUserHandler creates a new user handler
func NewUserHandler(userUsecase *usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

type createUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type updateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// CreateUser handles user creation
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(err.Error(), "Invalid request"))
		return
	}

	user, err := h.userUsecase.CreateUser(c.Request.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to create user"))
		return
	}

	c.JSON(http.StatusCreated, response.Success(user, "User created successfully"))
}

// GetUser handles getting a user by ID
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userUsecase.GetUser(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, response.Error(err.Error(), "User not found"))
		return
	}

	c.JSON(http.StatusOK, response.Success(user, "User retrieved successfully"))
}

// ListUsers handles listing users
func (h *UserHandler) ListUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, err := h.userUsecase.ListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to list users"))
		return
	}

	c.JSON(http.StatusOK, response.Success(users, "Users retrieved successfully"))
}

// UpdateUser handles updating a user
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Error(err.Error(), "Invalid request"))
		return
	}

	user, err := h.userUsecase.UpdateUser(c.Request.Context(), id, req.Name, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to update user"))
		return
	}

	c.JSON(http.StatusOK, response.Success(user, "User updated successfully"))
}

// DeleteUser handles deleting a user
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if err := h.userUsecase.DeleteUser(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, response.Error(err.Error(), "Failed to delete user"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil, "User deleted successfully"))
}
