package stocks_repository

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"route256/loms/internal/domain/model"
	"sync"
)

//go:embed stock-data.json
var stockData embed.FS

type StocksRepository struct {
	mx    sync.RWMutex
	items map[model.SKU]*model.StockItem
}

func NewStocksRepository() (*StocksRepository, error) {
	data, err := stockData.ReadFile("stock-data.json")
	if err != nil {
		return nil, err
	}

	var items []*model.StockItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}

	itemsMap := make(map[model.SKU]*model.StockItem)
	for _, item := range items {
		itemsMap[item.SKU] = item
	}

	return &StocksRepository{
		items: itemsMap,
	}, nil
}

func (r *StocksRepository) GetBySKU(_ context.Context, sku model.SKU) (*model.StockItem, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()
	result, ok := r.items[sku]
	if !ok {
		return nil, errors.New("sku not found")
	}
	return result, nil
}

func (r *StocksRepository) Reserve(_ context.Context, order model.Order) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	for _, item := range order.Items {
		stockItem, ok := r.items[model.SKU(item.Sku)]
		if !ok {
			return fmt.Errorf("SKU %d not found in stock", item.Sku)
		}

		available := stockItem.TotalCount - stockItem.Reserved
		if available < item.Count {
			return fmt.Errorf("not enough stock for SKU %d (requested %d, available %d)",
				item.Sku, item.Count, available)
		}
	}

	for _, item := range order.Items {
		r.items[model.SKU(item.Sku)].Reserved += item.Count
	}

	return nil
}

func (r *StocksRepository) ReserveCancel(_ context.Context, order model.Order) error {
	r.mx.Lock()
	defer r.mx.Unlock()
	for _, item := range order.Items {
		r.items[model.SKU(item.Sku)].Reserved -= item.Count
	}

	return nil
}

func (r *StocksRepository) ReserveRemove(_ context.Context, order model.Order) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	for _, item := range order.Items {
		r.items[model.SKU(item.Sku)].Reserved -= item.Count
		r.items[model.SKU(item.Sku)].TotalCount -= item.Count
	}

	return nil
}

func (r *StocksRepository) GetAvailableCount(ctx context.Context, sku model.SKU) (uint32, error) {
	item, err := r.GetBySKU(ctx, sku)
	if err != nil {
		return 0, err
	}
	return item.TotalCount - item.Reserved, nil
}

func (r *StocksRepository) ReserveItems(ctx context.Context, order model.Order) error {
	return r.Reserve(ctx, order)
}

func (r *StocksRepository) CancelReservation(ctx context.Context, order model.Order) error {
	return r.ReserveCancel(ctx, order)
}

func (r *StocksRepository) RemoveReservation(ctx context.Context, order model.Order) error {
	return r.ReserveRemove(ctx, order)
}
