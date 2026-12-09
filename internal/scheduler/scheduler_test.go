package scheduler

import(
	"testing"
	"time"
	"context"

	"go-ingestor/internal/provider"
	"go-ingestor/internal/worker"
)

type mockProvider struct{
	rates []provider.RawRate
	err error
}

func(m *mockProvider) Fetch(ctx context.Context)([]provider.RawRate, error){
	return m.rates, m.err
}

func TestNew_Success(t *testing.T){
	provider := &mockProvider{
		rates: []provider.RawRate {
			{
				Date: "2026-12-07",
				Base: "USD",
				Quote: "EUR",
				Rate: 0.85,
			},
	},
		err: nil,
	}

	worker := worker.New(provider)

	interval := time.Minute

	scheduler, err := New(worker, interval)
	if err != nil{
		t.Fatalf("expected no errors, got %v", err)
	}
	if scheduler == nil{
		t.Fatal("expected scheduler data, got nil")
	}
}


func TestNew_NilWorker(t *testing.T){
	scheduler, err := New(nil, time.Minute)
	if err == nil{
		t.Fatal("expected error, got nil")
	}
	if scheduler != nil{
		t.Fatalf("expected nil, got %v", scheduler)
	}
}

func TestNew_InvalidInterval(t *testing.T){
	provider := &mockProvider{
		rates: []provider.RawRate {
			{
				Date: "2026-12-07",
				Base: "USD",
				Quote: "EUR",
				Rate: 0.85,
			},
	},
		err: nil,
	}

	worker := worker.New(provider)

	scheduler, err := New(worker, 0)
	if err == nil{
		t.Fatal("expected error, got nil")
	}
	if scheduler != nil{
		t.Fatalf("expected nil, got %v", scheduler)
	}
}
