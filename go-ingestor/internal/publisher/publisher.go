
package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go-ingestor/internal/normalizer"
)

type Publisher interface {
	Publish(ctx context.Context, rates []normalizer.NormalizedRate) error
}

type HTTPPublisher struct {
	httpClient *http.Client
	baseURL    string
}

func NewHTTPPublisher(httpClient *http.Client, baseURL string) *HTTPPublisher {
	return &HTTPPublisher{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
	}
}

func (p *HTTPPublisher) Publish(ctx context.Context, rates []normalizer.NormalizedRate) error {
	jsonRates, err := json.Marshal(rates)
	if err != nil {
		return fmt.Errorf("marshal exchange rates: %w", err)
	}

	endpoint := p.baseURL + "/api/v1/exchange-rates"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(jsonRates),
	)
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send exchange rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if readErr != nil {
			return fmt.Errorf(
				"Economy API returned unsuccessful status: %s (could not read response body: %w)",
				resp.Status,
				readErr,
			)
		}

		return fmt.Errorf(
			"Economy API returned unsuccessful status: %s, response: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	return nil
}
