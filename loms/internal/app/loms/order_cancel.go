package loms

import (
	"context"
	"route256/loms/internal/domain/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	servicepb "route256/loms/pkg/api/loms/v1"
)

func (s *Service) OrderCancel(ctx context.Context, req *servicepb.OrderCancelRequest) (*emptypb.Empty, error) {

	if req.OrderId <= 0 {
		return &emptypb.Empty{}, status.Error(codes.InvalidArgument, "wrong order_id")
	}

	order, err := s.useCase.GetOrder(ctx, model.OrderID(req.OrderId))
	if err != nil {
		return &emptypb.Empty{}, status.Error(codes.NotFound, "order not found")
	}

	if order.Status == string(model.OrderStatusCancelled) {
		return &emptypb.Empty{}, nil
	}

	if order.Status == string(model.OrderStatusPayed) || order.Status == string(model.OrderStatusFailed) {
		return &emptypb.Empty{}, status.Error(codes.FailedPrecondition, "order status is not awaiting")
	}

	err = s.useCase.CancelReservation(ctx, order)
	if err != nil {
		return &emptypb.Empty{}, status.Error(codes.Internal, err.Error())
	}

	err = s.useCase.SetStatusOrder(ctx, model.OrderID(req.OrderId), string(model.OrderStatusCancelled))
	if err != nil {
		return &emptypb.Empty{}, status.Error(codes.Internal, err.Error())
	}

	s.sendOrderEvent(ctx, model.OrderID(req.OrderId), string(model.OrderStatusCancelled))
	return &emptypb.Empty{}, nil
}
