package database

import (
	"testing"

	"go-economy/internal/config"
)

func TestNewPostgresDB_NilConfig(t *testing.T) {
	db, err := NewPostgresDB(nil)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if db != nil {
		t.Fatalf("expected nil database, got %v", db)
	}
}

func TestNewPostgresDB_InvalidConnection(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     59999,
		DBUser:     "postgres",
		DBPassword: "wrong",
		DBName:     "economy",
		DBSSLMode:  "disable",
	}

	db, err := NewPostgresDB(cfg)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if db != nil {
		t.Fatalf("expected nil database, got %v", db)
	}
}

func TestNewPostgresDB_Success(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     5435,
		DBUser:     "postgres",
		DBPassword: "secret123",
		DBName:     "economy",
		DBSSLMode:  "disable",
	}
	db, err := NewPostgresDB(cfg)
	if err != nil {
		t.Fatalf("expected nil, got error: %v", err)
	}
	if db == nil {
		t.Fatal("expected database connection, got nil")
	}
	defer db.Close()
}
