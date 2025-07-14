package order_repository

import (
	"context"
	"route256/loms/internal/domain/model"
	"route256/loms/internal/domain/order/repository/mock"
	"route256/loms/internal/infra/postgres"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	ctx := context.Background()
	_, connStr, err := postgres.SetupTestPostgres(ctx)
	require.NoError(t, err)
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS order_statuses (
			id BIGSERIAL PRIMARY KEY,
			code VARCHAR(32) UNIQUE NOT NULL,
			response_code VARCHAR(32) UNIQUE NOT NULL,
			name VARCHAR(64) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);
		TRUNCATE TABLE order_statuses;
		INSERT INTO order_statuses (code, name, response_code) VALUES
			('new', 'Новый', 'new'),
			('awaiting_payment', 'Ожидает оплаты', 'awaiting payment'),
			('payed', 'Оплачен', 'payed'),
			('failed', 'Ошибка', 'failed'),
			('cancelled', 'Отменён', 'cancelled');
		CREATE TABLE IF NOT EXISTS orders (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL,
			status_id SMALLINT NOT NULL REFERENCES order_statuses(id),
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);
		TRUNCATE TABLE orders;
		CREATE TABLE IF NOT EXISTS order_items (
			order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
			sku BIGINT NOT NULL,
			item_count INTEGER NOT NULL,
			PRIMARY KEY (order_id, sku)
		);
		TRUNCATE TABLE order_items;
	`)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

func TestPGXOrderRepository_Create(t *testing.T) {
	ctx := context.Background()
	pool := setupTestDB(t)

	mc := minimock.NewController(t)
	mockOutbox := mock.NewOutboxRepositoryInterfaceMock(mc)
	mockOutbox.AddEventMock.Inspect(func(
		_ context.Context,
		_ pgx.Tx,
		topic string,
		key string,
		payload []byte,
	) {
		assert.Equal(t, "test_topic", topic)
		assert.NotEmpty(t, key)
		assert.NotEmpty(t, payload)
	}).Return(nil)
	mockOutbox.AddEventMock.Times(1)

	repo := NewPgxOrderRepository(pool, pool, mockOutbox, "test_topic")
	type args struct {
		userID int64
		items  []model.OrderItem
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
		prepare func()
		verify  func(t *testing.T, orderID model.OrderID)
	}{
		{
			name: "successful order creation",
			args: args{
				userID: 1,
				items: []model.OrderItem{
					{Sku: 123, Count: 2},
					{Sku: 456, Count: 1},
				},
			},
			wantErr: false,
			verify: func(t *testing.T, orderID model.OrderID) {
				var dbUserID int64
				var status string
				err := pool.QueryRow(ctx,
					`SELECT o.user_id, os.code 
					FROM orders o
					JOIN order_statuses os ON o.status_id = os.id
					WHERE o.id = $1`, orderID).
					Scan(&dbUserID, &status)
				require.NoError(t, err)
				assert.Equal(t, int64(1), dbUserID)
				assert.Equal(t, "new", status)

				rows, err := pool.Query(ctx,
					"SELECT sku, item_count FROM order_items WHERE order_id = $1", orderID)
				require.NoError(t, err)
				defer rows.Close()

				var dbItems []model.OrderItem
				for rows.Next() {
					var item model.OrderItem
					require.NoError(t, rows.Scan(&item.Sku, &item.Count))
					dbItems = append(dbItems, item)
				}
				assert.ElementsMatch(t, []model.OrderItem{
					{Sku: 123, Count: 2},
					{Sku: 456, Count: 1},
				}, dbItems)
			},
		},
		{
			name: "duplicate skus should fail",
			args: args{
				userID: 1,
				items: []model.OrderItem{
					{Sku: 123, Count: 1},
					{Sku: 123, Count: 1},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.prepare != nil {
				tt.prepare()
			}

			orderID, err := repo.Create(ctx, tt.args.userID, tt.args.items)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotZero(t, orderID)

			if tt.verify != nil {
				tt.verify(t, orderID)
			}
		})
	}
}

func TestPGXOrderRepository_GetByID(t *testing.T) {
	ctx := context.Background()
	pool := setupTestDB(t)

	mc := minimock.NewController(t)
	mockOutbox := mock.NewOutboxRepositoryInterfaceMock(mc)
	mockOutbox.AddEventMock.Return(nil)

	repo := NewPgxOrderRepository(pool, pool, mockOutbox, "test_topic")

	type args struct {
		orderID model.OrderID
	}
	tests := []struct {
		name    string
		args    args
		prepare func() model.OrderID
		want    *model.Order
		wantErr bool
	}{
		{
			name: "successful get order",
			prepare: func() model.OrderID {
				orderID, err := repo.Create(ctx, 1, []model.OrderItem{
					{Sku: 123, Count: 2},
					{Sku: 456, Count: 1},
				})
				require.NoError(t, err)
				return orderID
			},
			wantErr: false,
			want: &model.Order{
				UserID: 1,
				Status: "new",
				Items: []model.OrderItem{
					{Sku: 123, Count: 2},
					{Sku: 456, Count: 1},
				},
			},
		},
		{
			name: "order not found",
			args: args{
				orderID: 999999,
			},
			wantErr: true,
		},
		{
			name: "empty order items",
			prepare: func() model.OrderID {
				orderID, err := repo.Create(ctx, 1, []model.OrderItem{})
				require.NoError(t, err)
				return orderID
			},
			wantErr: false,
			want: &model.Order{
				UserID: 1,
				Status: "new",
				Items:  []model.OrderItem{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var orderID model.OrderID
			if tt.prepare != nil {
				orderID = tt.prepare()
				tt.args.orderID = orderID
			}

			got, err := repo.GetByID(ctx, tt.args.orderID)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "not found")
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.args.orderID, got.ID)
			assert.Equal(t, tt.want.UserID, got.UserID)
			assert.Equal(t, tt.want.Status, got.Status)
			assert.ElementsMatch(t, tt.want.Items, got.Items)
		})
	}
}

func TestPGXOrderRepository_SetStatus(t *testing.T) {
	ctx := context.Background()
	pool := setupTestDB(t)

	mc := minimock.NewController(t)
	mockOutbox := mock.NewOutboxRepositoryInterfaceMock(mc)
	mockOutbox.AddEventMock.Inspect(func(
		_ context.Context,
		_ pgx.Tx,
		topic string,
		key string,
		payload []byte,
	) {
		assert.Equal(t, "test_topic", topic)
		assert.NotEmpty(t, key)
		assert.NotEmpty(t, payload)
	}).Return(nil)

	repo := NewPgxOrderRepository(pool, pool, mockOutbox, "test_topic")

	type args struct {
		orderID    model.OrderID
		statusCode string
	}
	tests := []struct {
		name    string
		args    args
		prepare func() model.OrderID
		wantErr bool
		verify  func(t *testing.T, orderID model.OrderID)
	}{
		{
			name: "successful status update",
			prepare: func() model.OrderID {
				orderID, err := repo.Create(ctx, 1, []model.OrderItem{{Sku: 123, Count: 1}})
				require.NoError(t, err)
				return orderID
			},
			args: args{
				statusCode: "payed",
			},
			wantErr: false,
			verify: func(t *testing.T, orderID model.OrderID) {
				var status string
				err := pool.QueryRow(ctx,
					`SELECT os.code 
					FROM orders o
					JOIN order_statuses os ON o.status_id = os.id
					WHERE o.id = $1`, orderID).
					Scan(&status)
				require.NoError(t, err)
				assert.Equal(t, "payed", status)
			},
		},
		{
			name: "update non-existent order",
			args: args{
				orderID:    999999,
				statusCode: "payed",
			},
			wantErr: true,
		},
		{
			name: "update with invalid status",
			prepare: func() model.OrderID {
				orderID, err := repo.Create(ctx, 1, []model.OrderItem{{Sku: 123, Count: 1}})
				require.NoError(t, err)
				return orderID
			},
			args: args{
				statusCode: "invalid_status",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var orderID model.OrderID
			if tt.prepare != nil {
				orderID = tt.prepare()
				tt.args.orderID = orderID
			}

			err := repo.SetStatus(ctx, tt.args.orderID, tt.args.statusCode)

			if tt.wantErr {
				require.Error(t, err)
				if tt.args.orderID == 999999 {
					assert.Contains(t, err.Error(), "not found")
				}
				return
			}

			require.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, orderID)
			}
		})
	}
}
