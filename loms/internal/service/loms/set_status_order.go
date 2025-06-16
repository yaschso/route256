package loms_usecase

import (
	"context"
	"route256/loms/internal/domain/model"
)

func (s *Service) SetStatusOrder(ctx context.Context, orderID model.OrderID, orderStatus string) error {
	err := s.orders.SetStatusOrder(ctx, orderID, orderStatus)
	if err != nil {
		return err
	}

	return nil
}
