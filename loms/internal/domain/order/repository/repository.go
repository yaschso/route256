package order_repository

import (
	"context"
	"fmt"
	"route256/loms/internal/domain/model"
	"sync"
)

type OrderRepository struct {
	mx     sync.RWMutex
	orders []*model.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

func (r *OrderRepository) Create(_ context.Context, userID int64, items []model.OrderItem) (model.OrderID, error) {
	r.mx.Lock()
	defer r.mx.Unlock()

	order := &model.Order{UserID: model.UserID(userID), Items: items}
	order.Status = string(model.OrderStatusNew)
	order.ID = model.OrderID(len(r.orders) + 1)

	r.orders = append(r.orders, order)

	return order.ID, nil
}

func (r *OrderRepository) GetByID(_ context.Context, orderid model.OrderID) (*model.Order, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()
	if int(orderid-1) >= len(r.orders) {
		return nil, fmt.Errorf("order with id %d not found", orderid)
	}
	return r.orders[orderid-1], nil
}

func (r *OrderRepository) SetStatus(_ context.Context, orderid model.OrderID, status string) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	if int(orderid-1) >= len(r.orders) {
		return fmt.Errorf("order with id %d not found", orderid)
	}
	r.orders[orderid-1].Status = status

	return nil
}

func (r *OrderRepository) CreateOrder(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error) {
	return r.Create(ctx, userID, items)
}

func (r *OrderRepository) GetOrder(ctx context.Context, id model.OrderID) (model.Order, error) {
	order, err := r.GetByID(ctx, id)
	if err != nil {
		return model.Order{}, err
	}
	return *order, nil
}

func (r *OrderRepository) SetStatusOrder(ctx context.Context, id model.OrderID, status string) error {
	return r.SetStatus(ctx, id, status)
}
