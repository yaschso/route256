package loms

import (
	"context"
	"errors"
	"route256/loms/internal/app/loms/mock"
	"route256/loms/internal/domain/model"
	servicepb "route256/loms/pkg/api/loms/v1"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNewService(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)

	mockUseCase := mock.NewUseCaseMock(mc)
	eventSenderMock := mock.NewEventSenderMock(t)

	svc := NewService(mockUseCase, eventSenderMock)

	if svc == nil {
		t.Fatal("NewService returned nil")
	}
	if svc.useCase != mockUseCase {
		t.Fatal("NewService did not set useCase correctly")
	}
}

func TestService_OrderCancel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	validOrderID := int64(1)
	order := model.Order{
		ID:     model.OrderID(validOrderID),
		Status: string(model.OrderStatusNew),
	}

	tests := []struct {
		name       string
		req        *servicepb.OrderCancelRequest
		setupMocks func(mc *minimock.Controller, mockUseCase *mock.UseCaseMock)
		wantErr    bool
		wantCode   codes.Code
	}{
		{
			name:       "invalid order id",
			req:        &servicepb.OrderCancelRequest{OrderId: 0},
			setupMocks: func(_ *minimock.Controller, _ *mock.UseCaseMock) {},
			wantErr:    true,
			wantCode:   codes.InvalidArgument,
		},
		{
			name: "order not found",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(model.Order{}, assert.AnError)
			},
			wantErr:  true,
			wantCode: codes.NotFound,
		},
		{
			name: "order already cancelled",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				cancelledOrder := order
				cancelledOrder.Status = string(model.OrderStatusCancelled)
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(cancelledOrder, nil)
			},
			wantErr: false,
		},
		{
			name: "order status payed or failed",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				payedOrder := order
				payedOrder.Status = string(model.OrderStatusPayed)
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(payedOrder, nil)
			},
			wantErr:  true,
			wantCode: codes.FailedPrecondition,
		},
		{
			name: "successful cancel",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(order, nil)
				mockUseCase.CancelReservationMock.Expect(ctx, order).Return(nil)
				mockUseCase.SetStatusOrderMock.Expect(ctx, model.OrderID(validOrderID), string(model.OrderStatusCancelled)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "cancel reservation error",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(order, nil)
				mockUseCase.CancelReservationMock.Expect(ctx, order).Return(assert.AnError)
			},
			wantErr:  true,
			wantCode: codes.Internal,
		},
		{
			name: "set status order error",
			req:  &servicepb.OrderCancelRequest{OrderId: validOrderID},
			setupMocks: func(_ *minimock.Controller, mockUseCase *mock.UseCaseMock) {
				mockUseCase.GetOrderMock.Expect(ctx, model.OrderID(validOrderID)).Return(order, nil)
				mockUseCase.CancelReservationMock.Expect(ctx, order).Return(nil)
				mockUseCase.SetStatusOrderMock.Expect(ctx, model.OrderID(validOrderID), string(model.OrderStatusCancelled)).Return(assert.AnError)
			},
			wantErr:  true,
			wantCode: codes.Internal,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			mockUseCase := mock.NewUseCaseMock(mc)
			tt.setupMocks(mc, mockUseCase)

			eventSenderMock := mock.NewEventSenderMock(t)

			svc := NewService(mockUseCase, eventSenderMock)

			resp, err := svc.OrderCancel(ctx, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				require.Equal(t, tt.wantCode, st.Code())
				require.NotNil(t, resp)
			} else {
				require.NoError(t, err)
				require.NotNil(t, resp)
			}

		})
	}
}

