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

func (r *ExchangeRateRepository) Save(ctx context.Context, rate model.ExchangeRate) error {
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
			base_currency,
			quote_currency
		)
		DO UPDATE SET
			rate_date = EXCLUDED.rate_date,
			rate = EXCLUDED.rate,
			content_hash = EXCLUDED.content_hash,
			updated_at = NOW()
		WHERE EXCLUDED.rate_date >= exchange_rates.rate_date
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		domainID,
		sourceID,
		normalizeDate(rate.Date),
		rate.BaseCurrency,
		rate.QuoteCurrency,
		rate.Rate,
		generateContentHash(rate),
	)

	if err != nil {
		return fmt.Errorf("failed to save exchange rate: %w", err)
	}

	return nil
}


func (r *ExchangeRateRepository) SaveMany(ctx context.Context, rates []model.ExchangeRate) error {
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

	archiveQuery := `
		INSERT INTO exchange_rates_archive (
			domain_id,
			source_id,
			rate_date,
			base_currency,
			quote_currency,
			rate,
			content_hash,
			updated_at,
			archived_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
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

	currentQuery := `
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
			base_currency,
			quote_currency
		)
		DO UPDATE SET
			rate_date = EXCLUDED.rate_date,
			rate = EXCLUDED.rate,
			content_hash = EXCLUDED.content_hash,
			updated_at = NOW()
		WHERE EXCLUDED.rate_date >= exchange_rates.rate_date
	`

	for _, rate := range rates {
		contentHash := generateContentHash(rate)

		args := []any{
			domainID,
			sourceID,
			normalizeDate(rate.Date),
			rate.BaseCurrency,
			rate.QuoteCurrency,
			rate.Rate,
			contentHash,
		}

		_, err = tx.ExecContext(ctx, archiveQuery, args...)
		if err != nil {
			return fmt.Errorf("failed to archive exchange rate: %w", err)
		}

		_, err = tx.ExecContext(ctx, currentQuery, args...)
		if err != nil {
			return fmt.Errorf("failed to update current exchange rate: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit exchange rates: %w", err)
	}

	return nil
}

func (r *ExchangeRateRepository) GetLatest(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error) {
	query := `
		SELECT
			er.id,
			er.domain_id,
			er.source_id,
			er.rate_date,
			er.base_currency,
			er.quote_currency,
			er.rate,
			er.content_hash,
			er.updated_at
		FROM exchange_rates er
		JOIN domains d ON d.id = er.domain_id
		JOIN sources s ON s.id = er.source_id
		WHERE d.code = $1
		  AND s.code = $2
		  AND er.base_currency = $3
		  AND er.rate_date = (
			  SELECT MAX(er2.rate_date)
			  FROM exchange_rates er2
			  WHERE er2.source_id = er.source_id
			    AND er2.base_currency = er.base_currency
		  )
		ORDER BY er.quote_currency ASC
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		"economy",
		"frankfurter",
		baseCurrency,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve latest exchange rates: %w", err)
	}
	defer rows.Close()

	rates := make([]model.ExchangeRate, 0)

	for rows.Next() {
		var rate model.ExchangeRate

		err := rows.Scan(
			&rate.ID,
			&rate.DomainID,
			&rate.SourceID,
			&rate.Date,
			&rate.BaseCurrency,
			&rate.QuoteCurrency,
			&rate.Rate,
			&rate.ContentHash,
			&rate.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan exchange rate: %w", err)
		}

		rates = append(rates, rate)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate exchange rates: %w", err)
	}

	return rates, nil
}

func (r *ExchangeRateRepository) GetAll(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error) {
	query := `
        SELECT
            id,
            domain_id,
            source_id,
            rate_date,
            base_currency,
            quote_currency,
            rate,
            content_hash,
            updated_at
        FROM exchange_rates
        WHERE base_currency = $1
        ORDER BY rate_date DESC, quote_currency ASC
    `

	rows, err := r.db.QueryContext(ctx, query, baseCurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to query exchange rates: %w", err)
	}
	defer rows.Close()

	rates := make([]model.ExchangeRate, 0)
	for rows.Next() {
		var rate model.ExchangeRate

		err := rows.Scan(
			&rate.ID,
			&rate.DomainID,
			&rate.SourceID,
			&rate.Date,
			&rate.BaseCurrency,
			&rate.QuoteCurrency,
			&rate.Rate,
			&rate.ContentHash,
			&rate.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan exchange rate: %w", err)
		}

		rates = append(rates, rate)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate exchange rates: %w", err)
	}

	return rates, nil
}

