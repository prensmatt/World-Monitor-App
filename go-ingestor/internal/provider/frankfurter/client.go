package frankfurter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go-ingestor/internal/provider"
)

type Client struct {
	HttpClient   *http.Client
	BaseURL      string
	BaseCurrency string
}

func NewClient(httpClient *http.Client, baseURL string, baseCurrency string) *Client {
	return &Client{
		HttpClient:   httpClient,
		BaseURL:      baseURL,
		BaseCurrency: baseCurrency,
	}
}

func (c *Client) fetchRates(ctx context.Context) ([]RateResponse, error) {
	url := c.BaseURL + "/rates?base=" + c.BaseCurrency //https://api.frankfurter.dev/v2/rates?base=USD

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
	err = json.NewDecoder(resp.Body).Decode(&rates)
	if err != nil {
		return nil, err
	}
	return rates, nil
}


func (c *Client) fetchCurrencies(ctx context.Context) ([]CurrencyResponse, error) {
    url := c.BaseURL + "/currencies"

    req, err := http.NewRequestWithContext(
        ctx,
        http.MethodGet,
        url,
        nil,
    )
    if err != nil {
        return nil, err
    }

    resp, err := c.HttpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf(
            "Frankfurter API returned status: %s",
            resp.Status,
        )
    }

    var currencies []CurrencyResponse

    if err := json.NewDecoder(resp.Body).Decode(&currencies); err != nil {
        return nil, err
    }

    return currencies, nil
}


func (c *Client) Fetch(ctx context.Context) ([]provider.RawRate, error) {
	var rates []RateResponse
	rates, err := c.fetchRates(ctx)
	if err != nil {
		return nil, err
	}
	var rawRates []provider.RawRate
	for _, rate := range rates {
		rawRate := provider.RawRate{
			Date:  rate.Date,
			Base:  rate.Base,
			Quote: rate.Quote,
			Rate:  rate.Rate,
		}
		rawRates = append(rawRates, rawRate)
	}
	return rawRates, nil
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

func (c *Client) FetchCurrencies(ctx context.Context) ([]CurrencyResponse, error) {
    return c.fetchCurrencies(ctx)
}
