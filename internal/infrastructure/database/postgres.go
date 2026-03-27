package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// NewPostgres initializes a new PostgreSQL database connection using the provided URL. It returns a pointer to the sql.DB instance or logs a fatal error if the connection fails.
func NewPostgres(url string) *sql.DB {
	db, err := sql.Open("postgres", url)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}
