package loms

import (
	"context"
	"route256/loms/internal/domain/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	servicepb "route256/loms/pkg/api/loms/v1"
)

func (s *Service) OrderCreate(ctx context.Context, req *servicepb.OrderCreateRequest) (*servicepb.OrderCreateResponse, error) {

	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "wrong user id")
	}
	if len(req.Items) == 0 {
		return nil, status.Error(codes.InvalidArgument, "empty items")
	}

	domainItems := make([]model.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Sku <= 0 || item.Count <= 0 {
			return nil, status.Error(codes.InvalidArgument, "wrong sku or count")
		}
		available, err := s.useCase.GetAvailableCount(ctx, model.SKU(item.Sku))
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		if available < item.Count {
			return nil, status.Error(codes.FailedPrecondition, "stock less than item.Count")
		}
		domainItems = append(domainItems, model.OrderItem{
			Sku:   item.Sku,
			Count: item.Count,
		})
	}

	orderID, err := s.useCase.CreateOrder(ctx, req.UserId, domainItems)
	if err != nil {
		return nil, err
	}

	order, err := s.useCase.GetOrder(ctx, orderID)
	if err != nil {
		return nil, status.Error(codes.Unknown, err.Error())
	}

	s.sendOrderEvent(ctx, orderID, string(model.OrderStatusNew))

	err = s.useCase.ReserveItems(ctx, order)
	if err != nil {
		errStatus := s.useCase.SetStatusOrder(ctx, orderID, string(model.OrderStatusFailed))
		s.sendOrderEvent(ctx, orderID, string(model.OrderStatusFailed))
		if errStatus != nil {
			return nil, status.Error(codes.FailedPrecondition, errStatus.Error())
		}
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	errStatus := s.useCase.SetStatusOrder(ctx, orderID, string(model.OrderStatusAwaiting))
	if errStatus != nil {
		return nil, status.Error(codes.Unknown, errStatus.Error())
	}

	s.sendOrderEvent(ctx, orderID, string(model.OrderStatusAwaiting))
	return &servicepb.OrderCreateResponse{
		OrderId: int64(orderID),
	}, nil
}
