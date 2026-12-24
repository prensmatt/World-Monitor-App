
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
		// Skip unsupported currency codes.
		if !validCurrency(rate.Base) || !validCurrency(rate.Quote) {
			continue
		}

		// Skip identical currencies.
		if rate.Base == rate.Quote {
			continue
		}

		// Parse date.
		nDate, err := time.Parse("2006-01-02", rate.Date)
		if err != nil {
			return nil, fmt.Errorf("invalid date %q: %w", rate.Date, err)
		}

		// Validate original rate.
		if rate.Rate <= 0 || math.IsNaN(rate.Rate) || math.IsInf(rate.Rate, 0) {
			return nil, fmt.Errorf("invalid exchange rate: %f", rate.Rate)
		}

		// Original exchange rate.
		normalizedRate := NormalizedRate{
			Date:  nDate,
			Base:  rate.Base,
			Quote: rate.Quote,
			Rate:  rate.Rate,
		}

		normalizedRates = append(normalizedRates, normalizedRate)

		// Calculate inverse exchange rate.
		inverseRate := 1 / rate.Rate

		if inverseRate <= 0 || math.IsNaN(inverseRate) || math.IsInf(inverseRate, 0) {
			return nil, fmt.Errorf(
				"invalid inverse exchange rate for %s/%s",
				rate.Base,
				rate.Quote,
			)
		}

		inverseNormalizedRate := NormalizedRate{
			Date:  nDate,
			Base:  rate.Quote,
			Quote: rate.Base,
			Rate:  inverseRate,
		}

		normalizedRates = append(normalizedRates, inverseNormalizedRate)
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
