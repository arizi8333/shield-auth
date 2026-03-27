package handler

import (
	"net/http"

	"shield-auth/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Service *service.AuthService
}

// Register handles user registration requests, creating a new user in the system.
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Email    string
		Password string
	}

	c.BindJSON(&req)

	err := h.Service.Register(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

// Login handles user login requests, validating credentials and returning a JWT token if successful.
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string
		Password string
	}

	c.BindJSON(&req)

	access, refresh, err := h.Service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(401, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

// Refresh handles the token refresh process, validating the old refresh token and issuing new access and refresh tokens if valid.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	c.BindJSON(&req)

	access, refresh, err := h.Service.Refresh(req.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

// Logout handles user logout requests, deleting the provided refresh token from the system to invalidate it.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	c.BindJSON(&req)

	_ = h.Service.Logout(req.RefreshToken)

	c.JSON(200, gin.H{"message": "logged out"})
}
