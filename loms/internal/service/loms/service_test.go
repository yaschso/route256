package loms_usecase

import (
	"context"
	"fmt"
	"reflect"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/service/loms/mock"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	mc := minimock.NewController(t)

	mockOrderRepo := mock.NewOrderRepositoryMock(mc)
	mockStockRepo := mock.NewStocksRepositoryMock(mc)

	svc := NewService(mockOrderRepo, mockStockRepo)

	if svc == nil {
		t.Fatal("NewService() returned nil")
	}
	if svc.orders != mockOrderRepo {
		t.Error("NewService() orders repo is not set correctly")
	}
	if svc.stocks != mockStockRepo {
		t.Error("NewService() stocks repo is not set correctly")
	}
}

func TestService_CancelReservation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testOrder := model.Order{
		UserID: 123,
		Items: []model.OrderItem{
			{Sku: 101, Count: 2},
			{Sku: 102, Count: 3},
		},
	}

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx   context.Context
		order model.Order
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - cancel reservation called",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					CancelReservationMock.
					Expect(ctx, testOrder).
					Return(nil),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.NoError,
		},
		{
			name: "error - stocks.CancelReservation returns error",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					CancelReservationMock.
					Expect(ctx, testOrder).
					Return(assert.AnError),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}
			err := s.CancelReservation(tt.args.ctx, tt.args.order)
			tt.wantErr(t, err)
		})
	}
}

func TestService_CreateOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testUserID := int64(123)
	testItems := []model.OrderItem{
		{Sku: 101, Count: 2},
		{Sku: 202, Count: 1},
	}

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx    context.Context
		userID int64
		items  []model.OrderItem
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		want    model.OrderID
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - order created",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					CreateMock.
					Expect(ctx, testUserID, testItems).
					Return(model.OrderID(1), nil),
			},
			args: args{
				ctx:    ctx,
				userID: testUserID,
				items:  testItems,
			},
			want:    model.OrderID(1),
			wantErr: require.NoError,
		},
		{
			name: "error - order creation failed",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					CreateMock.
					Expect(ctx, testUserID, testItems).
					Return(0, assert.AnError),
			},
			args: args{
				ctx:    ctx,
				userID: testUserID,
				items:  testItems,
			},
			want:    0,
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}
			got, err := s.CreateOrder(tt.args.ctx, tt.args.userID, tt.args.items)
			tt.wantErr(t, err)
			if got != tt.want {
				t.Errorf("CreateOrder() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_GetAvailableCount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testSKU := model.SKU(123)
	testCount := uint32(10)

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx context.Context
		sku model.SKU
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		want    uint32
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - return available count",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					GetAvailableCountMock.
					Expect(ctx, testSKU).
					Return(testCount, nil),
			},
			args: args{
				ctx: ctx,
				sku: testSKU,
			},
			want:    testCount,
			wantErr: require.NoError,
		},
		{
			name: "error - sku not found",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					GetAvailableCountMock.
					Expect(ctx, testSKU).
					Return(0, assert.AnError),
			},
			args: args{
				ctx: ctx,
				sku: testSKU,
			},
			want:    0,
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}
			got, err := s.GetAvailableCount(tt.args.ctx, tt.args.sku)
			tt.wantErr(t, err)
			if got != tt.want {
				t.Errorf("GetAvailableCount() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_GetOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testOrderID := model.OrderID(1)
	testOrder := model.Order{
		ID:     testOrderID,
		UserID: 42,
		Items:  []model.OrderItem{{Sku: 123, Count: 2}},
	}

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx context.Context
		id  model.OrderID
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		want    model.Order
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - return order",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					GetOrderMock.
					Expect(ctx, testOrderID).
					Return(testOrder, nil),
			},
			args: args{
				ctx: ctx,
				id:  testOrderID,
			},
			want:    testOrder,
			wantErr: require.NoError,
		},
		{
			name: "error - order not found",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					GetOrderMock.
					Expect(ctx, testOrderID).
					Return(model.Order{}, assert.AnError),
			},
			args: args{
				ctx: ctx,
				id:  testOrderID,
			},
			want:    model.Order{},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}
			got, err := s.GetOrder(tt.args.ctx, tt.args.id)
			tt.wantErr(t, err)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetOrder() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_RemoveReservation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testOrder := model.Order{
		UserID: 123,
		Items: []model.OrderItem{
			{Sku: 101, Count: 2},
			{Sku: 102, Count: 3},
		},
	}

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx   context.Context
		order model.Order
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - remove reservation called",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					RemoveReservationMock.
					Expect(ctx, testOrder).
					Return(nil),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.NoError,
		},
		{
			name: "error - stocks.RemoveReservation returns error",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					RemoveReservationMock.
					Expect(ctx, testOrder).
					Return(assert.AnError),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}
			err := s.RemoveReservation(tt.args.ctx, tt.args.order)
			tt.wantErr(t, err)
		})
	}
}

func TestService_ReserveItems(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testOrder := model.Order{
		ID:     1,
		UserID: 42,
		Items: []model.OrderItem{
			{Sku: 1001, Count: 3},
			{Sku: 1002, Count: 2},
		},
	}

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx   context.Context
		order model.Order
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success - reserve items",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					ReserveItemsMock.
					Expect(ctx, testOrder).
					Return(nil),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.NoError,
		},
		{
			name: "error - not enough stock",
			fields: fields{
				stocks: mock.NewStocksRepositoryMock(mc).
					ReserveItemsMock.
					Expect(ctx, testOrder).
					Return(fmt.Errorf("not enough stock for SKU 1001 (requested 3, available 2)")),
			},
			args: args{
				ctx:   ctx,
				order: testOrder,
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}

			err := s.ReserveItems(tt.args.ctx, tt.args.order)
			tt.wantErr(t, err)
		})
	}
}

func TestService_SetStatusOrder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testOrderID := model.OrderID(1)
	testStatus := "paid"

	type fields struct {
		orders OrderRepository
		stocks StocksRepository
	}
	type args struct {
		ctx         context.Context
		orderID     model.OrderID
		orderStatus string
	}

	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success set status",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					SetStatusOrderMock.
					Expect(ctx, testOrderID, testStatus).
					Return(nil),
			},
			args: args{
				ctx:         ctx,
				orderID:     testOrderID,
				orderStatus: testStatus,
			},
			wantErr: require.NoError,
		},
		{
			name: "error from repository",
			fields: fields{
				orders: mock.NewOrderRepositoryMock(mc).
					SetStatusOrderMock.
					Expect(ctx, testOrderID, testStatus).
					Return(fmt.Errorf("some repo error")),
			},
			args: args{
				ctx:         ctx,
				orderID:     testOrderID,
				orderStatus: testStatus,
			},
			wantErr: require.Error,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &Service{
				orders: tt.fields.orders,
				stocks: tt.fields.stocks,
			}

			err := s.SetStatusOrder(tt.args.ctx, tt.args.orderID, tt.args.orderStatus)
			tt.wantErr(t, err)
		})
	}
}
