package server

import (
	"context"
	"route256/cart/internal/domain/model"

	"go.uber.org/zap"
)

type CartService interface {
	AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error
	RemoveItem(ctx context.Context, userid model.UserID, sku model.Sku) error
	GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error)
	RemoveCart(ctx context.Context, userid model.UserID) error
	Checkout(ctx context.Context, cart model.Cart) (int64, error)
}

type Server struct {
	cartService CartService
	logger      *zap.SugaredLogger
}

func NewServer(cartService CartService, logger *zap.SugaredLogger) *Server {
	return &Server{
		cartService: cartService,
		logger:      logger}
}
