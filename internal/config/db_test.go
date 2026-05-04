package config

import (
	"os"
	"testing"
)

func TestOpenDB_InvalidConnection(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://invalid:invalid@localhost:5432/nonexistent")
	os.Setenv("JWT_SECRET", "test-secret")

	// Skip test if no database available
	cfg, err := Load()
	if err != nil {
		t.Skip("Config load failed, skipping DB test")
	}

	_, err = cfg.OpenDB()
	if err == nil {
		t.Fatal("OpenDB() expected error for invalid connection")
	}
}
