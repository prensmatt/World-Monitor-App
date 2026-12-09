package provider

import (
	"context"
)

type RawRate struct {
	Date  string
	Base  string
	Quote string
	Rate  float64
}

type Provider interface {
	Fetch(ctx context.Context) ([]RawRate, error)
}
