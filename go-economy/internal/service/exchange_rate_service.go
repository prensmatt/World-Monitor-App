package service

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"go-economy/internal/model"
)

type ExchangeRateSaver interface {
	SaveMany(ctx context.Context, rates []model.ExchangeRate) error
	GetLatest(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error)
	GetAll(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error)
	GetArchived(ctx context.Context,baseCurrency string,quoteCurrency string,fromDate string,toDate string,limit int,offset int) ([]model.ExchangeRate, int, error)
}

type ExchangeRateService struct {
	repository ExchangeRateSaver
}

func NewExchangeRateService(repo ExchangeRateSaver) *ExchangeRateService {
	return &ExchangeRateService{
		repository: repo,
	}
}

func (s *ExchangeRateService) ProcessRates(ctx context.Context, inputs []model.ExchangeRateInput) error {

	if len(inputs) == 0 {
		return fmt.Errorf("exchange rate list cannot be empty")
	}

	rates := make([]model.ExchangeRate, 0, len(inputs))

	for i, input := range inputs {
		rate, err := convertAndValidate(input)
		if err != nil {
			return fmt.Errorf("invalid exchange rate at index %d: %w", i, err)
		}

		rates = append(rates, rate)
	}

	err := s.repository.SaveMany(ctx, rates)
	if err != nil {
		return fmt.Errorf("failed to save exchange rates: %w", err)
	}

	return nil
}

func convertAndValidate(input model.ExchangeRateInput) (model.ExchangeRate, error) {

	date, err := time.Parse("2006-01-02", input.Date.Format("2006-01-02"))
	if err != nil {
		return model.ExchangeRate{}, fmt.Errorf("invalid date")
	}

	if input.Date.IsZero() {
		return model.ExchangeRate{}, fmt.Errorf("date is required")
	}

	base := strings.ToUpper(strings.TrimSpace(input.Base))
	quote := strings.ToUpper(strings.TrimSpace(input.Quote))

	currencyRegex := regexp.MustCompile(`^[A-Z]{3}$`)

	if !currencyRegex.MatchString(base) {
		return model.ExchangeRate{}, fmt.Errorf("invalid base currency: %s", input.Base)
	}

	if !currencyRegex.MatchString(quote) {
		return model.ExchangeRate{}, fmt.Errorf("invalid quote currency: %s", input.Quote)
	}

	if base == quote {
		return model.ExchangeRate{}, fmt.Errorf("base and quote currencies cannot be the same")
	}

	if math.IsNaN(input.Rate) || math.IsInf(input.Rate, 0) || input.Rate <= 0 {
		return model.ExchangeRate{}, fmt.Errorf("rate must be a positive finite number")
	}

	return model.ExchangeRate{
		Date:          date,
		BaseCurrency:  base,
		QuoteCurrency: quote,
		Rate:          input.Rate,
	}, nil
}

func (s *ExchangeRateService) GetLatestRates(
	ctx context.Context,
	baseCurrency string,
) ([]model.ExchangeRate, error) {

	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))

	if !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(baseCurrency) {
		return nil, fmt.Errorf("invalid base currency")
	}

	rates, err := s.repository.GetLatest(ctx, baseCurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest exchange rates: %w", err)
	}

	return rates, nil
}

func (s *ExchangeRateService) GetAllRates(
	ctx context.Context,
	baseCurrency string,
) ([]model.ExchangeRate, error) {
	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))

	if !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(baseCurrency) {
		return nil, fmt.Errorf("invalid base currency")
	}

	rates, err := s.repository.GetAll(ctx, baseCurrency)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rates: %w", err)
	}

	return rates, nil
}


func (s *ExchangeRateService) GetArchivedRates(ctx context.Context,baseCurrency string,quoteCurrency string,fromDate string,toDate string,page int,limit int) ([]model.ExchangeRate, int, error) {

	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))
	quoteCurrency = strings.ToUpper(strings.TrimSpace(quoteCurrency))

	if !isValidCurrencyCode(baseCurrency) {
		return nil, 0, fmt.Errorf("invalid base currency")
	}

	if quoteCurrency != "" && !isValidCurrencyCode(quoteCurrency) {
		return nil, 0, fmt.Errorf("invalid quote currency")
	}

	if page < 1 {
		return nil, 0, fmt.Errorf("page must be greater than 0")
	}

	if limit < 1 || limit > 100 {
		return nil, 0, fmt.Errorf("limit must be between 1 and 100")
	}

	if fromDate != "" {
		if _, err := time.Parse("2006-01-02", fromDate); err != nil {
			return nil, 0, fmt.Errorf("invalid from date, expected YYYY-MM-DD")
		}
	}

	if toDate != "" {
		if _, err := time.Parse("2006-01-02", toDate); err != nil {
			return nil, 0, fmt.Errorf("invalid to date, expected YYYY-MM-DD")
		}
	}

	if fromDate != "" && toDate != "" && fromDate > toDate {
		return nil, 0, fmt.Errorf("from date cannot be later than to date")
	}

	offset := (page - 1) * limit

	rates, totalRecords, err := s.repository.GetArchived(
		ctx,
		baseCurrency,
		quoteCurrency,
		fromDate,
		toDate,
		limit,
		offset,
	)

	if err != nil {
		return nil, 0, fmt.Errorf("failed to get archived exchange rates: %w", err)
	}

	return rates, totalRecords, nil
}

func isValidCurrencyCode(code string) bool {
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