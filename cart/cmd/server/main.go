package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	app2 "route256/cart/internal/app"
	"syscall"
)

func main() {
	app, err := app2.NewApp(os.Getenv("CONFIG_FILE"))
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.ListenAndServe(ctx)
	}()

	select {
	case <-ctx.Done():
		log.Println("Получен сигнал завершения, завершаем приложение...")
	case err := <-errCh:
		if err != nil {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}
}
