package frankfurter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rates" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("base") != "USD" {
			t.Errorf("expected base USD")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		w.Write([]byte(`[
		{
			"date": "2026-12-07",
			"base": "USD",
			"quote": "EUR",
			"rate": 0.85
		}]`))
	},
	))

	defer server.Close()

	client := NewClient(server.Client(), server.URL, "USD")

	rates, err := client.Fetch(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rates) != 1 {
		t.Fatalf("expected 1 rate, got %d", len(rates))
	}
	if rates[0].Base != "USD" {
		t.Errorf("expected USD, got %s", rates[0].Base)
	}
	if rates[0].Quote != "EUR" {
		t.Errorf("expected EUR, got %s", rates[0].Quote)
	}
}

func TestFetch_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	},
	))
	defer server.Close()

	client := NewClient(server.Client(), server.URL, "USD")
	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestFetch_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`this is not valid JSON`))
	},
	))
	defer server.Close()

	client := NewClient(server.Client(), server.URL, "USD")
	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected JSON decoding error, got nil")
	}
}
