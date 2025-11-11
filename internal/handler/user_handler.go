package handler

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/anlukk/denet-test-task/internal/entities/dto"
	"github.com/anlukk/denet-test-task/internal/handler/helper"
	"github.com/anlukk/denet-test-task/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService service.UserService
	Responder   helper.Responder
}

func NewUserHandler(
	userService service.UserService,
	responder helper.Responder,
) *UserHandler {
	return &UserHandler{
		UserService: userService,
		Responder:   responder,
	}
}

// GetUserStatus retrieves all available information about a user
// @Summary Get user status
// @Description Retrieves all available information about a user including balance, tasks, etc.
// @Tags user
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Security BearerAuth
// @Success 200 {object} dto.UserStatusResponse
// @Failure 400 {string} string "Invalid user ID"
// @Failure 404 {string} string "User not found"
// @Failure 500 {string} string "Server error"
// @Router /users/{id}/status [get]
func (u *UserHandler) GetUserStatus(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	callerUserID := c.GetInt64("userID")
	if callerUserID != userID {
		c.JSON(403, gin.H{"error": "Access denied"})
		return
	}

	userStatus, err := u.UserService.GetUserStatus(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(404, gin.H{"error": "User not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, userStatus)
}

// GetLeaderboard retrieves top users by balance
// @Summary Get leaderboard
// @Description Retrieves top users with the highest balance
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.LeaderboardEntry
// @Failure 500 {string} string "Server error"
// @Router /users/leaderboard [get]
func (u *UserHandler) GetLeaderboard(c *gin.Context) {
	leaderboard, err := u.UserService.GetLeaderboard(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, leaderboard)
}

// CompleteTask completes a task for a user
// @Summary Complete task
// @Description Completes a task and updates user's balance
// @Tags user
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Security BearerAuth
// @Success 200 {object} dto.TaskCompleteResponse
// @Failure 400 {string} string "Invalid user ID"
// @Failure 403 {string} string "Access denied"
// @Failure 500 {string} string "Server error"
// @Router /users/{id}/task/complete [post]
func (u *UserHandler) CompleteTask(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	callerUserID := c.GetInt64("userID")
	if callerUserID != userID {
		c.JSON(403, gin.H{"error": "Access denied"})
		return
	}

	result, err := u.UserService.CompleteTask(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, result)
}

// SetReferrer sets referrer for a user
// @Summary Set referrer
// @Description Sets referrer code (another user's ID) for a user
// @Tags user
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Security BearerAuth
// @Success 200 {object} dto.ReferrerResponse
// @Failure 400 {string} string "Invalid user ID or referrer"
// @Failure 403 {string} string "Access denied"
// @Failure 500 {string} string "Server error"
// @Router /users/{id}/referrer [post]
func (u *UserHandler) SetReferrer(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	callerUserID := c.GetInt64("userID")
	if callerUserID != userID {
		c.JSON(403, gin.H{"error": "Access denied"})
		return
	}

	var referrerRequest dto.ReferrerRequest
	if err := c.ShouldBindJSON(&referrerRequest); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err = u.UserService.SetReferrer(c.Request.Context(), userID, referrerRequest.ReferrerID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, gin.H{"message": "Referrer set successfully"})
}


// GetUserByUsername retrieves a user by their username
// @Summary Get user by username
// @Description Retrieves a user by their unique username
// @Tags user
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} dto.UserDTO
// @Failure 400 {string} string "Invalid username"
// @Failure 404 {string} string "User not found"
// @Failure 500 {string} string "Server error"
// @Router /user/{username} [get]
func (u *UserHandler) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")

	user, err := u.UserService.GetByUsername(c.Request.Context(), username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(404, gin.H{"error": "User not found"})
			return
		}
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, helper.ToUserDTO(user))
}

// UpdateUser updates an existing user
// @Summary Update user details
// @Description Updates an existing user based on the provided user data
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.UserDTO true "Updated user data"
// @Success 200 {object} dto.StatusUserResponse
// @Failure 400 {string} string "Invalid input"
// @Failure 404 {string} string "User not found"
// @Failure 500 {string} string "Server error"
// @Router /user [put]
func (u *UserHandler) UpdateUser(c *gin.Context) {
	var userRequest dto.UserDTO
	
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	updatedUser := helper.ToModelUser(&userRequest)

	err := u.UserService.Update(c.Request.Context(), updatedUser)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, updatedUser)
}

// DeleteUser deletes a user by username
// @Summary Delete user by username
// @Description Deletes a user from the system using their username
// @Tags user
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} dto.StatusUserResponse
// @Failure 400 {string} string "Invalid username"
// @Failure 404 {string} string "User not found"
// @Failure 500 {string} string "Server error"
// @Router /user/{username} [delete]
func (u *UserHandler) DeleteUser(c *gin.Context) {
	username := c.Param("username")

	err := u.UserService.Delete(c.Request.Context(), username)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, dto.StatusUserResponse{Status: "delete: success"})
}

// CreateUser creates a single user
// @Summary Create a user
// @Description Creates a single user with the provided data
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.UserDTO true "User data"
// @Success 200 {object} dto.StatusUserResponse
// @Failure 400 {string} string "Invalid input"
// @Failure 500 {string} string "Server error"
// @Router /user [post]
func (u *UserHandler) CreateUser(c *gin.Context) {
	var userRequest dto.UserDTO
	
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user := helper.ToModelUser(&userRequest)

	err := u.UserService.Add(c.Request.Context(), user)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, user)
}
