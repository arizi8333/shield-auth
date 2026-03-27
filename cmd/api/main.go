package main

import (
	"shield-auth/internal/config"
	"shield-auth/internal/delivery/http"
	"shield-auth/internal/delivery/http/handler"
	"shield-auth/internal/delivery/http/middleware"
	"shield-auth/internal/infrastructure/cache"
	"shield-auth/internal/infrastructure/database"
	"shield-auth/internal/repository"
	"shield-auth/internal/service"
	"time"
)

func main() {
	// Load configuration settings from environment variables or configuration files.
	cfg := config.Load()

	// Initialize PostgreSQL database connection using the provided database URL from the configuration.
	db := database.NewPostgres(cfg.DBUrl)

	// Initialize Redis client for rate limiting and other caching needs.
	redisClient := cache.NewRedis(cfg.RedisAddr)

	// repositories for users and refresh tokens, which will interact with the database to perform CRUD operations.
	userRepo := &repository.UserRepository{DB: db}
	tokenRepo := &repository.RefreshTokenRepository{DB: db}

	// services that contain the business logic for authentication, utilizing the repositories to manage users and tokens.
	authService := &service.AuthService{
		UserRepo:  userRepo,
		TokenRepo: tokenRepo,
	}

	// handlers that will handle incoming HTTP requests, calling the appropriate service methods to process authentication-related actions.
	authHandler := &handler.AuthHandler{
		Service: authService,
	}

	// rate limiter with a limit of 5 requests per minute for login and register routes to prevent brute-force attacks.
	rateLimiter := middleware.NewRateLimiter(redisClient, 5, time.Minute)

	// router sets up the Gin router with all the necessary routes and middleware for the authentication service, including authentication and rate limiting.
	r := http.NewRouter(authHandler, cfg.JWTSecret, rateLimiter)

	r.Run(":" + cfg.Port)
}
