package service

import (
	"context"
	"fmt"
	"route256/cart/internal/domain/model"
)

type Repository interface {
	AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error
	GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error)
	RemoveItem(ctx context.Context, userid model.UserID, sku model.Sku) error
	RemoveCart(ctx context.Context, userid model.UserID) error
}

type ProductService interface {
	GetProductBySku(ctx context.Context, sku model.Sku) (*model.Product, error)
}

type CartService struct {
	repository     Repository
	productService ProductService
}

func NewCartService(repository Repository, productService ProductService) *CartService {
	return &CartService{repository: repository, productService: productService}
}

func (s *CartService) AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error {
	product, err := s.productService.GetProductBySku(ctx, item.Sku)
	if err != nil {
		return fmt.Errorf("productService.GetProductBySku: %w", err)
	}

	item.Name = product.Name
	item.Price = product.Price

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

func (s *CartService) GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error) {
	//if sku < 1 {
	//	return nil, fmt.Errorf("sku = %d less 1", sku)
	//}

	cart, err := s.repository.GetCart(ctx, userid)
	if err != nil {
		return nil, fmt.Errorf("repository.GetCart: %w", err)
	}
	if cart == nil || len(cart.Items) == 0 {
		return nil, model.ErrCartNotFound
	}
	// Добавил пересчёт актуальной цены товара, так как это есть на диаграмме
	for i := range cart.Items {
		product, err := s.productService.GetProductBySku(ctx, cart.Items[i].Sku)
		if err != nil {
			continue
		}
		cart.Items[i].Price = product.Price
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
