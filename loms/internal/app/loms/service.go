package loms

import (
	"context"
	"route256/loms/internal/domain/model"
	servicepb "route256/loms/pkg/api/loms/v1"
)

var _ servicepb.LomsServer = (*Service)(nil)

//go:generate minimock -i UseCase -o ./mock -s _mock.go
type UseCase interface {
	CreateOrder(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error)
	GetOrder(ctx context.Context, orderID model.OrderID) (model.Order, error)
	SetStatusOrder(ctx context.Context, orderID model.OrderID, orderStatus string) error

	GetAvailableCount(ctx context.Context, sku model.SKU) (uint32, error)
	ReserveItems(ctx context.Context, items model.Order) error
	CancelReservation(ctx context.Context, items model.Order) error
	RemoveReservation(ctx context.Context, items model.Order) error
}

//go:generate minimock -i EventSender -o ./mock -s _mock.go
type EventSender interface {
	SendMessage(key, value string) error
	Close() error
}

type Service struct {
	servicepb.UnimplementedLomsServer
	useCase     UseCase
	eventSender EventSender
}

func NewService(useCase UseCase, eventSender EventSender) *Service {
	return &Service{useCase: useCase, eventSender: eventSender}
}
