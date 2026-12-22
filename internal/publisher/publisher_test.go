package publisher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-ingestor/internal/normalizer"
)

func TestHTTPPublisher_Publish_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST method, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/exchange-rates" {
			t.Errorf("unexpected Path: %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}

		var receivedRates []normalizer.NormalizedRate

		err := json.NewDecoder(r.Body).Decode(&receivedRates)
		if err != nil {
			t.Errorf("failed to decode request body: %v", err)
		}
		if len(receivedRates) != 1 {
			t.Fatalf("expected 1 rate got %d", len(receivedRates))
		}
		if receivedRates[0].Base != "USD" {
			t.Errorf("expected base USD, got %s", receivedRates[0].Base)
		}
		if receivedRates[0].Quote != "EUR" {
			t.Errorf("expected quote EUR, got %s", receivedRates[0].Quote)
		}
		if receivedRates[0].Rate != 0.85 {
			t.Errorf("expected rate 0.85, got %f", receivedRates[0].Rate)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := server.Client()

	publisher := NewHTTPPublisher(client, server.URL)

	rates := []normalizer.NormalizedRate{
		{
			Date:  time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}

	err := publisher.Publish(context.Background(), rates)
	if err != nil {
		t.Fatalf("expected nil, got error: %v", err)
	}
}

func TestHTTPPublisher_Publish_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := server.Client()
	publisher := NewHTTPPublisher(client, server.URL)

	rates := []normalizer.NormalizedRate{
		{
			Date:  time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}
	err := publisher.Publish(context.Background(), rates)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestHTTPPublisher_Publish_CancelledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := server.Client()
	publisher := NewHTTPPublisher(client, server.URL)

	rates := []normalizer.NormalizedRate{
		{
			Date:  time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			Base:  "USD",
			Quote: "EUR",
			Rate:  0.85,
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := publisher.Publish(ctx, rates)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
