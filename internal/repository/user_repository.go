package repository

import (
	"database/sql"
	"shield-auth/internal/domain"
)

type UserRepository struct {
	DB *sql.DB
}

// Create inserts a new user into the database. It takes a User struct as input and returns an error if the operation fails.
func (r *UserRepository) Create(user domain.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users (id, email, password, role) VALUES ($1,$2,$3,$4)",
		user.ID, user.Email, user.Password, user.Role,
	)
	return err
}

// FindByEmail retrieves a user from the database based on their email address. It returns a pointer to the User struct and an error if the user is not found or if there is a database error.
func (r *UserRepository) FindByEmail(email string) (*domain.User, error) {
	row := r.DB.QueryRow(
		"SELECT id, email, password, role FROM users WHERE email=$1",
		email,
	)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.Role)
	if err != nil {
		return nil, err
	}

	return &u, nil
}
