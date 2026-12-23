
package repository_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"go-economy/internal/config"
	"go-economy/internal/database"
	"go-economy/internal/model"
	"go-economy/internal/repository"
)

func setupRepositoryTest(t *testing.T) (*sql.DB, *repository.ExchangeRateRepository, int) {
	t.Helper()

	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     5435,
		DBUser:     "postgres",
		DBPassword: "secret123",
		DBName:     "economy",
		DBSSLMode:  "disable",
	}

	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	var domainID int
	err = db.QueryRow(
		`SELECT id FROM domains WHERE code = $1`,
		"economy",
	).Scan(&domainID)
	if err != nil {
		db.Close()
		t.Fatalf("failed to find economy domain: %v", err)
	}

	var sourceID int
	err = db.QueryRow(
		`SELECT id FROM sources WHERE code = $1 AND domain_id = $2`,
		"frankfurter",
		domainID,
	).Scan(&sourceID)
	if err != nil {
		db.Close()
		t.Fatalf("failed to find Frankfurter source: %v", err)
	}

	repo := repository.NewExchangeRateRepository(db)

	return db, repo, sourceID
}

func cleanupRates(t *testing.T, db *sql.DB, sourceID int, date time.Time) {
	t.Helper()

	_, err := db.Exec(
		`DELETE FROM exchange_rates WHERE source_id = $1 AND rate_date = $2`,
		sourceID,
		date,
	)
	if err != nil {
		t.Errorf("failed to clean up test rates: %v", err)
	}
}

func TestSaveMany_InsertAndUpsert(t *testing.T) {
	db, repo, sourceID := setupRepositoryTest(t)
	defer db.Close()

	ctx := context.Background()
	testDate := time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC)

	cleanupRates(t, db, sourceID, testDate)
	defer cleanupRates(t, db, sourceID, testDate)

	rates := []model.ExchangeRate{
		{
			Date:          testDate,
			BaseCurrency:  "USD",
			QuoteCurrency: "EUR",
			Rate:          0.85,
		},
		{
			Date:          testDate,
			BaseCurrency:  "USD",
			QuoteCurrency: "GBP",
			Rate:          0.75,
		},
	}

	err := repo.SaveMany(ctx, rates)
	if err != nil {
		t.Fatalf("failed to insert exchange rates: %v", err)
	}

	var count int

	err = db.QueryRow(
		`SELECT COUNT(*) FROM exchange_rates
		 WHERE source_id = $1 AND rate_date = $2`,
		sourceID,
		testDate,
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count exchange rates: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected 2 records, got %d", count)
	}

	updatedRates := []model.ExchangeRate{
		{
			Date:          testDate,
			BaseCurrency:  "USD",
			QuoteCurrency: "EUR",
			Rate:          0.90,
		},
	}

	err = repo.SaveMany(ctx, updatedRates)
	if err != nil {
		t.Fatalf("failed to update exchange rate: %v", err)
	}

	var updatedRate float64

	err = db.QueryRow(
		`SELECT rate FROM exchange_rates
		 WHERE source_id = $1
		 AND rate_date = $2
		 AND base_currency = $3
		 AND quote_currency = $4`,
		sourceID,
		testDate,
		"USD",
		"EUR",
	).Scan(&updatedRate)

	if err != nil {
		t.Fatalf("failed to retrieve updated rate: %v", err)
	}

	if updatedRate != 0.90 {
		t.Errorf("expected rate 0.90, got %f", updatedRate)
	}

	err = db.QueryRow(
		`SELECT COUNT(*) FROM exchange_rates
		 WHERE source_id = $1 AND rate_date = $2`,
		sourceID,
		testDate,
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count updated records: %v", err)
	}

	if count != 2 {
		t.Errorf("expected 2 records after upsert, got %d", count)
	}
}

func TestSaveMany_RollbackOnError(t *testing.T) {
	db, repo, sourceID := setupRepositoryTest(t)
	defer db.Close()

	ctx := context.Background()
	testDate := time.Date(2020, 2, 15, 0, 0, 0, 0, time.UTC)

	cleanupRates(t, db, sourceID, testDate)
	defer cleanupRates(t, db, sourceID, testDate)

	rates := []model.ExchangeRate{
		{
			Date:          testDate,
			BaseCurrency:  "USD",
			QuoteCurrency: "EUR",
			Rate:          0.85,
		},
		{
			Date:          testDate,
			BaseCurrency:  "USD",
			QuoteCurrency: "GBP",
			Rate:          -1.0, 
		},
	}

	err := repo.SaveMany(ctx, rates)
	if err == nil {
		t.Fatal("expected an error for a negative exchange rate")
	}

	var count int

	err = db.QueryRow(
		`SELECT COUNT(*) FROM exchange_rates
		 WHERE source_id = $1 AND rate_date = $2`,
		sourceID,
		testDate,
	).Scan(&count)

	if err != nil {
		t.Fatalf("failed to count exchange rates: %v", err)
	}

	if count != 0 {
		t.Errorf("expected 0 records after rollback, got %d", count)
	}
}
