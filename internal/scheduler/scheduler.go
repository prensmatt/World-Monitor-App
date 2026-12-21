package scheduler

import (
	"context"
	"errors"
	"log"
	"time"

	"go-ingestor/internal/worker"
)

type Scheduler struct {
	worker   *worker.Worker
	interval time.Duration
}

func New(worker *worker.Worker, interval time.Duration) (*Scheduler, error) {
	if worker == nil {
		return nil, errors.New("worker cannot be nil")
	}
	if interval <= 0 {
		return nil, errors.New("interval cannot be less or equal to 0")
	}

	return &Scheduler{
		worker:   worker,
		interval: interval,
	}, nil
}

func (s *Scheduler) Start(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	nRates, err := s.worker.Run(ctx)
	if err != nil {
		log.Printf("error happened during worker run, %v", err)
	} else {
		log.Printf("Successfully ingested %d exchange rates", len(nRates))
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			nRates, err := s.worker.Run(ctx)
			if err != nil {
				log.Printf("error happened during worker run, %v", err)
			} else {
				log.Printf("Successfully ingested %d exchange rates", len(nRates))
			}
		}
	}
}
