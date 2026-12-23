
package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"go-economy/internal/model"
)

type ExchangeRateRepository struct {
	db *sql.DB
}

func NewExchangeRateRepository(db *sql.DB) *ExchangeRateRepository {
	return &ExchangeRateRepository{
		db: db,
	}
}

func (r *ExchangeRateRepository) Save(ctx context.Context,rate model.ExchangeRate) error {
	var domainID int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM domains WHERE code = $1`,
		"economy",
	).Scan(&domainID)

	if err != nil {
		return fmt.Errorf("failed to find economy domain: %w", err)
	}

	var sourceID int

	err = r.db.QueryRowContext(
		ctx,
		`SELECT id FROM sources WHERE code = $1 AND domain_id = $2`,
		"frankfurter",
		domainID,
	).Scan(&sourceID)

	if err != nil {
		return fmt.Errorf("failed to find Frankfurter source: %w", err)
	}

	contentHash := generateContentHash(rate)

	query := `
		INSERT INTO exchange_rates (
			domain_id,
			source_id,
			rate_date,
			base_currency,
			quote_currency,
			rate,
			content_hash,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (
			source_id,
			rate_date,
			base_currency,
			quote_currency
		)
		DO UPDATE SET
			rate = EXCLUDED.rate,
			content_hash = EXCLUDED.content_hash,
			updated_at = NOW()
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		domainID,
		sourceID,
		rate.Date,
		rate.BaseCurrency,
		rate.QuoteCurrency,
		rate.Rate,
		contentHash,
	)

	if err != nil {
		return fmt.Errorf("failed to save exchange rate: %w", err)
	}

	return nil
}

func generateContentHash(rate model.ExchangeRate) string {
	date := rate.Date.Format("2006-01-02")

	data := date + "|" +
		rate.BaseCurrency + "|" +
		rate.QuoteCurrency + "|" +
		strconv.FormatFloat(rate.Rate, 'g', -1, 64)

	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:])
}

func (r *ExchangeRateRepository) SaveMany(ctx context.Context,rates []model.ExchangeRate) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback()

	var domainID int

	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM domains WHERE code = $1`,
		"economy",
	).Scan(&domainID)

	if err != nil {
		return fmt.Errorf("failed to find economy domain: %w", err)
	}

	var sourceID int

	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM sources WHERE code = $1 AND domain_id = $2`,
		"frankfurter",
		domainID,
	).Scan(&sourceID)

	if err != nil {
		return fmt.Errorf("failed to find Frankfurter source: %w", err)
	}

	query := `
		INSERT INTO exchange_rates (
			domain_id,
			source_id,
			rate_date,
			base_currency,
			quote_currency,
			rate,
			content_hash,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (
			source_id,
			rate_date,
			base_currency,
			quote_currency
		)
		DO UPDATE SET
			rate = EXCLUDED.rate,
			content_hash = EXCLUDED.content_hash,
			updated_at = NOW()
	`

	for _, rate := range rates {
		_, err = tx.ExecContext(
			ctx,
			query,
			domainID,
			sourceID,
			rate.Date,
			rate.BaseCurrency,
			rate.QuoteCurrency,
			rate.Rate,
			generateContentHash(rate),
		)

		if err != nil {
			return fmt.Errorf("failed to save exchange rate: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit exchange rates: %w", err)
	}

	return nil
}

func normalizeDate(date time.Time) time.Time {
	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
}
