
package frankfurter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go-ingestor/internal/provider"
)

type Client struct {
	HttpClient *http.Client
	BaseURL    string
}

func NewClient(httpClient *http.Client, baseURL string) *Client {
	return &Client{
		HttpClient: httpClient,
		BaseURL:    baseURL,
	}
}

func (c *Client) fetchRates(ctx context.Context, baseCurrency string) ([]RateResponse, error) {
	url := c.BaseURL + "/rates?base=" + baseCurrency

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Frankfurter API returned status: %s", resp.Status)
	}

	var rates []RateResponse
	if err := json.NewDecoder(resp.Body).Decode(&rates); err != nil {
		return nil, err
	}

	return rates, nil
}

func (c *Client) fetchCurrencies(ctx context.Context) ([]CurrencyResponse, error) {
	url := c.BaseURL + "/currencies"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Frankfurter API returned status: %s", resp.Status)
	}

	var currencies []CurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&currencies); err != nil {
		return nil, err
	}

	return currencies, nil
}

func (c *Client) FetchCurrencies(ctx context.Context) ([]CurrencyResponse, error) {
	return c.fetchCurrencies(ctx)
}

func (c *Client) FetchSupportedCurrencies(ctx context.Context) ([]CurrencyResponse, error) {
	currencies, err := c.FetchCurrencies(ctx)
	if err != nil {
		return nil, err
	}

	supported := make([]CurrencyResponse, 0)

	for _, currency := range currencies {
		if currency.Type == "currency" {
			supported = append(supported, currency)
		}
	}

	return supported, nil
}

func (c *Client) FetchForBase(ctx context.Context, baseCurrency string) ([]provider.RawRate, error) {
	rates, err := c.fetchRates(ctx, baseCurrency)
	if err != nil {
		return nil, err
	}

	rawRates := make([]provider.RawRate, 0, len(rates))

	for _, rate := range rates {
		rawRates = append(rawRates, provider.RawRate{
			Date:  rate.Date,
			Base:  rate.Base,
			Quote: rate.Quote,
			Rate:  rate.Rate,
		})
	}

	return rawRates, nil
}