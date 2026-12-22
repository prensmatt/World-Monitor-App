package worker

import (
	"context"
	"errors"
	"testing"

	"go-ingestor/internal/provider"
	"go-ingestor/internal/normalizer"
)

type mockProvider struct {
	rates []provider.RawRate
	err   error
}

func (m *mockProvider) Fetch(ctx context.Context) ([]provider.RawRate, error) {
	return m.rates, m.err
}

type mockPublisher struct{
	rates 	[]normalizer.NormalizedRate
	err 		error
	called 	bool
}

func(m *mockPublisher) Publish(ctx context.Context, rates []normalizer.NormalizedRate)error{
	m.called = true
	m.rates = rates
	return m.err
}

func TestWorker_Run_Success(t *testing.T) {
	mockP := &mockProvider{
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
	mockPub := &mockPublisher{}

	worker := New(mockP, mockPub)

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

	if !mockPub.called {
    t.Fatal("expected publisher to be called")
  }
	if len(mockPub.rates) != 1 {
    t.Fatalf("expected publisher to receive one rate, got %d", len(mockPub.rates))
	}
}

func TestWorker_Run_ProviderError(t *testing.T) {
	mockP := &mockProvider{
		rates: nil,
		err:   errors.New("provider unavailable"),
	}

	mockPub := &mockPublisher{}

	worker := New(mockP, mockPub)

	nRates, err := worker.Run(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if nRates != nil {
		t.Fatalf("expected nil, got %v", nRates)
	}
	if mockPub.called {
    t.Fatal("publisher should not be called when provider fails")
	}
}

func TestWorker_Run_NormalizationError(t *testing.T) {
	mockP := &mockProvider{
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

	mockPub := &mockPublisher{}

	worker := New(mockP, mockPub)
	nRates, err := worker.Run(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if nRates != nil {
		t.Fatalf("expected nil, got %v", nRates)
	}

	if mockPub.called {
    t.Fatal("publisher should not be called when normalization fails")
	}
}

func TestWorker_Run_PublisherError(t *testing.T){
	mockP := &mockProvider{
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
	mockPub := &mockPublisher{
		err: errors.New("economy API unavailable"),
	}
	worker := New(mockP, mockPub)
	nRates, err := worker.Run(context.Background())
	if err == nil{
		t.Fatal("expected error, got nil")
	}
	if nRates != nil{
		t.Fatalf("expected nil, got %v", nRates)
	}
	if !mockPub.called {
		t.Fatal("publisher should not be called when publisher fails")
	}
}