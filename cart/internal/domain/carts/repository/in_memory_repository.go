package repository

import (
	"context"
	"route256/cart/internal/domain/model"
	"strconv"
	"sync"

	"fortio.org/safecast"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Storage = map[model.UserID]*model.Cart

type InMemoryRepository struct {
	storage Storage
	mx      sync.RWMutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		storage: make(Storage),
	}
}

func (r *InMemoryRepository) AddItem(ctx context.Context, userid model.UserID, item model.CartItem) error {
	_, span := otel.Tracer("repository").Start(ctx, "InMemoryRepository.AddItem")
	defer span.End()

	itemCountInt, _ := safecast.Convert[int](item.Count)
	useridInt64, _ := safecast.Convert[int64](userid)
	skuInt64, _ := safecast.Convert[int64](item.Sku)
	span.SetAttributes(
		attribute.Int64("user.id", useridInt64),
		attribute.Int64("item.sku", skuInt64),
		attribute.Int("item.count", itemCountInt),
	)

	r.mx.Lock()
	defer r.mx.Unlock()

	initialItems := 0
	if cart, exists := r.storage[userid]; exists {
		initialItems = len(cart.Items)
	}
	span.SetAttributes(attribute.Int("storage.initial_items", initialItems))

	if _, ok := r.storage[userid]; !ok {
		r.storage[userid] = &model.Cart{
			Items:  make([]model.CartItem, 0),
			UserID: userid,
		}
		span.AddEvent("Created new cart for user")
	}

	found := false
	for i, existingItem := range r.storage[userid].Items {
		if existingItem.Sku == item.Sku {
			r.storage[userid].Items[i].Count += item.Count
			itemCountInt, _ := safecast.Convert[int](r.storage[userid].Items[i].Count)
			span.AddEvent("Increased item quantity", trace.WithAttributes(
				attribute.Int("new_count", itemCountInt),
			))
			found = true
			break
		}
	}

	if !found {
		r.storage[userid].Items = append(r.storage[userid].Items, item)
		span.AddEvent("Added new item to cart")
	}

	span.SetAttributes(
		attribute.Int("storage.final_items", len(r.storage[userid].Items)),
	)

	return nil
}

func (r *InMemoryRepository) RemoveItem(ctx context.Context, userid model.UserID, sku model.Sku) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	_, span := otel.Tracer("cart-service").Start(ctx, "RemoveItemRepo")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	skuRaw := strconv.FormatUint(uint64(sku), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
		attribute.String("sku", skuRaw),
	)

	if _, ok := r.storage[userid]; !ok {
		return nil
	}

	newItems := make([]model.CartItem, 0, len(r.storage[userid].Items))
	for _, item := range r.storage[userid].Items {
		if item.Sku != sku {
			newItems = append(newItems, item)
		}
	}
	r.storage[userid].Items = newItems
	return nil
}

func (r *InMemoryRepository) GetCart(ctx context.Context, userid model.UserID) (*model.Cart, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()

	_, span := otel.Tracer("cart-service").Start(ctx, "GetCartRepo")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

	cart, ok := r.storage[userid]
	if !ok {
		return nil, nil
	}

	return cart, nil
}

func (r *InMemoryRepository) RemoveCart(ctx context.Context, userid model.UserID) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	_, span := otel.Tracer("cart-service").Start(ctx, "RemoveCartRepo")
	defer span.End()

	userIDRaw := strconv.FormatUint(uint64(userid), 10)
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

	if cart, ok := r.storage[userid]; ok {
		cart.Items = []model.CartItem{}
	}

	return nil
}

func (r *InMemoryRepository) Checkout(_ context.Context, _ model.Cart) (int64, error) {
	r.mx.Lock()
	defer r.mx.Unlock()

	return 0, nil
}
