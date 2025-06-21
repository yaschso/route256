package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"route256/loms/internal/infra/config"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreatePool(cfg config.Config) (*pgxpool.Pool, error) {
	masterDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.MasterDB.Username, cfg.MasterDB.Password, cfg.MasterDB.Host, cfg.MasterDB.Port, cfg.MasterDB.Database, "disable")

	println("Connecting to PostgreSQL at:", masterDSN)

	var masterPool *pgxpool.Pool
	var err error

	maxRetries := 3
	retryDelay := 5 * time.Second

	for i := 0; i < maxRetries; i++ {
		masterPool, err = pgxpool.New(context.Background(), masterDSN)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			pingErr := masterPool.Ping(ctx)
			if pingErr == nil {
				println("Successfully connected to PostgreSQL")
				return masterPool, nil
			}
			masterPool.Close()
			err = pingErr
		}

		if i < maxRetries-1 {
			println(fmt.Sprintf("Connection attempt %d/%d failed: %v. Retrying in %v...",
				i+1, maxRetries, err, retryDelay))
			time.Sleep(retryDelay)
		}
	}

	return nil, fmt.Errorf("after %d attempts, failed to create write pool: %w", maxRetries, err)
}

func CreatePools(cfg config.Config) (*pgxpool.Pool, *pgxpool.Pool, error) {
	masterDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.MasterDB.Username, cfg.MasterDB.Password, cfg.MasterDB.Host,
		cfg.MasterDB.Port, cfg.MasterDB.Database, "disable")
	replicaDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.SlaveDB.Username, cfg.SlaveDB.Password, cfg.SlaveDB.Host,
		cfg.SlaveDB.Port, cfg.SlaveDB.Database, "disable")

	maxRetries := 3
	retryDelay := 5 * time.Second
	var masterPool, replicaPool *pgxpool.Pool
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempt %d/%d to connect to PostgreSQL", i+1, maxRetries)

		masterPool, lastErr = pgxpool.New(context.Background(), masterDSN)
		if lastErr != nil {
			log.Printf("Failed to create master pool: %v", lastErr)
			time.Sleep(retryDelay)
			continue
		}

		replicaPool, lastErr = pgxpool.New(context.Background(), replicaDSN)
		if lastErr != nil {
			masterPool.Close()
			log.Printf("Failed to create replica pool: %v", lastErr)
			time.Sleep(retryDelay)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if lastErr = masterPool.Ping(ctx); lastErr != nil {
			cancel()
			masterPool.Close()
			replicaPool.Close()
			log.Printf("Master pool ping failed: %v", lastErr)
			time.Sleep(retryDelay)
			continue
		}
		cancel()

		ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
		if lastErr = replicaPool.Ping(ctx); lastErr != nil {
			cancel()
			masterPool.Close()
			replicaPool.Close()
			log.Printf("Replica pool ping failed: %v", lastErr)
			time.Sleep(retryDelay)
			continue
		}
		cancel()

		log.Println("Successfully connected to both master and replica PostgreSQL pools")
		return masterPool, replicaPool, nil
	}

	if masterPool != nil {
		masterPool.Close()
	}
	if replicaPool != nil {
		replicaPool.Close()
	}
	return nil, nil, fmt.Errorf("after %d attempts: %w", maxRetries, lastErr)
}

func RollbackTx(ctx context.Context, tx pgx.Tx) {
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		log.Printf("rollback transaction: %v", err)
	}
}
