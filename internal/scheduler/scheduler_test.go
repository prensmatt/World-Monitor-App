package scheduler

import (
	"context"
	"testing"
	"time"

	"go-ingestor/internal/provider"
	"go-ingestor/internal/worker"
)

type mockProvider struct {
	rates  []provider.RawRate
	err    error
	calls  int
	called chan struct{}
}

func (m *mockProvider) Fetch(ctx context.Context) ([]provider.RawRate, error) {
	m.calls += 1
	m.called <- struct{}{}
	return m.rates, m.err
}

func TestNew_Success(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		err: nil,
	}

	worker := worker.New(provider)

	interval := time.Minute

	scheduler, err := New(worker, interval)
	if err != nil {
		t.Fatalf("expected no errors, got %v", err)
	}
	if scheduler == nil {
		t.Fatal("expected scheduler data, got nil")
	}
}

func TestNew_NilWorker(t *testing.T) {
	scheduler, err := New(nil, time.Minute)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if scheduler != nil {
		t.Fatalf("expected nil, got %v", scheduler)
	}
}

func TestNew_InvalidInterval(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		err: nil,
	}

	worker := worker.New(provider)

	scheduler, err := New(worker, 0)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if scheduler != nil {
		t.Fatalf("expected nil, got %v", scheduler)
	}
}

func TestStart_ImmediateRun(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		called: make(chan struct{}, 1),
	}

	worker := worker.New(provider)

	scheduler, err := New(worker, time.Hour)
	if err != nil {
		t.Fatalf("expected no errors, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})

	go func() {
		defer close(done)
		scheduler.Start(ctx)
	}()

	select {
	case <-provider.called:
	case <-time.After(time.Second):
		t.Fatal("worker was not called immediately")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop")
	}
}

func TestStart_RepeatedRun(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		called: make(chan struct{}, 1),
	}

	worker := worker.New(provider)
	interval := 100 * time.Millisecond

	scheduler, err := New(worker, interval)
	if err != nil {
		t.Fatalf("expected no errors, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		defer close(done)
		scheduler.Start(ctx)
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-provider.called:
		case <-time.After(time.Second):
			cancel()
			t.Fatal("worker was not called")
		}
	}
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop")
	}
}

func TestStart_AlreadyCancelled(t *testing.T) {
	provider := &mockProvider{
		rates: []provider.RawRate{
			{
				Date:  "2026-12-07",
				Base:  "USD",
				Quote: "EUR",
				Rate:  0.85,
			},
		},
		called: make(chan struct{}, 1),
	}

	worker := worker.New(provider)

	scheduler, err := New(worker, time.Minute)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	scheduler.Start(ctx)
	select {
	case <-provider.called:
		t.Fatal("provider should not be called when context is already cancelled")
	default:
	}
}
