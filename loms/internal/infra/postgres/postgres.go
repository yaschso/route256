package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"route256/loms/internal/infra/config"
	"route256/loms/internal/infra/http/metrics"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InstrumentedPool struct {
	pool *pgxpool.Pool
	name string
}

type InstrumentedTx struct {
	pgx.Tx
	poolName  string
	startTime time.Time
}

func (ip *InstrumentedPool) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := ip.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &InstrumentedTx{
		Tx:        tx,
		poolName:  ip.name,
		startTime: time.Now(),
	}, nil
}

func (itx *InstrumentedTx) Commit(ctx context.Context) error {
	err := itx.Tx.Commit(ctx)
	return err
}

func (itx *InstrumentedTx) Rollback(ctx context.Context) error {
	err := itx.Tx.Rollback(ctx)
	return err
}

func (itx *InstrumentedTx) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	start := time.Now()
	tag, err := itx.Tx.Exec(ctx, sql, args...)
	metrics.ObserveDBRequest(getQueryType(sql), itx.poolName, time.Since(start).Seconds(), err)
	return tag, err
}

func (ip *InstrumentedPool) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	start := time.Now()
	tag, err := ip.pool.Exec(ctx, sql, args...)
	queryType := getQueryType(sql)
	metrics.ObserveDBRequest(queryType, ip.name, time.Since(start).Seconds(), err)
	return tag, err
}

func (itx *InstrumentedTx) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	start := time.Now()
	rows, err := itx.Tx.Query(ctx, sql, args...)
	metrics.ObserveDBRequest(getQueryType(sql), itx.poolName, time.Since(start).Seconds(), err)
	return rows, err
}

func (ip *InstrumentedPool) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	start := time.Now()
	rows, err := ip.pool.Query(ctx, sql, args...)
	queryType := getQueryType(sql)
	metrics.ObserveDBRequest(queryType, ip.name, time.Since(start).Seconds(), err)
	return rows, err
}

func (ip *InstrumentedPool) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	start := time.Now()
	row := ip.pool.QueryRow(ctx, sql, args...)
	return &instrumentedRow{
		Row:       row,
		queryType: getQueryType(sql),
		poolName:  ip.name,
		startTime: start,
	}
}
func (itx *InstrumentedTx) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	start := time.Now()
	row := itx.Tx.QueryRow(ctx, sql, args...)
	return &instrumentedRow{
		Row:       row,
		queryType: getQueryType(sql),
		poolName:  itx.poolName,
		startTime: start,
	}
}

type instrumentedRow struct {
	pgx.Row
	queryType string
	poolName  string
	startTime time.Time
}

func (ir *instrumentedRow) Scan(dest ...interface{}) error {
	err := ir.Row.Scan(dest...)
	metrics.ObserveDBRequest(ir.queryType, ir.poolName, time.Since(ir.startTime).Seconds(), err)
	return err
}

func getQueryType(sql string) string {

	sql = strings.ToLower(strings.TrimSpace(sql))

	if strings.Contains(sql, "outbox") {
		return sql + "outbox"
	}

	switch {
	case strings.HasPrefix(sql, "select"):
		return "select"
	case strings.HasPrefix(sql, "insert"):
		return "insert"
	case strings.HasPrefix(sql, "update"):
		return "update"
	case strings.HasPrefix(sql, "delete"):
		return "delete"
	default:
		return "other"
	}
}

func CreatePool(cfg config.Config) (*InstrumentedPool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.MasterDB.Username,
		cfg.MasterDB.Password,
		cfg.MasterDB.Host,
		cfg.MasterDB.Port,
		cfg.MasterDB.Database)

	pool, err := CreatePoolWithRetry(dsn, "write")
	if err != nil {
		return nil, fmt.Errorf("failed to create write pool: %w", err)
	}
	return pool, nil
}

func CreatePools(cfg config.Config) (*InstrumentedPool, *InstrumentedPool, error) {
	writeDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.MasterDB.Username,
		cfg.MasterDB.Password,
		cfg.MasterDB.Host,
		cfg.MasterDB.Port,
		cfg.MasterDB.Database)

	readDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.SlaveDB.Username,
		cfg.SlaveDB.Password,
		cfg.SlaveDB.Host,
		cfg.SlaveDB.Port,
		cfg.SlaveDB.Database)

	writePool, err := CreatePoolWithRetry(writeDSN, "write")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create write pool: %w", err)
	}

	readPool, err := CreatePoolWithRetry(readDSN, "read")
	if err != nil {
		writePool.pool.Close()
		return nil, nil, fmt.Errorf("failed to create read pool: %w", err)
	}

	return writePool, readPool, nil
}

func CreatePoolWithRetry(dsn string, poolName string) (*InstrumentedPool, error) {
	maxRetries := 3
	retryDelay := 5 * time.Second
	var pool *pgxpool.Pool
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempt %d/%d to connect to %s PostgreSQL", i+1, maxRetries, poolName)

		pool, lastErr = pgxpool.New(context.Background(), dsn)
		if lastErr != nil {
			log.Printf("Failed to create %s pool: %v", poolName, lastErr)
			time.Sleep(retryDelay)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if lastErr = pool.Ping(ctx); lastErr != nil {
			cancel()
			pool.Close()
			log.Printf("%s pool ping failed: %v", poolName, lastErr)
			time.Sleep(retryDelay)
			continue
		}
		cancel()

		log.Printf("Successfully connected to %s PostgreSQL pool", poolName)
		return &InstrumentedPool{pool: pool, name: poolName}, nil
	}

	if pool != nil {
		pool.Close()
	}
	return nil, fmt.Errorf("after %d attempts to connect to %s pool: %w", maxRetries, poolName, lastErr)
}

func RollbackTx(ctx context.Context, tx pgx.Tx) {
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		log.Printf("rollback transaction: %v", err)
	}
}

func (ip *InstrumentedPool) Close() {
	if ip != nil && ip.pool != nil {
		ip.pool.Close()
	}
}
