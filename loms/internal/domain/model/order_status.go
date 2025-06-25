package model

type OrderStatus string

const (
	OrderStatusNew       OrderStatus = "new"
	OrderStatusAwaiting  OrderStatus = "awaiting payment"
	OrderStatusFailed    OrderStatus = "failed"
	OrderStatusPayed     OrderStatus = "payed"
	OrderStatusCancelled OrderStatus = "cancelled"
)
