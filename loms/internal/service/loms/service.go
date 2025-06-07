package loms_usecase

import (
	"context"
	"route256/loms/internal/domain/model"
)

type OrderRepository interface {
	Create(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error)
	GetOrder(ctx context.Context, orderID model.OrderID) (model.Order, error)
	SetStatusOrder(ctx context.Context, orderID model.OrderID, orderStatus string) error
}

type StocksRepository interface {
	GetAvailableCount(ctx context.Context, sku model.SKU) (uint32, error)
	ReserveItems(ctx context.Context, items model.Order) error
	CancelReservation(ctx context.Context, items model.Order) error
	RemoveReservation(ctx context.Context, items model.Order) error
}
type Service struct {
	orders OrderRepository
	stocks StocksRepository
}

func NewService(
	orderRepo OrderRepository,
	stockRepo StocksRepository,
) *Service {
	return &Service{
		orders: orderRepo,
		stocks: stockRepo,
	}
}
