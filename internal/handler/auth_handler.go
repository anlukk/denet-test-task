package handler

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/anlukk/denet-test-task/internal/entities/dto"
	"github.com/anlukk/denet-test-task/internal/handler/helper"
	"github.com/anlukk/denet-test-task/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService service.AuthService
	Responder   helper.Responder
}

func NewAuthHandler(
	authService service.AuthService,
	responder helper.Responder,
) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Responder:   responder,
	}
}


// LoginUser logs a user into the system
// @Summary User login
// @Description Authenticates a user with username and password, and returns a JWT token
// @Tags user
// @Accept json
// @Produce json
// @Param user body dto.UserDTO true "User login credentials"
// @Success 200 {object} dto.UserResponse
// @Failure 400 {string} string "Invalid input"
// @Failure 401 {string} string "Invalid credentials"
// @Failure 404 {string} string "User not found"
// @Failure 500 {string} string "Server error"
// @Router /user/login [post]
func (u *AuthHandler) Login(c *gin.Context) {
	var userRequest dto.UserDTO
	
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		c.JSON(400, gin.H{"error": "Bad request"})
		return
	}

	username := userRequest.Username
	password := userRequest.Password

	token, err := u.AuthService.Login(c.Request.Context(), username, password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(404, gin.H{"error": "User not found"})
			return
		} else if strings.Contains(err.Error(), "invalid password") {
			c.JSON(401, gin.H{"error": "Invalid credentials"})
			return
		}
		c.JSON(500, gin.H{"error": "Internal Server Error"})
		return
	}

	response := dto.UserResponse{
		Token:     token,
		ID:        userRequest.ID,
		TokenType: "Bearer",
	}

	u.Responder.OutputJSON(c.Writer, response)
}

// LogoutUser logs a user out of the system
// @Summary User logout
// @Description Logs a user out and returns a success message
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} dto.StatusUserResponse
// @Failure 500 {string} string "Server error"
// @Router /user/logout [post]
func (u *AuthHandler) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(401, gin.H{"error": "Authorization header missing"})
		return
	}

	token := strings.Split(authHeader, " ")[1]

	err := u.AuthService.Logout(c.Request.Context(), token)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	u.Responder.OutputJSON(c.Writer, dto.StatusUserResponse{Status: "success"})
}