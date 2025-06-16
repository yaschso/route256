package loms

import (
	"context"
	"route256/loms/internal/domain/model"
	"sort"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	servicepb "route256/loms/pkg/api/loms/v1"
)

func (s *Service) OrderInfo(ctx context.Context, req *servicepb.OrderInfoRequest) (*servicepb.OrderInfoResponse, error) {

	if req.OrderId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "wrong order_id")
	}

	order, err := s.useCase.GetOrder(ctx, model.OrderID(req.OrderId))
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	sort.Slice(order.Items, func(i, j int) bool {
		return order.Items[i].Sku < order.Items[j].Sku
	})

	grpcItems := make([]*servicepb.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		grpcItems = append(grpcItems, &servicepb.OrderItem{
			Sku:   item.Sku,
			Count: item.Count,
		})
	}

	return &servicepb.OrderInfoResponse{
		Status: order.Status,
		UserId: int64(order.UserID),
		Items:  grpcItems,
	}, nil
}
