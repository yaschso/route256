package repository

import (
	"context"
	"route256/cart/internal/domain/model"
	"sync"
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

func (r *InMemoryRepository) AddItem(_ context.Context, userid model.UserID, item model.CartItem) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	if _, ok := r.storage[userid]; !ok {
		r.storage[userid] = &model.Cart{Items: make([]model.CartItem, 0), UserID: userid}
	}

	for i, existingItem := range r.storage[userid].Items {
		if existingItem.Sku == item.Sku {
			r.storage[userid].Items[i].Count += item.Count
			return nil
		}
	}

	r.storage[userid].Items = append(r.storage[userid].Items, item)
	return nil
}

func (r *InMemoryRepository) RemoveItem(_ context.Context, userid model.UserID, sku model.Sku) error {
	r.mx.Lock()
	defer r.mx.Unlock()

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

func (r *InMemoryRepository) GetCart(_ context.Context, userid model.UserID) (*model.Cart, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()

	cart, ok := r.storage[userid]
	if !ok {
		return nil, nil
	}

	return cart, nil
}

func (r *InMemoryRepository) RemoveCart(_ context.Context, userid model.UserID) error {
	r.mx.Lock()
	defer r.mx.Unlock()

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
