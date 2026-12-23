
package frankfurter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchForBase_Success(t *testing.T) {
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
			}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	rates, err := client.FetchForBase(context.Background(), "USD")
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

func TestFetchForBase_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	_, err := client.FetchForBase(context.Background(), "USD")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestFetchForBase_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`this is not valid JSON`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	_, err := client.FetchForBase(context.Background(), "USD")
	if err == nil {
		t.Fatal("expected JSON decoding error, got nil")
	}
}

func TestFetchCurrencies_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/currencies" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[
			{
				"iso_code": "USD",
				"iso_numeric": "840",
				"name": "United States Dollar",
				"symbol": "$",
				"type": "currency"
			},
			{
				"iso_code": "BTC",
				"iso_numeric": null,
				"name": "Bitcoin",
				"symbol": "BTC",
				"type": "crypto"
			}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	currencies, err := client.FetchCurrencies(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(currencies) != 2 {
		t.Fatalf("expected 2 currencies, got %d", len(currencies))
	}
	if currencies[0].ISOCode != "USD" {
		t.Errorf("expected USD, got %s", currencies[0].ISOCode)
	}
	if currencies[0].Type != "currency" {
		t.Errorf("expected currency, got %s", currencies[0].Type)
	}
	if currencies[1].Type != "crypto" {
		t.Errorf("expected crypto, got %s", currencies[1].Type)
	}
}

func TestFetchCurrencies_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	_, err := client.FetchCurrencies(context.Background())
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestFetchSupportedCurrencies_FiltersTypes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[
			{"iso_code":"USD","name":"US Dollar","type":"currency"},
			{"iso_code":"BTC","name":"Bitcoin","type":"crypto"},
			{"iso_code":"XAU","name":"Gold","type":"metal"},
			{"iso_code":"EUR","name":"Euro","type":"currency"}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)

	currencies, err := client.FetchSupportedCurrencies(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(currencies) != 2 {
		t.Fatalf("expected 2 currencies, got %d", len(currencies))
	}
	if currencies[0].ISOCode != "USD" {
		t.Errorf("expected USD, got %s", currencies[0].ISOCode)
	}
	if currencies[1].ISOCode != "EUR" {
		t.Errorf("expected EUR, got %s", currencies[1].ISOCode)
	}
}
