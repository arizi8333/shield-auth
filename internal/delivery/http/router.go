package http

import (
	"shield-auth/internal/delivery/http/handler"
	"shield-auth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

// NewRouter sets up the Gin router with all the necessary routes and middleware for the authentication service.
func NewRouter(h *handler.AuthHandler, secret string, rl *middleware.RateLimiter) *gin.Engine {
	r := gin.Default()

	// Initialize the authentication middleware with the provided secret key.
	authMiddleware := middleware.NewAuthMiddleware(secret)

	api := r.Group("/api/v1")

	// Set up the /auth routes for login, registration, token refresh, and logout, applying rate limiting to the login and register routes to prevent brute-force attacks.
	auth := api.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/register", h.Register)

		auth.POST("/refresh", h.Refresh)
		auth.POST("/logout", h.Logout)
	}

	// Set up the /users routes, applying authentication and rate limiting middleware to ensure only authenticated users can access them and to prevent abuse.
	users := api.Group("/users")
	// Protect the /users routes with authentication and rate limiting middleware to ensure only authenticated users can access them and to prevent abuse. The LimitByUser middleware will limit requests based on the user_id from JWT claims, allowing for more granular rate limiting.
	users.Use(authMiddleware.RequireAuth(), rl.LimitByUser())
	{
		users.GET("/me", func(c *gin.Context) {
			userID, _ := c.Get("user_id")

			c.JSON(200, gin.H{
				"user_id": userID,
			})
		})
	}

	admin := api.Group("/admin")
	// Protect the /admin routes with authentication and role-based middleware to ensure only admin users can access them.
	admin.Use(authMiddleware.RequireAuth(), middleware.RequireRole("admin"))
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "admin only"})
		})
	}

	return r
}
