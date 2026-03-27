package repository

import (
	"database/sql"
	"time"
)

type RefreshTokenRepository struct {
	DB *sql.DB
}

// Create inserts a new refresh token into the database, associating it with a user ID and an expiration time. It takes the user ID, token string, and expiration time as input and returns an error if the operation fails.
func (r *RefreshTokenRepository) Create(userID, token string, exp time.Time) error {
	_, err := r.DB.Exec(
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1,$2,$3)",
		userID, token, exp,
	)
	return err
}

// Find retrieves the user ID and expiration time associated with a given refresh token. It returns an error if the token is not found or if there is a database error.
func (r *RefreshTokenRepository) Find(token string) (string, time.Time, error) {
	row := r.DB.QueryRow(
		"SELECT user_id, expires_at FROM refresh_tokens WHERE token=$1",
		token,
	)

	var userID string
	var exp time.Time

	err := row.Scan(&userID, &exp)
	return userID, exp, err
}

// Delete removes a refresh token from the database, effectively invalidating it. It takes the token string as input and returns an error if the operation fails.
func (r *RefreshTokenRepository) Delete(token string) error {
	_, err := r.DB.Exec(
		"DELETE FROM refresh_tokens WHERE token=$1",
		token,
	)
	return err
}
