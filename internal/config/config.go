package config

import (
	"time"
	// "strings"
	// "os"
)

const (
	defaultTransportInterval = 60 * time.Second
	defaultHTTPTimeout       = 10 * time.Second
	minTransportInterval     = 10 * time.Second
)

type Config struct {
	TransportURL      string
	TransportInterval time.Duration
	HTTPTimeout       time.Duration
	InternalAPIKey    string
}

func main() {

}

func Load() (Config, error) {
	// cfg := Config{
	// 	TransportURL: strings.TrimSpace(os.Getenv("INGEST_TRANSPORT_URL")),
	// 	TransportInterval: defaultTransportInterval,
	// 	HTTPTimeout: defaultHTTPTimeout,
	// 	InternalAPIKey: strings.TrimSpace(os.Getenv("INTERNAL_API_KEY")),
	// }

	// var errors []string

	// if cfg.TransportURL == "" {
	// 	errors = append(errors, "INGEST_TRANSPORT_URL is required")
	// } else if err := validateURL(cfg.TransportURL); err != nil{
	// 	errors = append(errors, "INGEST_TRANSPORT_URL: %v", err)
	// }

	// if cfg.InternalAPIKey == "" {
	// 	errors = append(errors, "INTERNAL_API_KEY is required")
	// }
	return Config{}, nil

}
