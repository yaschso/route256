package service

import (
	"context"
	"errors"
	"fmt"
	"route256/cart/internal/domain/carts/service/mock"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/api/loms/v1"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"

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
					Expect(minimock.AnyContext, testUserID).
					Return(testCart, nil),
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
					Expect(minimock.AnyContext, testUserID).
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

func TestCartService_GetCart_Goleak(t *testing.T) {
	defer goleak.VerifyNone(t)

	mc := minimock.NewController(t)

	mockRepo := mock.NewRepositoryMock(mc)
	mockProductService := mock.NewProductServiceMock(mc)

	mockRepo.GetCartMock.Set(func(_ context.Context, userID model.UserID) (*model.Cart, error) {
		items := []model.CartItem{
			{Sku: 1, Count: 2},
			{Sku: 2, Count: 1},
		}
		return &model.Cart{
			UserID: userID,
			Items:  items,
		}, nil
	})

	var callCount int32

	mockProductService.GetProductBySkuMock.Set(func(_ context.Context, sku model.Sku) (*model.Product, error) {
		//fmt.Println("GetProductBySku called for SKU:", sku)
		time.Sleep(10 * time.Millisecond)
		atomic.AddInt32(&callCount, 1)
		return &model.Product{
			Sku:   sku,
			Name:  fmt.Sprintf("Product-%d", sku),
			Price: uint32(10),
		}, nil
	})

	service := &CartService{
		repository:     mockRepo,
		productService: mockProductService,
	}

	const parallelClients = 10

	var wg sync.WaitGroup
	wg.Add(parallelClients)

	for i := 0; i < parallelClients; i++ {
		go func(userID int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			cart, err := service.GetCart(ctx, model.UserID(userID))
			require.NoError(t, err)
			require.Len(t, cart.Items, 2)
		}(i + 1)
	}

	wg.Wait()

	require.Equal(t, int32(parallelClients*2), atomic.LoadInt32(&callCount), "unexpected number of product lookups")
}

func TestCartService_RateLimiting(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)

	mockRepo := mock.NewRepositoryMock(mc)
	mockProductService := mock.NewProductServiceMock(mc)

	const itemCount = 20

	items := make([]model.CartItem, itemCount)
	for i := range items {
		items[i] = model.CartItem{Sku: model.Sku(i + 1)}
	}

	mockRepo.GetCartMock.Return(&model.Cart{Items: items}, nil)

	var callCount int32

	mockProductService.GetProductBySkuMock.Set(func(_ context.Context, sku model.Sku) (*model.Product, error) {
		atomic.AddInt32(&callCount, 1)
		return &model.Product{
			Sku:   sku,
			Name:  "Product",
			Price: 100,
		}, nil
	})

	service := &CartService{
		repository:     mockRepo,
		productService: mockProductService,
	}

	start := time.Now()

	_, err := service.GetCart(context.Background(), 1)
	require.NoError(t, err)

	elapsed := time.Since(start)

	assert.GreaterOrEqual(t, elapsed, 950*time.Millisecond, "rate limiter did not delay as expected")

	require.Equal(t, int32(itemCount), atomic.LoadInt32(&callCount),
		"unexpected number of GetProductBySku calls")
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
					Expect(minimock.AnyContext, testUserID, testItem).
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
					Expect(minimock.AnyContext, &loms.StocksInfoRequest{Sku: skuConverted}).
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
					Expect(minimock.AnyContext, testUserID, testSku).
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
					Expect(minimock.AnyContext, testUserID).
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
