package order_repository

import (
	"context"
	"fmt"
	"route256/loms/internal/domain/events"
	"route256/loms/internal/infra/postgres"

	"github.com/jackc/pgx/v5"
)

//go:generate minimock -i OutboxRepositoryInterface -o ./mock -s _mock.go
type OutboxRepositoryInterface interface {
	AddEvent(ctx context.Context, tx pgx.Tx, topic, key string, payload []byte) error
	GetUnsentEvents(ctx context.Context, limit int) ([]events.OutboxEvent, error)
	MarkAsSent(ctx context.Context, ids []int64) error
}

type OutboxRepository struct {
	pool *postgres.InstrumentedPool
}

func NewOutboxRepository(pool *postgres.InstrumentedPool) OutboxRepositoryInterface {
	return &OutboxRepository{pool: pool}
}

func (r *OutboxRepository) AddEvent(ctx context.Context, tx pgx.Tx, topic, key string, payload []byte) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO outbox (topic, key, payload)
         VALUES ($1, $2, $3)`,
		topic,
		key,
		payload,
	)
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}

func (r *OutboxRepository) GetUnsentEvents(ctx context.Context, limit int) ([]events.OutboxEvent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, created_at, sent_at, status, topic, key, payload
         FROM outbox
         WHERE status = 'new'
         ORDER BY id
         LIMIT $1
         FOR UPDATE SKIP LOCKED`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query outbox: %w", err)
	}
	defer rows.Close()

	var eventsArr []events.OutboxEvent
	for rows.Next() {
		var e events.OutboxEvent
		if err := rows.Scan(
			&e.ID,
			&e.CreatedAt,
			&e.SentAt,
			&e.Status,
			&e.Topic,
			&e.Key,
			&e.Payload,
		); err != nil {
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		eventsArr = append(eventsArr, e)
	}
	return eventsArr, nil
}

func (r *OutboxRepository) MarkAsSent(ctx context.Context, ids []int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox 
         SET status = 'sent', sent_at = NOW() 
         WHERE id = ANY($1)`,
		ids,
	)
	return err
}
