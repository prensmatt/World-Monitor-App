package worker

import (
	"context"
	"fmt"

	"go-ingestor/internal/normalizer"
	"go-ingestor/internal/provider"
)

type Worker struct {
	Provider provider.Provider
}

func New(p provider.Provider) *Worker {
	return &Worker{
		Provider: p,
	}
}

func (w *Worker) Run(ctx context.Context) ([]normalizer.NormalizedRate, error) {
	rawRates, err := w.Provider.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch rates: %w", err)
	}

	nRates, err := normalizer.Normalize(rawRates)
	if err != nil {
		return nil, fmt.Errorf("normalize rates: %w", err)
	}

	return nRates, nil
}