func TestService_OrderCreate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name        string
		req         *servicepb.OrderCreateRequest
		setupMocks  func(mockUseCase *mock.UseCaseMock)
		wantErr     require.ErrorAssertionFunc
		wantCode    codes.Code
		wantOrderID int64
	}{
		{
			name: "success",
			req: &servicepb.OrderCreateRequest{
				UserId: 10,
				Items: []*servicepb.OrderItem{
					{Sku: 10, Count: 5},
				},
			},
			setupMocks: func(m *mock.UseCaseMock) {
				m.CreateOrderMock.
					Expect(ctx, int64(10), []model.OrderItem{{Sku: 10, Count: 5}}).
					Return(model.OrderID(1), nil)
				m.GetOrderMock.
					Expect(ctx, model.OrderID(1)).
					Return(model.Order{
						ID:     1,
						UserID: 10,
						Items:  []model.OrderItem{{Sku: 10, Count: 5}},
						Status: string(model.OrderStatusNew),
					}, nil)
				m.ReserveItemsMock.
					Expect(ctx, model.Order{
						ID:     1,
						UserID: 10,
						Items:  []model.OrderItem{{Sku: 10, Count: 5}},
						Status: string(model.OrderStatusNew),
					}).
					Return(nil)
				m.SetStatusOrderMock.
					Expect(ctx, model.OrderID(1), string(model.OrderStatusAwaiting)).
					Return(nil)
			},
			wantErr:     require.NoError,
			wantCode:    codes.OK,
			wantOrderID: 1,
		},
		{
			name: "invalid_user_id",
			req: &servicepb.OrderCreateRequest{
				UserId: 0,
				Items: []*servicepb.OrderItem{
					{Sku: 10, Count: 5},
				},
			},
			setupMocks: func(_ *mock.UseCaseMock) {},
			wantErr:    require.Error,
			wantCode:   codes.InvalidArgument,
		},
		{
			name: "not_enough_stock",
			req: &servicepb.OrderCreateRequest{
				UserId: 10,
				Items: []*servicepb.OrderItem{
					{Sku: 10, Count: 5},
				},
			},
			setupMocks: func(m *mock.UseCaseMock) {
				m.CreateOrderMock.
					Expect(ctx, int64(10), []model.OrderItem{{Sku: 10, Count: 5}}).
					Return(model.OrderID(2), nil)
				m.GetOrderMock.
					Expect(ctx, model.OrderID(2)).
					Return(model.Order{
						ID:     2,
						UserID: 10,
						Items:  []model.OrderItem{{Sku: 10, Count: 5}},
						Status: string(model.OrderStatusNew),
					}, nil)
				m.ReserveItemsMock.
					Expect(ctx, model.Order{
						ID:     2,
						UserID: 10,
						Items:  []model.OrderItem{{Sku: 10, Count: 5}},
						Status: string(model.OrderStatusNew),
					}).
					Return(errors.New("not enough stock for SKU"))
				m.SetStatusOrderMock.
					Expect(ctx, model.OrderID(2), string(model.OrderStatusFailed)).
					Return(nil)
			},
			wantErr:  require.Error,
			wantCode: codes.FailedPrecondition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			mockUseCase := mock.NewUseCaseMock(mc)
			tt.setupMocks(mockUseCase)

			eventSenderMock := mock.NewEventSenderMock(t)

			svc := NewService(mockUseCase, eventSenderMock)

			resp, err := svc.OrderCreate(ctx, tt.req)

			tt.wantErr(t, err)

			if err != nil {
				st, ok := status.FromError(err)
				require.True(t, ok, "error should be grpc status error")
				require.Equal(t, tt.wantCode, st.Code(), "grpc code mismatch")
			} else {
				require.NotNil(t, resp, "response should not be nil on success")
				require.Equal(t, tt.wantOrderID, resp.OrderId)
			}
		})
	}
}

func TestService_OrderInfo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		req        *servicepb.OrderInfoRequest
		setupMocks func(m *mock.UseCaseMock)
		wantErr    require.ErrorAssertionFunc
		wantResp   *servicepb.OrderInfoResponse
	}{
		{
			name: "success",
			req:  &servicepb.OrderInfoRequest{OrderId: 1},
			setupMocks: func(m *mock.UseCaseMock) {
				m.GetOrderMock.
					Expect(ctx, model.OrderID(1)).
					Return(model.Order{
						ID:     1,
						UserID: 10,
						Status: string(model.OrderStatusAwaiting),
						Items: []model.OrderItem{
							{Sku: 100, Count: 5},
							{Sku: 200, Count: 3},
						},
					}, nil)
			},
			wantErr: require.NoError,
			wantResp: &servicepb.OrderInfoResponse{
				Status: string(model.OrderStatusAwaiting),
				UserId: 10,
				Items: []*servicepb.OrderItem{
					{Sku: 100, Count: 5},
					{Sku: 200, Count: 3},
				},
			},
		},
		{
			name:       "invalid_order_id",
			req:        &servicepb.OrderInfoRequest{OrderId: 0},
			setupMocks: func(_ *mock.UseCaseMock) {},
			wantErr:    require.Error,
		},
		{
			name: "order_not_found",
			req:  &servicepb.OrderInfoRequest{OrderId: 99},
			setupMocks: func(m *mock.UseCaseMock) {
				m.GetOrderMock.
					Expect(ctx, model.OrderID(99)).
					Return(model.Order{}, errors.New("order not found"))
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := minimock.NewController(t)
			mockUseCase := mock.NewUseCaseMock(mc)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUseCase)
			}

			s := &Service{useCase: mockUseCase}

			resp, err := s.OrderInfo(ctx, tt.req)
			tt.wantErr(t, err)

			if err == nil {
				require.Equal(t, tt.wantResp, resp)
			}
		})
	}
}

