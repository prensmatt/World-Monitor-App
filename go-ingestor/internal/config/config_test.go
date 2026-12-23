
package config

import (
	"testing"
	"time"
)

func TestLoad_DefaultConfig(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "")
	t.Setenv("INGEST_INTERVAL", "")
	t.Setenv("HTTP_TIMEOUT", "")
	t.Setenv("ECONOMY_API_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.FrankfurterBaseURL != "https://api.frankfurter.dev/v2" {
		t.Errorf("expected https://api.frankfurter.dev/v2, got %s", cfg.FrankfurterBaseURL)
	}
	if cfg.IngestInterval != 24*time.Hour {
		t.Errorf("expected 24 hours, got %v", cfg.IngestInterval)
	}
	if cfg.HTTPTimeout != 120*time.Second {
		t.Errorf("expected 120 seconds, got %v", cfg.HTTPTimeout)
	}
	if cfg.EconomyAPIURL != "http://localhost:8085" {
		t.Errorf("expected http://localhost:8085, got %s", cfg.EconomyAPIURL)
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "https://example.com/api")
	t.Setenv("INGEST_INTERVAL", "12h")
	t.Setenv("HTTP_TIMEOUT", "5s")
	t.Setenv("ECONOMY_API_URL", "http://localhost:9090")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.FrankfurterBaseURL != "https://example.com/api" {
		t.Errorf("expected https://example.com/api, got %s", cfg.FrankfurterBaseURL)
	}
	if cfg.IngestInterval != 12*time.Hour {
		t.Errorf("expected 12 hours, got %v", cfg.IngestInterval)
	}
	if cfg.HTTPTimeout != 5*time.Second {
		t.Errorf("expected 5 seconds, got %v", cfg.HTTPTimeout)
	}
	if cfg.EconomyAPIURL != "http://localhost:9090" {
		t.Errorf("expected http://localhost:9090, got %s", cfg.EconomyAPIURL)
	}
}

func TestLoad_InvalidURL(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "abc://vbvcnx.com")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_InvalidEconomyAPIURL(t *testing.T) {
	t.Setenv("ECONOMY_API_URL", "abc://example.com")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_InvalidDuration(t *testing.T) {
	t.Setenv("INGEST_INTERVAL", "invalid data")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_NegativeDuration(t *testing.T) {
	t.Setenv("INGEST_INTERVAL", "-1h")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_InvalidHTTPTimeout(t *testing.T) {
	t.Setenv("HTTP_TIMEOUT", "invalid data")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
