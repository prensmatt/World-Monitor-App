
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go-ingestor/internal/config"
	"go-ingestor/internal/provider/frankfurter"
	"go-ingestor/internal/publisher"
	"go-ingestor/internal/scheduler"
	"go-ingestor/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	log.Printf(
		"Frankfurter URL: %s, Ingest Interval: %s, HTTP Timeout: %v, Economy API URL: %s",
		cfg.FrankfurterBaseURL,
		cfg.IngestInterval,
		cfg.HTTPTimeout,
		cfg.EconomyAPIURL,
	)

	httpClient := &http.Client{
		Timeout: cfg.HTTPTimeout,
	}

	client := frankfurter.NewClient(
		httpClient,
		cfg.FrankfurterBaseURL,
	)

	multiCurrencyProvider := frankfurter.NewMultiCurrencyProvider(client)

	httpPublisher := publisher.NewHTTPPublisher(
		httpClient,
		cfg.EconomyAPIURL,
	)

	ingestionWorker := worker.New(
		multiCurrencyProvider,
		httpPublisher,
	)

	ingestionScheduler, err := scheduler.New(
		ingestionWorker,
		cfg.IngestInterval,
	)
	if err != nil {
		log.Fatalf("failed to create ingestion scheduler: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	ingestionScheduler.Start(ctx)
}
