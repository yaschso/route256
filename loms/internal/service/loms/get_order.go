package loms_usecase

import (
	"context"
	"route256/loms/internal/domain/model"
)

func (s *Service) GetOrder(ctx context.Context, id model.OrderID) (model.Order, error) {

	result, err := s.orders.GetOrder(ctx, id)
	if err != nil {
		return model.Order{}, err
	}

	return result, nil
}
