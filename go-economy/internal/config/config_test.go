package config

import (
	"testing"
)

func TestLoad_DefaultConfig(t *testing.T) {
	t.Setenv("SERVER_PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_SSL_MODE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.ServerPort != "8080" {
		t.Errorf("expected 8080, got %s", cfg.ServerPort)
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("expected localhost, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 5435 {
		t.Errorf("expected 5435, got %d", cfg.DBPort)
	}
	if cfg.DBUser != "postgres" {
		t.Errorf("expected postgres, got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "" {
		t.Errorf("expected empty password, got %s", cfg.DBPassword)
	}
	if cfg.DBName != "economy" {
		t.Errorf("expected economy, got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "disable" {
		t.Errorf("expected disable, got %s", cfg.DBSSLMode)
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("DB_HOST", "192.168.1.10")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "admin")
	t.Setenv("DB_PASSWORD", "secret123")
	t.Setenv("DB_NAME", "test_economy")
	t.Setenv("DB_SSL_MODE", "require")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.ServerPort != "9090" {
		t.Errorf("expected 9090, got %s", cfg.ServerPort)
	}
	if cfg.DBHost != "192.168.1.10" {
		t.Errorf("expected 192.168.1.10, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 5433 {
		t.Errorf("expected 5433, got %d", cfg.DBPort)
	}
	if cfg.DBUser != "admin" {
		t.Errorf("expected admin, got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "secret123" {
		t.Errorf("expected secret123, got %s", cfg.DBPassword)
	}
	if cfg.DBName != "test_economy" {
		t.Errorf("expected test_economy, got %s", cfg.DBName)
	}
	if cfg.DBSSLMode != "require" {
		t.Errorf("expected require, got %s", cfg.DBSSLMode)
	}
}

func TestLoad_InvalidDBPort(t *testing.T) {
	t.Setenv("DB_PORT", "abc")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for invalid DB_PORT")
	}
}

func TestLoad_NegativeDBPort(t *testing.T) {
	t.Setenv("DB_PORT", "-1")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for negative DB_PORT")
	}
}

func TestLoad_DBPortTooHigh(t *testing.T) {
	t.Setenv("DB_PORT", "70000")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for DB_PORT above 65535")
	}
}
