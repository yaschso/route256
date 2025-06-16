package model

type UserID int64
type OrderID int64
type Order struct {
	ID     OrderID
	UserID UserID
	Items  []OrderItem
	Status string
}
