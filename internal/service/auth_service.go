package service

import (
	"errors"
	"time"

	"shield-auth/internal/domain"
	"shield-auth/internal/pkg/hash"
	"shield-auth/internal/pkg/jwt"
	"shield-auth/internal/repository"

	"github.com/google/uuid"
)

type AuthService struct {
	UserRepo  *repository.UserRepository
	TokenRepo *repository.RefreshTokenRepository
}

// Register handles user registration requests, creating a new user in the system.
func (s *AuthService) Register(email, password string) error {
	hashed, _ := hash.Hash(password)

	user := domain.User{
		ID:       uuid.NewString(),
		Email:    email,
		Password: hashed,
		Role:     "user",
	}

	return s.UserRepo.Create(user)
}

// Login handles user login requests, validating credentials and returning a JWT token if successful.
func (s *AuthService) Login(email, password string) (string, string, error) {
	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", "", err
	}

	if !hash.Compare(user.Password, password) {
		return "", "", errors.New("invalid password")
	}

	accessToken, _ := jwt.GenerateAccessToken(user.ID, user.Role)
	refreshToken, exp, _ := jwt.GenerateRefreshToken(user.ID)

	_ = s.TokenRepo.Create(user.ID, refreshToken, exp)

	return accessToken, refreshToken, nil
}

// Refresh handles the token refresh process, validating the old refresh token and issuing new access and refresh tokens if valid.
func (s *AuthService) Refresh(oldToken string) (string, string, error) {
	userID, exp, err := s.TokenRepo.Find(oldToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	if time.Now().After(exp) {
		_ = s.TokenRepo.Delete(oldToken)
		return "", "", errors.New("expired refresh token")
	}

	// ROTATION → delete old token
	_ = s.TokenRepo.Delete(oldToken)

	// generate new tokens
	accessToken, _ := jwt.GenerateAccessToken(userID, "user")
	newRefresh, newExp, _ := jwt.GenerateRefreshToken(userID)

	_ = s.TokenRepo.Create(userID, newRefresh, newExp)

	return accessToken, newRefresh, nil
}

// Logout handles user logout requests, deleting the provided refresh token from the system to invalidate it.
func (s *AuthService) Logout(refreshToken string) error {
	return s.TokenRepo.Delete(refreshToken)
}
