package loms_usecase

import (
	"context"
	"route256/loms/internal/domain/model"
)

func (s *Service) CreateOrder(ctx context.Context, userID int64, items []model.OrderItem) (model.OrderID, error) {

	result, err := s.orders.Create(ctx, userID, items)
	if err != nil {
		return 0, err
	}

	return result, nil
}
