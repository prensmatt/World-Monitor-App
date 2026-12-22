package config

import (
	"testing"
	"time"
)

func TestLoad_DefaultConfig(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "")
	t.Setenv("BASE_CURRENCY", "")
	t.Setenv("INGEST_INTERVAL", "")
	t.Setenv("HTTP_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.FrankfurterBaseURL != "https://api.frankfurter.dev/v2" {
		t.Errorf("expected https://api.frankfurter.dev/v2, got %s", cfg.FrankfurterBaseURL)
	}
	if cfg.BaseCurrency != "USD" {
		t.Errorf("expected USD, got %s", cfg.BaseCurrency)
	}
	if cfg.IngestInterval != 24*time.Hour {
		t.Errorf("expected 24 hour, got %v", cfg.IngestInterval)
	}
	if cfg.HTTPTimeout != 10*time.Second {
		t.Errorf("expected 10 seconds, got %v", cfg.HTTPTimeout)
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "https://example.com/api")
	t.Setenv("BASE_CURRENCY", "EUR")
	t.Setenv("INGEST_INTERVAL", "12h")
	t.Setenv("HTTP_TIMEOUT", "5s")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.FrankfurterBaseURL != "https://example.com/api" {
		t.Errorf("expected https://example.com/api, got %s", cfg.FrankfurterBaseURL)
	}
	if cfg.BaseCurrency != "EUR" {
		t.Errorf("expected EUR, got %s", cfg.BaseCurrency)
	}
	if cfg.IngestInterval != 12*time.Hour {
		t.Errorf("expected 12 hours, got %v", cfg.IngestInterval)
	}
	if cfg.HTTPTimeout != 5*time.Second {
		t.Errorf("expected 5 seconds, got %s", cfg.HTTPTimeout)
	}
}

func TestLoad_InvalidURL(t *testing.T) {
	t.Setenv("FRANKFURTER_BASE_URL", "abc://vbvcnx.com")

	_, err := Load()

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoad_InvalidCurrency(t *testing.T) {
	t.Setenv("BASE_CURRENCY", "us1")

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
