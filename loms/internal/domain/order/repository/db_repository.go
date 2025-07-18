package order_repository

import (
	"context"
	"encoding/json"
	"fmt"
	"route256/loms/internal/domain/events"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/infra/postgres"

	"github.com/jackc/pgx/v5"
)

type PGXOrderRepository struct {
	write      *postgres.InstrumentedPool
	read       *postgres.InstrumentedPool
	outboxRepo OutboxRepositoryInterface
	orderTopic string
}

func NewPgxOrderRepository(write, read *postgres.InstrumentedPool, outbox OutboxRepositoryInterface, topic string) *PGXOrderRepository {
	return &PGXOrderRepository{
		write:      write,
		read:       read,
		outboxRepo: outbox,
		orderTopic: topic,
	}
}

func (r *PGXOrderRepository) Create(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error) {
	tx, err := r.write.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer postgres.RollbackTx(ctx, tx)

	var orderID model.OrderID
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, status_id) 
         VALUES ($1, (SELECT id FROM order_statuses WHERE code = 'new'))
         RETURNING id`,
		userID,
	).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}

	for _, item := range items {
		_, err = tx.Exec(ctx,
			`INSERT INTO order_items (order_id, sku, item_count)
             VALUES ($1, $2, $3)`,
			orderID, item.Sku, item.Count,
		)
		if err != nil {
			return 0, fmt.Errorf("insert order item: %w", err)
		}
	}

	event := events.NewOrderEvent(int64(orderID), "new")
	payload, _ := json.Marshal(event)

	if err = r.outboxRepo.AddEvent(ctx, tx, r.orderTopic, fmt.Sprintf("%d", orderID), payload); err != nil {
		return orderID, err
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	return orderID, nil
}

func (r *PGXOrderRepository) GetByID(ctx context.Context, orderID model.OrderID) (*model.Order, error) {
	order := &model.Order{ID: orderID}

	err := r.read.QueryRow(ctx,
		`SELECT o.user_id, os.response_code AS status
		FROM orders o
		JOIN order_statuses os ON o.status_id = os.id
		WHERE o.id = $1`,
		orderID,
	).Scan(&order.UserID, &order.Status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("order with id %d not found", orderID)
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	rows, err := r.read.Query(ctx,
		`SELECT sku, item_count 
		FROM order_items 
		WHERE order_id = $1`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.Sku, &item.Count); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	return order, nil
}

func (r *PGXOrderRepository) SetStatus(ctx context.Context, orderID model.OrderID, statusCode string) error {
	tx, err := r.write.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer postgres.RollbackTx(ctx, tx)

	res, err := tx.Exec(ctx,
		`UPDATE orders
         SET status_id = (SELECT id FROM order_statuses WHERE code = $1),
             updated_at = NOW()
         WHERE id = $2`,
		statusCode, orderID,
	)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	if rowsAffected := res.RowsAffected(); rowsAffected == 0 {
		return fmt.Errorf("order with id %d not found", orderID)
	}

	event := events.NewOrderEvent(int64(orderID), statusCode)
	payload, _ := json.Marshal(event)

	if err := r.outboxRepo.AddEvent(ctx, tx, r.orderTopic, fmt.Sprintf("%d", orderID), payload); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PGXOrderRepository) CreateOrder(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error) {
	return r.Create(ctx, userID, items)
}

func (r *PGXOrderRepository) GetOrder(ctx context.Context, id model.OrderID) (model.Order, error) {
	order, err := r.GetByID(ctx, id)
	if err != nil {
		return model.Order{}, err
	}
	return *order, nil
}

func (r *PGXOrderRepository) SetStatusOrder(ctx context.Context, id model.OrderID, status string) error {
	return r.SetStatus(ctx, id, status)
}
