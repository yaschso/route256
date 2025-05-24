package model

type UserID uint64
type Cart struct {
	UserID     UserID
	Items      []CartItem
	TotalPrice uint32
}
