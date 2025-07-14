package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"route256/notifier/internal/infra/config"
	"route256/notifier/internal/kafka"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.LoadConfig(os.Getenv("CONFIG_FILE"))
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			runConsumer(ctx, cfg, id)
		}(i)
	}

	wg.Wait()
	log.Println("All consumers stopped")
}

func runConsumer(ctx context.Context, cfg *config.Config, id int) {
	log.Printf("Starting consumer %d", id)

	consumer, err := kafka.NewOrderConsumer(
		[]string{cfg.Kafka.Brokers},
		cfg.Kafka.ConsumerGroup,
		[]string{cfg.Kafka.OrderTopic},
	)
	if err != nil {
		log.Printf("Consumer %d init failed: %v", id, err)
		return
	}
	defer consumer.Close()

	if err := consumer.Run(ctx); err != nil {
		log.Printf("Consumer %d stopped with error: %v", id, err)
	}
}
