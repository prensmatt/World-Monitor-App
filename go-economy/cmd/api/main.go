
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-economy/internal/config"
	"go-economy/internal/database"
	"go-economy/internal/handler"
	"go-economy/internal/repository"
	"go-economy/internal/service"

	"github.com/rs/cors"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	exchangeRateRepo := repository.NewExchangeRateRepository(db)
	exchangeRateService := service.NewExchangeRateService(exchangeRateRepo)
	exchangeRateHandler := handler.NewExchangeRateHandler(
		exchangeRateService,
		exchangeRateService,
	)

	mux := http.NewServeMux()

	// Latest exchange rates
	mux.HandleFunc(
		"/api/v1/exchange-rates/latest",
		exchangeRateHandler.GetLatestExchangeRates,
	)

	// Archived exchange rates
	mux.HandleFunc("/api/v1/exchange-rates/archive", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		exchangeRateHandler.GetArchivedExchangeRates(w, r)
	})

	// Create and retrieve current exchange rates
	mux.HandleFunc("/api/v1/exchange-rates", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			exchangeRateHandler.CreateExchangeRates(w, r)

		case http.MethodGet:
			exchangeRateHandler.GetAllExchangeRates(w, r)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	server := &http.Server{
		Addr: ":" + cfg.ServerPort,
		Handler: cors.New(cors.Options{
			AllowedOrigins: []string{
				"http://localhost:5500",
				"http://127.0.0.1:5500",
			},
			AllowedMethods: []string{
				"GET",
				"POST",
				"OPTIONS",
			},
			AllowedHeaders: []string{
				"Content-Type",
			},
		}).Handler(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		log.Printf("Economy API listening on port %s", cfg.ServerPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down Economy API...")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
