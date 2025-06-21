package stocks_repository

import (
	"context"
	"errors"
	"fmt"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/infra/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGXStocksRepository struct {
	write *pgxpool.Pool
	read  *pgxpool.Pool
}

func NewPgxStocksRepository(write, read *pgxpool.Pool) *PGXStocksRepository {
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

	for _, item := range order.Items {
		var available uint32
		err := tx.QueryRow(ctx,
			`SELECT total_count - reserved 
			FROM stocks 
			WHERE sku = $1 
			FOR UPDATE`,
			item.Sku,
		).Scan(&available)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("SKU %d not found in stock", item.Sku)
			}
			return fmt.Errorf("check stock: %w", err)
		}

		if available < item.Count {
			return fmt.Errorf("not enough stock for SKU %d (requested %d, available %d)",
				item.Sku, item.Count, available)
		}
	}

	for _, item := range order.Items {
		_, err := tx.Exec(ctx,
			`UPDATE stocks 
			SET reserved = reserved + $1 
			WHERE sku = $2`,
			item.Count, item.Sku,
		)
		if err != nil {
			return fmt.Errorf("reserve item: %w", err)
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
