package loms

import (
	"context"
	"route256/loms/internal/domain/model"

	servicepb "route256/loms/pkg/api/loms/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) StocksInfo(ctx context.Context, req *servicepb.StocksInfoRequest) (*servicepb.StocksInfoResponse, error) {
	count, err := s.useCase.GetAvailableCount(ctx, model.SKU(req.Sku))
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &servicepb.StocksInfoResponse{Count: count}, nil
}
