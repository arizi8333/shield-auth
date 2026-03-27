package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// getSecret reads the JWT secret from environment variable
func getSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET is not set in environment")
	}
	return []byte(secret)
}

// GenerateAccessToken creates a JWT access token containing the user ID and role, with an expiration time of 15 minutes.
func GenerateAccessToken(userID, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(getSecret())
}

// GenerateRefreshToken creates a JWT refresh token containing the user ID and an expiration time of 7 days.
func GenerateRefreshToken(userID string) (string, time.Time, error) {
	exp := time.Now().Add(7 * 24 * time.Hour)

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     exp.Unix(),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(getSecret())
	return token, exp, err
}
