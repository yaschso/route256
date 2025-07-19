package stocks_repository

import (
	"context"
	"errors"
	"fmt"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/infra/postgres"
	"strings"

	"github.com/jackc/pgx/v5"
)

type PGXStocksRepository struct {
	write *postgres.InstrumentedPool
	read  *postgres.InstrumentedPool
}

func NewPgxStocksRepository(write, read *postgres.InstrumentedPool) *PGXStocksRepository {
	return &PGXStocksRepository{
		write: write,
		read:  read,
	}
}

func (r *PGXStocksRepository) GetBySKU(ctx context.Context, sku model.SKU) (*model.StockItem, error) {
	item := &model.StockItem{SKU: sku}

	err := r.read.QueryRow(ctx,
		`SELECT total_count, reserved 
		FROM stocks 
		WHERE sku = $1`,
		sku,
	).Scan(&item.TotalCount, &item.Reserved)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("SKU %d not found", sku)
		}
		return nil, fmt.Errorf("get stock item: %w", err)
	}

	return item, nil
}

func (r *PGXStocksRepository) Reserve(ctx context.Context, order model.Order) error {
	tx, err := r.write.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer postgres.RollbackTx(ctx, tx)

	skus := make([]int64, 0, len(order.Items))
	skuToItem := make(map[int64]model.OrderItem, len(order.Items))
	for _, item := range order.Items {
		skus = append(skus, item.Sku)
		skuToItem[item.Sku] = item
	}

	rows, err := tx.Query(ctx,
		`SELECT sku, total_count, reserved
		 FROM stocks
		 WHERE sku = ANY($1)
		 FOR UPDATE`,
		skus,
	)
	if err != nil {
		return fmt.Errorf("select stocks: %w", err)
	}
	defer rows.Close()

	foundSkus := make(map[int64]struct{}, len(skus))
	for rows.Next() {
		var sku int64
		var totalCount, reserved uint32
		if err = rows.Scan(&sku, &totalCount, &reserved); err != nil {
			return fmt.Errorf("scan stock row: %w", err)
		}

		item := skuToItem[sku]
		available := totalCount - reserved
		if available < item.Count {
			return fmt.Errorf("not enough stock for SKU %d (requested %d, available %d)",
				sku, item.Count, available)
		}

		foundSkus[sku] = struct{}{}
	}

	if len(foundSkus) != len(skus) {
		for _, sku := range skus {
			if _, exists := foundSkus[sku]; !exists {
				return fmt.Errorf("SKU %d not found in stock", sku)
			}
		}
	}

	var updateQuery strings.Builder
	updateQuery.WriteString(`
		UPDATE stocks
		SET reserved = reserved + tmp.count
		FROM (VALUES `)

	values := make([]interface{}, 0, len(foundSkus)*2)
	i := 0
	for sku := range foundSkus {
		if i > 0 {
			updateQuery.WriteString(", ")
		}
		updateQuery.WriteString(fmt.Sprintf("($%d::bigint, $%d::int)", i*2+1, i*2+2))
		item := skuToItem[sku]
		values = append(values, sku, item.Count)
		i++
	}

	updateQuery.WriteString(`
		) AS tmp(sku, count)
		WHERE stocks.sku = tmp.sku::bigint
		AND stocks.total_count - stocks.reserved >= tmp.count
		RETURNING stocks.sku`)

	rows, err = tx.Query(ctx, updateQuery.String(), values...)
	if err != nil {
		return fmt.Errorf("batch update stocks: %w", err)
	}
	defer rows.Close()

	updatedSkus := make(map[int64]struct{})
	for rows.Next() {
		var sku int64
		if err := rows.Scan(&sku); err != nil {
			return fmt.Errorf("scan updated sku: %w", err)
		}
		updatedSkus[sku] = struct{}{}
	}

	if len(updatedSkus) != len(foundSkus) {
		for sku := range foundSkus {
			if _, exists := updatedSkus[sku]; !exists {
				return fmt.Errorf("concurrent modification: stock for SKU %d changed during update", sku)
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *PGXStocksRepository) ReserveCancel(ctx context.Context, order model.Order) error {
	tx, err := r.write.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer postgres.RollbackTx(ctx, tx)

	for _, item := range order.Items {
		_, err := tx.Exec(ctx,
			`UPDATE stocks
			SET reserved = reserved - $1
			WHERE sku = $2`,
			item.Count, item.Sku,
		)
		if err != nil {
			return fmt.Errorf("cancel reservation: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PGXStocksRepository) ReserveRemove(ctx context.Context, order model.Order) error {
	tx, err := r.write.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer postgres.RollbackTx(ctx, tx)

	for _, item := range order.Items {
		_, err := tx.Exec(ctx,
			`UPDATE stocks
			SET reserved = reserved - $1,
			    total_count = total_count - $1
			WHERE sku = $2`,
			item.Count, item.Sku,
		)
		if err != nil {
			return fmt.Errorf("remove reservation: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PGXStocksRepository) GetAvailableCount(ctx context.Context, sku model.SKU) (uint32, error) {
	var available uint32
	err := r.read.QueryRow(ctx,
		`SELECT total_count - reserved
		FROM stocks
		WHERE sku = $1`,
		sku,
	).Scan(&available)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("SKU %d not found", sku)
		}
		return 0, fmt.Errorf("get available count: %w", err)
	}

	return available, nil
}

func (r *PGXStocksRepository) ReserveItems(ctx context.Context, order model.Order) error {
	return r.Reserve(ctx, order)
}

func (r *PGXStocksRepository) CancelReservation(ctx context.Context, order model.Order) error {
	return r.ReserveCancel(ctx, order)
}

func (r *PGXStocksRepository) RemoveReservation(ctx context.Context, order model.Order) error {
	return r.ReserveRemove(ctx, order)
}
