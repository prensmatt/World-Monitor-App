package worker

import (
	"context"
	"fmt"

	"go-ingestor/internal/normalizer"
	"go-ingestor/internal/provider"
	"go-ingestor/internal/publisher"
)

type Worker struct {
	provider  provider.Provider
	publisher publisher.Publisher
}

func New(p provider.Provider, pub publisher.Publisher) *Worker {
	return &Worker{
		provider:  p,
		publisher: pub,
	}
}

func (w *Worker) Run(ctx context.Context) ([]normalizer.NormalizedRate, error) {
	rawRates, err := w.provider.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch rates: %w", err)
	}

	nRates, err := normalizer.Normalize(rawRates)
	if err != nil {
		return nil, fmt.Errorf("normalize rates: %w", err)
	}

	err = w.publisher.Publish(ctx, nRates)
	if err != nil {
		return nil, fmt.Errorf("publish rates: %w", err)
	}

	return nRates, nil
}
