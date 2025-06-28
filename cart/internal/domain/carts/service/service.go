package service

import (
	"context"
	"fmt"
	"log"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/api/loms/v1"
	"sync"

	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"

	"fortio.org/safecast"
)

//go:generate minimock -i Repository -o ./mock -s _mock.go
type Repository interface {
	AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error
	GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error)
	RemoveItem(ctx context.Context, userid model.UserID, sku model.Sku) error
	RemoveCart(ctx context.Context, userid model.UserID) error
	Checkout(ctx context.Context, cart model.Cart) (int64, error)
}

type ProductService interface {
	GetProductBySku(ctx context.Context, sku model.Sku) (*model.Product, error)
}

//go:generate minimock -i LomsClient -o ./mock -s _mock.go
type LomsClient interface {
	loms.LomsClient
}

type CartService struct {
	repository     Repository
	productService ProductService
	lomsClient     LomsClient
}

func NewCartService(repository Repository, productService ProductService, lomsClient LomsClient) *CartService {
	return &CartService{repository: repository, productService: productService, lomsClient: lomsClient}
}

func (s *CartService) AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error {
	_, err := s.productService.GetProductBySku(ctx, item.Sku)
	if err != nil {
		return fmt.Errorf("productService.GetProductBySku: %w", err)
	}

	Sku64, err := safecast.Convert[int64](item.Sku)
	if err != nil {
		log.Fatalf("safecast.Convert[Sku]: %v", err)
	}

	response, err := s.lomsClient.StocksInfo(ctx, &loms.StocksInfoRequest{
		Sku: Sku64,
	})
	if err != nil {
		return fmt.Errorf("loms.StocksInfo: %w", err)
	}
	if response.Count < item.Count {
		return model.ErrProductNotFound
	}

	err = s.repository.AddItem(ctx, userid, item)
	if err != nil {
		return fmt.Errorf("repository.AddItem: %w", err)
	}

	return nil
}

func (s *CartService) RemoveItem(ctx context.Context, userid model.UserID, sku model.Sku) error {

	err := s.repository.RemoveItem(ctx, userid, sku)
	if err != nil {
		return fmt.Errorf("repository.RemoveItem: %w", err)
	}
	return nil
}

//func (s *CartService) GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error) {
//
//	cart, err := s.repository.GetCart(ctx, userid)
//	if err != nil {
//		return nil, fmt.Errorf("repository.GetCart: %w", err)
//	}
//	if cart == nil || len(cart.Items) == 0 {
//		return nil, model.ErrCartNotFound
//	}
//
//	for i := range cart.Items {
//		product, err := s.productService.GetProductBySku(ctx, cart.Items[i].Sku)
//		if err != nil {
//			continue
//		}
//		cart.Items[i].Price = product.Price
//		cart.Items[i].Name = product.Name
//	}
//	return cart, nil
//}

func (s *CartService) GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error) {

	cart, err := s.repository.GetCart(ctx, userid)
	if err != nil {
		return nil, fmt.Errorf("repository.GetCart: %w", err)
	}
	if cart == nil || len(cart.Items) == 0 {
		return nil, model.ErrCartNotFound
	}

	limiter := rate.NewLimiter(rate.Limit(10), 10)

	g, ctx := errgroup.WithContext(ctx)

	var mu sync.Mutex

	for i := range cart.Items {
		i := i
		sku := cart.Items[i].Sku

		g.Go(func() error {
			if err := limiter.Wait(ctx); err != nil {
				return err
			}

			product, err := s.productService.GetProductBySku(ctx, sku)
			if err != nil {
				return fmt.Errorf("failed to get product for sku %d: %w", sku, err)
			}

			mu.Lock()
			defer mu.Unlock()

			cart.Items[i].Price = product.Price
			cart.Items[i].Name = product.Name

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("failed to get products: %w", err)
	}

	return cart, nil
}

func (s *CartService) RemoveCart(ctx context.Context, userid model.UserID) error {

	err := s.repository.RemoveCart(ctx, userid)
	if err != nil {
		return fmt.Errorf("repository.RemoveCart: %w", err)
	}
	return nil
}

func (s *CartService) Checkout(ctx context.Context, cart model.Cart) (int64, error) {

	var orderItems []*loms.OrderItem
	for _, item := range cart.Items {
		Sku64, err := safecast.Convert[int64](item.Sku)
		if err != nil {
			log.Fatalf("safecast.Convert[Sku]: %v", err)
		}
		orderItems = append(orderItems, &loms.OrderItem{
			Sku:   Sku64,
			Count: item.Count,
		})
	}
	userID64, err := safecast.Convert[int64](cart.UserID)
	if err != nil {
		log.Fatalf("safecast.Convert[UserId]: %v", err)
	}

	response, err := s.lomsClient.OrderCreate(ctx, &loms.OrderCreateRequest{
		UserId: userID64,
		Items:  orderItems,
	})

	orderID := response.OrderId

	if err != nil || orderID < 1 {
		return 0, fmt.Errorf("failed to create order in LOMS: %w", err)
	}

	err = s.repository.RemoveCart(ctx, cart.UserID)
	if err != nil {
		return 0, fmt.Errorf("failed to remove cart after order creation: %w", err)
	}

	return orderID, nil
}
