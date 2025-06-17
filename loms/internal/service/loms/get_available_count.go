package loms_usecase

import (
	"context"

	"route256/loms/internal/domain/model"
)

func (s *Service) GetAvailableCount(ctx context.Context, sku model.SKU) (uint32, error) {
	available, err := s.stocks.GetAvailableCount(ctx, sku)
	if err != nil {
		return 0, err
	}

	return available, nil
}
