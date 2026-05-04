package repository

import (
	"database/sql"
	"os"
	"testing"
)

// skipIfNoDB skips the test if no database connection is available.
func skipIfNoDB(t *testing.T) *sql.DB {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres123@localhost:5432/urlshortener?sslmode=disable"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Skipping: no database connection")
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Skip("Skipping: cannot connect to database")
	}
	return db
}