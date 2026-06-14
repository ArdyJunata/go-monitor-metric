package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// UserHandler handles all auth-related HTTP endpoints.
type UserHandler struct {
	userService ports.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService ports.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// userResponse is a DTO that omits the PasswordHash field for safe JSON output.
type userResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// Register handles POST /auth/register
func (h *UserHandler) Register(c *gin.Context) {
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	user, err := h.userService.Register(c.Request.Context(), body.Name, body.Email, body.Password)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, response.SuccessResponse(userResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, "Registration successful"))
}

// Login handles POST /auth/login
func (h *UserHandler) Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	token, user, err := h.userService.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse(gin.H{
		"token": token,
		"user": userResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	}, "Login successful"))
}

// GetProfile handles GET /auth/me
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetString("userID")
	user, err := h.userService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(userResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, ""))
}

// UpdateProfile handles PUT /auth/me
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString("userID")
	var body struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	user, err := h.userService.UpdateProfile(c.Request.Context(), userID, body.Name, body.Email)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(userResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, "Profile updated"))
}

// ChangePassword handles PUT /auth/me/password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetString("userID")
	var body struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	if err := h.userService.ChangePassword(c.Request.Context(), userID, body.OldPassword, body.NewPassword); err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(nil, "Password updated"))
}