func (r *ExchangeRateRepository) GetStats(ctx context.Context) (model.ExchangeRateStats, error) {
	query := `
		SELECT
			COUNT(*),
			COUNT(DISTINCT base_currency),
			COUNT(DISTINCT quote_currency)
		FROM exchange_rates
		WHERE domain_id = (
			SELECT id FROM domains WHERE code = $1
		)
	`

	var stats model.ExchangeRateStats

	err := r.db.QueryRowContext(
		ctx,
		query,
		"economy",
	).Scan(
		&stats.TotalRecords,
		&stats.BaseCurrencies,
		&stats.QuoteCurrencies,
	)

	if err != nil {
		return model.ExchangeRateStats{}, fmt.Errorf(
			"failed to retrieve exchange rate statistics: %w",
			err,
		)
	}

	return stats, nil
}

func (r *ExchangeRateRepository) GetArchived(
	ctx context.Context,
	baseCurrency string,
	quoteCurrency string,
	fromDate string,
	toDate string,
	limit int,
	offset int,
) ([]model.ExchangeRate, int, error) {

	countQuery := `
		SELECT COUNT(*)
		FROM exchange_rates_archive er
		JOIN domains d ON d.id = er.domain_id
		JOIN sources s ON s.id = er.source_id
		WHERE d.code = $1
		  AND s.code = $2
		  AND er.base_currency = $3
		  AND ($4 = '' OR er.quote_currency = $4)
		  AND ($5 = '' OR er.rate_date >= $5::date)
		  AND ($6 = '' OR er.rate_date <= $6::date)
	`

	var totalRecords int

	err := r.db.QueryRowContext(
		ctx,
		countQuery,
		"economy",
		"frankfurter",
		baseCurrency,
		quoteCurrency,
		fromDate,
		toDate,
	).Scan(&totalRecords)

	if err != nil {
		return nil, 0, fmt.Errorf("failed to count archived exchange rates: %w", err)
	}

	query := `
		SELECT
			er.id,
			er.domain_id,
			er.source_id,
			er.rate_date,
			er.base_currency,
			er.quote_currency,
			er.rate,
			er.content_hash,
			er.updated_at
		FROM exchange_rates_archive er
		JOIN domains d ON d.id = er.domain_id
		JOIN sources s ON s.id = er.source_id
		WHERE d.code = $1
		  AND s.code = $2
		  AND er.base_currency = $3
		  AND ($4 = '' OR er.quote_currency = $4)
		  AND ($5 = '' OR er.rate_date >= $5::date)
		  AND ($6 = '' OR er.rate_date <= $6::date)
		ORDER BY er.rate_date DESC, er.quote_currency ASC
		LIMIT $7 OFFSET $8
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		"economy",
		"frankfurter",
		baseCurrency,
		quoteCurrency,
		fromDate,
		toDate,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve archived exchange rates: %w", err)
	}
	defer rows.Close()

	rates := make([]model.ExchangeRate, 0)

	for rows.Next() {
		var rate model.ExchangeRate

		err := rows.Scan(
			&rate.ID,
			&rate.DomainID,
			&rate.SourceID,
			&rate.Date,
			&rate.BaseCurrency,
			&rate.QuoteCurrency,
			&rate.Rate,
			&rate.ContentHash,
			&rate.UpdatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan archived exchange rate: %w", err)
		}

		rates = append(rates, rate)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate archived exchange rates: %w", err)
	}

	return rates, totalRecords, nil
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

func generateContentHash(rate model.ExchangeRate) string {
	date := rate.Date.Format("2006-01-02")

	data := date + "|" +
		rate.BaseCurrency + "|" +
		rate.QuoteCurrency + "|" +
		strconv.FormatFloat(rate.Rate, 'g', -1, 64)

	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:])
}