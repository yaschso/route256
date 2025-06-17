package loms_usecase

import (
	"context"

	"route256/loms/internal/domain/model"
)

func (s *Service) CancelReservation(ctx context.Context, order model.Order) error {
	err := s.stocks.CancelReservation(ctx, order)
	if err != nil {
		return err
	}
	return nil
}