func TestService_OrderPay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		req        *servicepb.OrderPayRequest
		setupMocks func(m *mock.UseCaseMock)
		wantErr    require.ErrorAssertionFunc
	}{
		{
			name: "success",
			req:  &servicepb.OrderPayRequest{OrderId: 1},
			setupMocks: func(m *mock.UseCaseMock) {
				order := model.Order{
					ID:     1,
					Status: string(model.OrderStatusAwaiting),
				}
				m.GetOrderMock.Expect(ctx, model.OrderID(1)).Return(order, nil)
				m.RemoveReservationMock.Expect(ctx, order).Return(nil)
				m.SetStatusOrderMock.Expect(ctx, model.OrderID(1), string(model.OrderStatusPayed)).Return(nil)
			},
			wantErr: require.NoError,
		},
		{
			name:       "invalid_order_id",
			req:        &servicepb.OrderPayRequest{OrderId: 0},
			setupMocks: func(_ *mock.UseCaseMock) {},
			wantErr:    require.Error,
		},
		{
			name: "order_not_found",
			req:  &servicepb.OrderPayRequest{OrderId: 2},
			setupMocks: func(m *mock.UseCaseMock) {
				m.GetOrderMock.Expect(ctx, model.OrderID(2)).Return(model.Order{}, errors.New("not found"))
			},
			wantErr: require.Error,
		},
		{
			name: "already_payed",
			req:  &servicepb.OrderPayRequest{OrderId: 3},
			setupMocks: func(m *mock.UseCaseMock) {
				order := model.Order{
					ID:     3,
					Status: string(model.OrderStatusPayed),
				}
				m.GetOrderMock.Expect(ctx, model.OrderID(3)).Return(order, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "wrong_status",
			req:  &servicepb.OrderPayRequest{OrderId: 4},
			setupMocks: func(m *mock.UseCaseMock) {
				order := model.Order{
					ID:     4,
					Status: string(model.OrderStatusCancelled),
				}
				m.GetOrderMock.Expect(ctx, model.OrderID(4)).Return(order, nil)
			},
			wantErr: require.Error,
		},
		{
			name: "remove_reservation_failed",
			req:  &servicepb.OrderPayRequest{OrderId: 5},
			setupMocks: func(m *mock.UseCaseMock) {
				order := model.Order{
					ID:     5,
					Status: string(model.OrderStatusAwaiting),
				}
				m.GetOrderMock.Expect(ctx, model.OrderID(5)).Return(order, nil)
				m.RemoveReservationMock.Expect(ctx, order).Return(errors.New("fail remove reservation"))
			},
			wantErr: require.Error,
		},
		{
			name: "set_status_failed",
			req:  &servicepb.OrderPayRequest{OrderId: 6},
			setupMocks: func(m *mock.UseCaseMock) {
				order := model.Order{
					ID:     6,
					Status: string(model.OrderStatusAwaiting),
				}
				m.GetOrderMock.Expect(ctx, model.OrderID(6)).Return(order, nil)
				m.RemoveReservationMock.Expect(ctx, order).Return(nil)
				m.SetStatusOrderMock.Expect(ctx, model.OrderID(6), string(model.OrderStatusPayed)).Return(errors.New("fail set status"))
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			mockUseCase := mock.NewUseCaseMock(mc)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUseCase)
			}

			eventSenderMock := mock.NewEventSenderMock(t)

			s := NewService(mockUseCase, eventSenderMock)

			resp, err := s.OrderPay(ctx, tt.req)
			tt.wantErr(t, err)

			if err == nil {
				require.NotNil(t, resp)
			}

		})
	}
}

func TestService_StocksInfo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		req        *servicepb.StocksInfoRequest
		setupMocks func(m *mock.UseCaseMock)
		wantCount  uint32
		wantErr    require.ErrorAssertionFunc
	}{
		{
			name: "success",
			req:  &servicepb.StocksInfoRequest{Sku: 123},
			setupMocks: func(m *mock.UseCaseMock) {
				m.GetAvailableCountMock.Expect(ctx, model.SKU(123)).Return(uint32(42), nil)
			},
			wantCount: 42,
			wantErr:   require.NoError,
		},
		{
			name: "not_found_error",
			req:  &servicepb.StocksInfoRequest{Sku: 456},
			setupMocks: func(m *mock.UseCaseMock) {
				m.GetAvailableCountMock.Expect(ctx, model.SKU(456)).Return(uint32(0), errors.New("sku not found"))
			},
			wantCount: 0,
			wantErr:   require.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := minimock.NewController(t)
			mockUseCase := mock.NewUseCaseMock(mc)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUseCase)
			}

			s := &Service{useCase: mockUseCase}
			resp, err := s.StocksInfo(ctx, tt.req)

			tt.wantErr(t, err)
			if err == nil {
				require.Equal(t, tt.wantCount, resp.Count)
			}
		})
	}
}
