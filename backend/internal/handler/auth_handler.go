package handler

import (
	"net/http"
	"time"

	"goals-system/backend/internal/dto"
	"goals-system/backend/internal/middleware"
	"goals-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

const refreshTokenCookie = "refresh_token"

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	user, err := h.authSvc.Register(req)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data": gin.H{
			"user": dto.UserResponse{
				ID:        user.ID,
				Email:     user.Email,
				Name:      user.Name,
				CreatedAt: user.CreatedAt.Format(time.RFC3339),
			},
		},
	})
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	user, accessToken, refreshToken, err := h.authSvc.Login(req)
	if err != nil {
		middleware.RespondServiceError(c, err)
		return
	}

	h.setRefreshCookie(c, refreshToken)

	c.JSON(http.StatusOK, gin.H{
		"data": dto.LoginResponse{
			AccessToken: accessToken,
			User: dto.UserResponse{
				ID:        user.ID,
				Email:     user.Email,
				Name:      user.Name,
				CreatedAt: user.CreatedAt.Format(time.RFC3339),
			},
		},
	})
}

// POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie(refreshTokenCookie)
	if err != nil {
		middleware.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "refresh token required")
		return
	}

	accessToken, user, err := h.authSvc.RefreshAccessToken(refreshToken)
	if err != nil {
		h.clearRefreshCookie(c)
		middleware.RespondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": dto.LoginResponse{
			AccessToken: accessToken,
			User: dto.UserResponse{
				ID:        user.ID,
				Email:     user.Email,
				Name:      user.Name,
				CreatedAt: user.CreatedAt.Format(time.RFC3339),
			},
		},
	})
}

// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) setRefreshCookie(c *gin.Context, token string) {
	maxAge := int(7 * 24 * time.Hour / time.Second)
	c.SetCookie(refreshTokenCookie, token, maxAge, "/api/v1/auth/refresh", "", false, true)
}

func (h *AuthHandler) clearRefreshCookie(c *gin.Context) {
	c.SetCookie(refreshTokenCookie, "", -1, "/api/v1/auth/refresh", "", false, true)
}
