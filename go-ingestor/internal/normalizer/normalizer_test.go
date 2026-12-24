package normalizer

import (
	"testing"

	"go-ingestor/internal/provider"
)

func TestNormalize_Success(t *testing.T) {
	rawRates := []provider.RawRate{
		{
			Date:  "2026-12-07",
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}
	nRates, err := Normalize(rawRates)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(nRates) != 2 {
		t.Fatalf("expected 1 normalized rate, got %d", len(nRates))
	}
	if nRates[0].Base != "USD" {
		t.Errorf("expected USD, got %s", nRates[0].Base)
	}
	if nRates[0].Quote != "EUR" {
		t.Errorf("expected EUR, got %s", nRates[0].Quote)
	}
	if nRates[0].Rate != 0.85 {
		t.Errorf("expected 0.85, got %f", nRates[0].Rate)
	}
}

func TestNormalize_InvalidDate(t *testing.T) {
	rawRates := []provider.RawRate{
		{
			Date:  "invalid date",
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}
	_, err := Normalize(rawRates)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestNormalize_InvalidCurrency(t *testing.T) {
	rawRates := []provider.RawRate{
		{
			Date:  "2026-12-23",
			Base:  "USD",
			Quote: "AAVE",
			Rate:  1.25,
		},
		{
			Date:  "2026-12-23",
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}

	rates, err := Normalize(rawRates)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(rates) != 2 {
		t.Fatalf("expected 1 valid rate, got %d", len(rates))
	}

	if rates[0].Quote != "EUR" {
		t.Errorf("expected EUR, got %s", rates[0].Quote)
	}
}

func TestNormalize_SameCurrency(t *testing.T) {
	rawRates := []provider.RawRate{
		{
			Date:  "2026-12-23",
			Base:  "USD",
			Quote: "USD",
			Rate:  1.0,
		},
		{
			Date:  "2026-12-23",
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}

	rates, err := Normalize(rawRates)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(rates) != 2 {
		t.Fatalf("expected 1 valid rate, got %d", len(rates))
	}

	if rates[0].Quote != "EUR" {
		t.Errorf("expected EUR, got %s", rates[0].Quote)
	}
}

func TestNormalize_InvalidRate(t *testing.T) {
	rawRates := []provider.RawRate{
		{
			Date:  "2026-12-07",
			Base:  "USD",
			Quote: "EUR",
			Rate:  -1,
		},
	}

	_, err := Normalize(rawRates)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
