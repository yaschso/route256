package model

type OrderStatus string

const (
	OrderStatusNew       OrderStatus = "new"
	OrderStatusAwaiting  OrderStatus = "awaiting_payment"
	OrderStatusFailed    OrderStatus = "failed"
	OrderStatusPayed     OrderStatus = "payed"
	OrderStatusCancelled OrderStatus = "cancelled"
)
