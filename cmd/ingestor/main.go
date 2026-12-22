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

	log.Printf("Base URL: %s, Base Currency: %s, Ingest Interval: %s, HTTP Timeout: %v, EconomyAPIURL: %s", cfg.FrankfurterBaseURL, cfg.BaseCurrency, cfg.IngestInterval, cfg.HTTPTimeout, cfg.EconomyAPIURL)

	httpClient := &http.Client{
		Timeout: cfg.HTTPTimeout,
	}
	client := frankfurter.NewClient(httpClient, cfg.FrankfurterBaseURL, cfg.BaseCurrency)

	httpPublisher := publisher.NewHTTPPublisher(httpClient, cfg.EconomyAPIURL)

	ingestionWorker := worker.New(client, httpPublisher)

	ingestionScheduler, err := scheduler.New(ingestionWorker, cfg.IngestInterval)
	if err != nil {
		log.Fatalf("failed to create Ingestion Scheduler, error: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	ingestionScheduler.Start(ctx)
}
