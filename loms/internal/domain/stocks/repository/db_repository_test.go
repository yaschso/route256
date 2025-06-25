package stocks_repository_test

import (
	"context"
	"reflect"
	"route256/loms/internal/domain/model"
	stocks_repository "route256/loms/internal/domain/stocks/repository"
	"route256/loms/internal/infra/postgres"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	ctx := context.Background()
	_, connStr, err := postgres.SetupTestPostgres(ctx)
	require.NoError(t, err)
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS stocks (
			sku BIGINT PRIMARY KEY,
			total_count INTEGER NOT NULL CHECK (total_count >= 0),
			reserved INTEGER NOT NULL CHECK (reserved >= 0 AND reserved <= total_count)
		);
		TRUNCATE TABLE stocks;
		INSERT INTO stocks (sku, total_count, reserved) VALUES
			(123, 100, 10),
			(456, 50, 0),
			(789, 200, 50);
	`)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

func TestPGXStocksRepository_GetBySKU(t *testing.T) {
	pool := setupTestDB(t)
	repo := stocks_repository.NewPgxStocksRepository(pool, pool)

	type args struct {
		ctx context.Context
		sku model.SKU
	}
	tests := []struct {
		name    string
		args    args
		want    *model.StockItem
		wantErr bool
	}{
		{
			name: "existing item",
			args: args{
				ctx: context.Background(),
				sku: 123,
			},
			want: &model.StockItem{
				SKU:        123,
				TotalCount: 100,
				Reserved:   10,
			},
			wantErr: false,
		},
		{
			name: "not found",
			args: args{
				ctx: context.Background(),
				sku: 999,
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetBySKU(tt.args.ctx, tt.args.sku)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBySKU() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetBySKU() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPGXStocksRepository_GetAvailableCount(t *testing.T) {
	pool := setupTestDB(t)
	repo := stocks_repository.NewPgxStocksRepository(pool, pool)

	type args struct {
		ctx context.Context
		sku model.SKU
	}
	tests := []struct {
		name    string
		args    args
		want    uint32
		wantErr bool
	}{
		{
			name: "available count for existing item",
			args: args{
				ctx: context.Background(),
				sku: 123,
			},
			want:    90, // 100 - 10
			wantErr: false,
		},
		{
			name: "not found",
			args: args{
				ctx: context.Background(),
				sku: 999,
			},
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetAvailableCount(tt.args.ctx, tt.args.sku)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAvailableCount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetAvailableCount() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPGXStocksRepository_Reserve(t *testing.T) {
	pool := setupTestDB(t)
	repo := stocks_repository.NewPgxStocksRepository(pool, pool)

	type args struct {
		ctx   context.Context
		order model.Order
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "successful reserve",
			args: args{
				ctx: context.Background(),
				order: model.Order{
					Items: []model.OrderItem{
						{Sku: 123, Count: 5},
						{Sku: 456, Count: 10},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "not enough stock",
			args: args{
				ctx: context.Background(),
				order: model.Order{
					Items: []model.OrderItem{
						{Sku: 123, Count: 1000},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "sku not found",
			args: args{
				ctx: context.Background(),
				order: model.Order{
					Items: []model.OrderItem{
						{Sku: 999, Count: 1},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Reserve(tt.args.ctx, tt.args.order)
			if (err != nil) != tt.wantErr {
				t.Errorf("Reserve() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPGXStocksRepository_ReserveCancel(t *testing.T) {
	pool := setupTestDB(t)
	repo := stocks_repository.NewPgxStocksRepository(pool, pool)

	type args struct {
		ctx   context.Context
		order model.Order
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "successful cancel",
			args: args{
				ctx: context.Background(),
				order: model.Order{
					Items: []model.OrderItem{
						{Sku: 123, Count: 5},
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.ReserveCancel(tt.args.ctx, tt.args.order)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReserveCancel() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPGXStocksRepository_ReserveRemove(t *testing.T) {
	pool := setupTestDB(t)
	repo := stocks_repository.NewPgxStocksRepository(pool, pool)

	type args struct {
		ctx   context.Context
		order model.Order
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "successful remove",
			args: args{
				ctx: context.Background(),
				order: model.Order{
					Items: []model.OrderItem{
						{Sku: 789, Count: 20},
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.ReserveRemove(tt.args.ctx, tt.args.order)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReserveRemove() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
