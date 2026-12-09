package worker

import (
	"context"
	"errors"
	"testing"

	"go-ingestor/internal/provider"
)

type mockProvider struct {
	rates []provider.RawRate
	err   error
}

func (m *mockProvider) Fetch(ctx context.Context) ([]provider.RawRate, error) {
	return m.rates, m.err
}

func TestWorker_Run_Success(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		err: nil,
	}
	worker := New(provider)

	nRates, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("expected no errors, got %v", err)
	}
	if len(nRates) != 1 {
		t.Fatalf("expected one item, got %d", len(nRates))
	}
	if nRates[0].Base != "USD" || nRates[0].Quote != "EUR" || nRates[0].Rate != 0.85 {
		t.Fatalf("expected valid rates [USD, EUR, 0.85], got [%s, %s, %f]", nRates[0].Base, nRates[0].Quote, nRates[0].Rate)
	}
}

func TestWorker_Run_ProviderError(t *testing.T) {
	provider := &mockProvider{
		rates: nil,
		err:   errors.New("provider unavailable"),
	}

	worker := New(provider)

	nRates, err := worker.Run(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if nRates != nil {
		t.Fatalf("expected nil, got %v", nRates)
	}
}

func TestWorker_Run_NormalizationError(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "invalid date",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		err: nil,
	}

	worker := New(provider)
	nRates, err := worker.Run(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if nRates != nil {
		t.Fatalf("expected nil, got %v", nRates)
	}
}
