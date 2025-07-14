package events

import (
	"time"
)

type OrderEvent struct {
	OrderID int64     `json:"order_id"`
	Status  string    `json:"status"`
	Moment  time.Time `json:"moment"`
}

type OutboxEvent struct {
	ID        int64      `db:"id"`
	CreatedAt time.Time  `db:"created_at"`
	SentAt    *time.Time `db:"sent_at"`
	Status    string     `db:"status"`
	Topic     string     `db:"topic"`
	Key       string     `db:"key"`
	Payload   []byte     `db:"payload"`
}

func NewOrderEvent(orderID int64, status string) OrderEvent {
	return OrderEvent{
		OrderID: orderID,
		Status:  status,
		Moment:  time.Now().UTC(),
	}
}
