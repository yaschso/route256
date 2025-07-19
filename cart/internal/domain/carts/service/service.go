package service

import (
	"context"
	"fmt"
	"log"
	"route256/cart/internal/domain/model"
	"route256/cart/internal/pkg/sync/myerrgroup"
	"route256/cart/pkg/api/loms/v1"
	"strconv"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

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

//go:generate minimock -i ProductService -o ./mock -s _mock.go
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

	ctx, span := otel.Tracer("cart-service").Start(ctx, "AddItemService")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	skuRaw := strconv.FormatUint(uint64(item.Sku), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
		attribute.String("sku", skuRaw),
	)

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

	ctx, span := otel.Tracer("cart-service").Start(ctx, "RemoveItemService")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	skuRaw := strconv.FormatUint(uint64(sku), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
		attribute.String("sku", skuRaw),
	)

	err := s.repository.RemoveItem(ctx, userid, sku)
	if err != nil {
		return fmt.Errorf("repository.RemoveItem: %w", err)
	}
	return nil
}

func (s *CartService) GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error) {

	ctx, span := otel.Tracer("cart-service").Start(ctx, "GetCartService")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

	cart, err := s.repository.GetCart(ctx, userid)
	if err != nil {
		return nil, fmt.Errorf("repository.GetCart: %w", err)
	}
	if cart == nil || len(cart.Items) == 0 {
		return nil, model.ErrCartNotFound
	}

	limiter := rate.NewLimiter(rate.Limit(10), 10)

	g, ctx := myerrgroup.WithContext(ctx)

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

	ctx, span := otel.Tracer("cart-service").Start(ctx, "RemoveCartService")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

	err := s.repository.RemoveCart(ctx, userid)
	if err != nil {
		return fmt.Errorf("repository.RemoveCart: %w", err)
	}
	return nil
}

func (s *CartService) Checkout(ctx context.Context, cart model.Cart) (int64, error) {

	ctx, span := otel.Tracer("cart-service").Start(ctx, "RemoveCartService")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(cart.UserID), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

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
