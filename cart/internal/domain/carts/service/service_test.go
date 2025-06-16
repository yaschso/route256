package service

import (
	"context"
	"errors"
	"route256/cart/internal/domain/carts/service/mock"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/api/loms/v1"
	"testing"

	"fortio.org/safecast"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ProductServiceFake struct{}

func (f *ProductServiceFake) GetProductBySku(_ context.Context, sku model.Sku) (*model.Product, error) {
	skuConverted, err := safecast.Convert[uint32](sku)
	product := model.Product{
		Name:  "123",
		Price: skuConverted * 3,
		Sku:   sku,
	}

	if sku == 0 || err != nil {
		err = errors.New("wrong sku")
		return nil, err
	}

	return &product, nil
}

func TestCartService_GetCart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mc := minimock.NewController(t)

	testUserID := model.UserID(1)
	testCart := &model.Cart{
		UserID: testUserID,
		Items: []model.CartItem{
			{
				Sku:   1,
				Count: 1,
			},
			{
				Sku:   2,
				Count: 5,
			},
		},
		TotalPrice: 1600,
	}

	type fields struct {
		repository     Repository
		productService ProductService
	}
	type args struct {
		ctx    context.Context
		userid model.UserID
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *model.Cart
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					GetCartMock.
					When(ctx, testUserID).
					Then(testCart, nil),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
			},
			want:    testCart,
			wantErr: require.NoError,
		},
		{
			name: "repository error",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					GetCartMock.
					Return(nil, assert.AnError),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
			},
			want:    nil,
			wantErr: require.Error,
		},
		{
			name: "repository not found",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					GetCartMock.
					Expect(ctx, testUserID).
					Return(nil, model.ErrCartNotFound),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
			},
			want:    nil,
			wantErr: require.Error,
		},
		{
			name: "empty cart",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					GetCartMock.
					Return(&model.Cart{UserID: testUserID, Items: []model.CartItem{}}, nil),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
			},
			want:    nil,
			wantErr: require.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &CartService{
				repository:     tt.fields.repository,
				productService: tt.fields.productService,
			}
			got, err := s.GetCart(tt.args.ctx, tt.args.userid)
			tt.wantErr(t, err, "check error", err, tt.wantErr)
			assert.Equal(t, tt.want, got, "check result")

		})
	}
}

func TestCartService_AddItem(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mc := minimock.NewController(t)

	mockLomsClient := mock.NewLomsClientMock(mc)

	testUserID := model.UserID(1)
	testItem := model.CartItem{
		Sku:   2956315,
		Count: 1,
	}

	type fields struct {
		repository     Repository
		productService ProductService
		lomsClient     LomsClient
	}
	type args struct {
		ctx    context.Context
		userid model.UserID
		item   model.CartItem
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *model.Cart
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					AddItemMock.
					Expect(ctx, testUserID, testItem).
					Return(nil),
				productService: &ProductServiceFake{},
				lomsClient:     mockLomsClient,
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
				item:   testItem,
			},
			want:    nil,
			wantErr: require.NoError,
		},
		{
			name: "wrong item data",
			fields: fields{
				repository:     mock.NewRepositoryMock(mc),
				productService: &ProductServiceFake{},
				lomsClient:     mockLomsClient,
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
				item:   model.CartItem{Sku: 0, Count: 0},
			},
			wantErr: require.Error,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.name == "success" {
				skuConverted, _ := safecast.Convert[int64](testItem.Sku)
				mockLomsClient.StocksInfoMock.
					Expect(ctx, &loms.StocksInfoRequest{Sku: skuConverted}).
					Return(&loms.StocksInfoResponse{Count: 10}, nil)
			}

			s := &CartService{
				repository:     tt.fields.repository,
				productService: tt.fields.productService,
				lomsClient:     tt.fields.lomsClient,
			}

			err := s.AddItem(tt.args.ctx, tt.args.userid, tt.args.item)
			tt.wantErr(t, err, "check error", err, tt.wantErr)
		})
	}
}

func TestCartService_RemoveItem(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mc := minimock.NewController(t)

	testUserID := model.UserID(1)
	testSku := model.Sku(1)

	type fields struct {
		repository     Repository
		productService ProductService
	}
	type args struct {
		ctx    context.Context
		userid model.UserID
		sku    model.Sku
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *model.Cart
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					RemoveItemMock.
					Expect(ctx, testUserID, testSku).
					Return(nil),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
				sku:    testSku,
			},
			want:    nil,
			wantErr: require.NoError,
		},
		{
			name: "wrong sku/userid data",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					RemoveItemMock.Return(assert.AnError),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: 0,
				sku:    0,
			},
			wantErr: require.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &CartService{
				repository:     tt.fields.repository,
				productService: tt.fields.productService,
			}
			err := s.RemoveItem(tt.args.ctx, tt.args.userid, tt.args.sku)
			tt.wantErr(t, err, "check error", err, tt.wantErr)
		})
	}
}

func TestCartService_RemoveCart(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mc := minimock.NewController(t)

	testUserID := model.UserID(1)

	type fields struct {
		repository     Repository
		productService ProductService
	}
	type args struct {
		ctx    context.Context
		userid model.UserID
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *model.Cart
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "success",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					RemoveCartMock.
					Expect(ctx, testUserID).
					Return(nil),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: testUserID,
			},
			want:    nil,
			wantErr: require.NoError,
		},
		{
			name: "wrong userid data",
			fields: fields{
				repository: mock.NewRepositoryMock(mc).
					RemoveCartMock.Return(assert.AnError),
				productService: &ProductServiceFake{},
			},
			args: args{
				ctx:    ctx,
				userid: 0,
			},
			wantErr: require.Error,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := &CartService{
				repository:     tt.fields.repository,
				productService: tt.fields.productService,
			}
			err := s.RemoveCart(tt.args.ctx, tt.args.userid)
			tt.wantErr(t, err, "check error", err, tt.wantErr)
		})
	}
}
