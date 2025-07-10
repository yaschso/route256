package events

import (
	"time"
)

type OrderEvent struct {
	OrderID int64     `json:"order_id"`
	Status  string    `json:"status"`
	Moment  time.Time `json:"moment"`
}

func NewOrderEvent(orderID int64, status string) OrderEvent {
	return OrderEvent{
		OrderID: orderID,
		Status:  status,
		Moment:  time.Now().UTC(),
	}
}
