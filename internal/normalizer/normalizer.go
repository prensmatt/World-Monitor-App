package normalizer

import (
	"fmt"
	"math"
	"time"

	"go-ingestor/internal/provider"
)

type NormalizedRate struct {
	Date  time.Time
	Base  string
	Quote string
	Rate  float64
}

func Normalize(rawRates []provider.RawRate) ([]NormalizedRate, error) {
	var normalizedRates []NormalizedRate

	for _, rate := range rawRates {
		nDate, err := time.Parse("2006-01-02", rate.Date)
		if err != nil {
			return nil, fmt.Errorf("invalid date %q: %w", rate.Date, err)
		}
		if !validCurrency(rate.Base) || !validCurrency(rate.Quote) {
			return nil, fmt.Errorf("invalid base or quote values: %s, %s", rate.Base, rate.Quote)
		}
		if rate.Base == rate.Quote {
			return nil, fmt.Errorf("base and quote cannot be identical: %s, %s", rate.Base, rate.Quote)
		}
		if rate.Rate <= 0 || math.IsNaN(rate.Rate) || math.IsInf(rate.Rate, 0) {
			return nil, fmt.Errorf("invalid exchange rate: %f", rate.Rate)
		}
		normalizedRate := NormalizedRate{
			Date:  nDate,
			Base:  rate.Base,
			Quote: rate.Quote,
			Rate:  rate.Rate,
		}
		normalizedRates = append(normalizedRates, normalizedRate)
	}
	return normalizedRates, nil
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
