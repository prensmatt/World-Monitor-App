package config

import (
	"errors"
	"net/url"
	"os"
	"time"
)

type Config struct {
	FrankfurterBaseURL string
	BaseCurrency       string
	IngestInterval     time.Duration
	HTTPTimeout        time.Duration
	EconomyAPIURL      string
}

const (
	FRANKFURTER_BASE_URL string = "https://api.frankfurter.dev/v2"
	BASE_CURRENCY        string = "USD"
	INGEST_INTERVAL      string = "24h"
	HTTP_TIMEOUT         string = "10s"
	ECONOMY_API_URL      string = "http://localhost:8080"
)

func Load() (*Config, error) {
	baseURL := os.Getenv("FRANKFURTER_BASE_URL")
	if baseURL == "" {
		baseURL = FRANKFURTER_BASE_URL
	}
	baseCurrency := os.Getenv("BASE_CURRENCY")
	if baseCurrency == "" {
		baseCurrency = BASE_CURRENCY
	}
	ingestInterval := os.Getenv("INGEST_INTERVAL")
	if ingestInterval == "" {
		ingestInterval = INGEST_INTERVAL
	}
	httpTimeout := os.Getenv("HTTP_TIMEOUT")
	if httpTimeout == "" {
		httpTimeout = HTTP_TIMEOUT
	}

	timeParsedIngestInterval, err := time.ParseDuration(ingestInterval)
	if err != nil {
		return nil, errors.New("could not parse ingest inteval value")
	}
	timeParsedHttpTimeout, err := time.ParseDuration(httpTimeout)
	if err != nil {
		return nil, errors.New("could not parse http timeout value")
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New("could not parse url")
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return nil, errors.New("Frankfurter URL must be an absolute HTTP or HTTPS URL")
	}

	if !validCurrency(baseCurrency) {
		return nil, errors.New("invalid currency code")
	}

	if timeParsedIngestInterval <= 0 {
		return nil, errors.New("invalid ingest interval")
	}
	if timeParsedHttpTimeout <= 0 {
		return nil, errors.New("invalid http timeout")
	}

	cfg := &Config{
		FrankfurterBaseURL: baseURL,
		BaseCurrency:       baseCurrency,
		IngestInterval:     timeParsedIngestInterval,
		HTTPTimeout:        timeParsedHttpTimeout,
	}

	return cfg, nil
}

func validCurrency(code string) bool {
	if len(code) != 3 {
		return false
	}
	for _, char := range code {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}
