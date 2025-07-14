package outbox

import (
	"context"
	"fmt"
	"log"
	order_repository "route256/loms/internal/domain/order/repository"
	"route256/loms/internal/infra/kafka"
	"time"
)

type Dispatcher struct {
	outboxRepo    order_repository.OutboxRepositoryInterface
	kafkaProducer kafka.AsyncProducer
	pollInterval  time.Duration
	batchSize     int
}

func NewDispatcher(
	outboxRepo order_repository.OutboxRepositoryInterface,
	producer kafka.AsyncProducer,
	pollInterval time.Duration,
	batchSize int,
) *Dispatcher {
	return &Dispatcher{
		outboxRepo:    outboxRepo,
		kafkaProducer: producer,
		pollInterval:  pollInterval,
		batchSize:     batchSize,
	}
}

func (d *Dispatcher) processBatch(ctx context.Context) error {
	events, err := d.outboxRepo.GetUnsentEvents(ctx, d.batchSize)
	if err != nil {
		return fmt.Errorf("get unsent events: %w", err)
	}
	if len(events) == 0 {
		return nil
	}

	var ids []int64
	for _, event := range events {
		err := d.kafkaProducer.SendMessage(event.Key, string(event.Payload))
		if err != nil {
			return fmt.Errorf("send to kafka (id=%d): %w", event.ID, err)
		}
		ids = append(ids, event.ID)
	}

	if err := d.outboxRepo.MarkAsSent(ctx, ids); err != nil {
		return fmt.Errorf("mark as sent: %w", err)
	}

	return nil
}

func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(d.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := d.processBatch(ctx); err != nil {
				log.Printf("Outbox dispatch error: %v", err)
			}
		}
	}
}
