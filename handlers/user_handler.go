package handlers

import (
	"errors"
	"net/http"

	"web/models"
	"web/services"

	"github.com/gin-gonic/gin"
)

// UserHandler holds service dependencies (decoupled from DB)
type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// RegisterUser handles POST /api/register
func (h *UserHandler) RegisterUser(c *gin.Context) {
	var input models.CreateUserInput

	// 1. Bind and validate incoming JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	// 2. Call service layer
	user, err := h.userService.CreateUser(input)
	if err != nil {
		// Distinguish validation errors from server errors
		var validationErr *services.ValidationError
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": validationErr.Message,
				"field":   validationErr.Field,
			})
			return
		}

		// Generic server error
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "an internal error occurred, please try again later",
		})
		return
	}

	// 3. Success response
	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   user,
	})
}

// Package-level shorthand wired up in main (for simple single-service setups)
var RegisterUser = func(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"status":  "error",
		"message": "handler not initialized — wire via NewUserHandler in main.go",
	})
}
