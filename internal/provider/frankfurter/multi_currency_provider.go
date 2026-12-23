package frankfurter

import (
	"context"
	"fmt"

	"go-ingestor/internal/provider"
)

type MultiCurrencyProvider struct {
	client *Client
}

func NewMultiCurrencyProvider(client *Client) *MultiCurrencyProvider {
	return &MultiCurrencyProvider{
		client: client,
	}
}

func (p *MultiCurrencyProvider) Fetch(ctx context.Context) ([]provider.RawRate, error) {
	currencies, err := p.client.FetchSupportedCurrencies(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch supported currencies: %w", err)
	}

	allRates := make([]provider.RawRate, 0)

	for _, currency := range currencies {
		rates, err := p.client.FetchForBase(ctx, currency.ISOCode)
		if err != nil {
			return nil, fmt.Errorf("fetch rates for %s: %w", currency.ISOCode, err)
		}

		allRates = append(allRates, rates...)
	}

	return allRates, nil
}