
package config

import (
	"errors"
	"net/url"
	"os"
	"time"
)

type Config struct {
	FrankfurterBaseURL string
	IngestInterval     time.Duration
	HTTPTimeout        time.Duration
	EconomyAPIURL      string
}

const (
	FRANKFURTER_BASE_URL string = "https://api.frankfurter.dev/v2"
	INGEST_INTERVAL      string = "24h"
	HTTP_TIMEOUT         string = "120s"
	ECONOMY_API_URL      string = "http://localhost:8085"
)

func Load() (*Config, error) {
	baseURL := getEnv("FRANKFURTER_BASE_URL", FRANKFURTER_BASE_URL)
	ingestInterval := getEnv("INGEST_INTERVAL", INGEST_INTERVAL)
	httpTimeout := getEnv("HTTP_TIMEOUT", HTTP_TIMEOUT)
	economyAPIURL := getEnv("ECONOMY_API_URL", ECONOMY_API_URL)

	timeParsedIngestInterval, err := time.ParseDuration(ingestInterval)
	if err != nil {
		return nil, errors.New("could not parse ingest interval value")
	}

	timeParsedHTTPTimeout, err := time.ParseDuration(httpTimeout)
	if err != nil {
		return nil, errors.New("could not parse HTTP timeout value")
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New("could not parse Frankfurter URL")
	}

	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return nil, errors.New("Frankfurter URL must be an absolute HTTP or HTTPS URL")
	}

	parsedEconomyURL, err := url.Parse(economyAPIURL)
	if err != nil {
		return nil, errors.New("could not parse Economy API URL")
	}

	if (parsedEconomyURL.Scheme != "http" && parsedEconomyURL.Scheme != "https") || parsedEconomyURL.Host == "" {
		return nil, errors.New("Economy API URL must be an absolute HTTP or HTTPS URL")
	}

	if timeParsedIngestInterval <= 0 {
		return nil, errors.New("invalid ingest interval")
	}

	if timeParsedHTTPTimeout <= 0 {
		return nil, errors.New("invalid HTTP timeout")
	}

	cfg := &Config{
		FrankfurterBaseURL: baseURL,
		IngestInterval:     timeParsedIngestInterval,
		HTTPTimeout:        timeParsedHTTPTimeout,
		EconomyAPIURL:      economyAPIURL,
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
