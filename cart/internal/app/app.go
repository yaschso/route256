package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"route256/cart/internal/app/server"
	"route256/cart/internal/clients"
	"route256/cart/internal/domain/carts/repository"
	"route256/cart/internal/domain/carts/service"
	product_service "route256/cart/internal/domain/products/service"
	"route256/cart/internal/infra/config"
	"route256/cart/internal/infra/http/metrics"
	"route256/cart/internal/infra/http/middlewares"
	"route256/cart/internal/infra/http/round_trippers"
	"route256/cart/pkg/logger"
	"route256/cart/pkg/tracer"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type App struct {
	config *config.Config
	server http.Server
}

func NewApp(configPath string) (*App, error) {
	c, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("config.LoadConfig: %w", err)
	}

	app := &App{config: c}
	app.server.Handler = app.bootstrapHandlers()

	return app, nil
}

func (app *App) ListenAndServe(ctx context.Context) error {
	address := fmt.Sprintf("%s:%s", app.config.Server.Host, app.config.Server.Port)

	l, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- app.server.Serve(l)
	}()

	collectorURL := fmt.Sprintf("%s:%s", app.config.Jaeger.Host, app.config.Jaeger.Port)
	tp, err := tracer.NewTracerProvider(ctx, "cart-service", collectorURL)
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := tp.Shutdown(ctx); err != nil {
			panic(err)
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return app.server.Shutdown(shutdownCtx)
	case err := <-serverErrCh:
		return err
	}
}

func (app *App) bootstrapHandlers() http.Handler {

	metrics.Init()
	transport := http.DefaultTransport
	transport = round_trippers.NewLogRoundTripper(transport)
	transport = otelhttp.NewTransport(transport)

	httpClient := http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	productService := product_service.NewProductService(
		httpClient,
		app.config.ProductService.Token,
		fmt.Sprintf("http://%s:%s", app.config.ProductService.Host, app.config.ProductService.Port),
	)

	lomsClient, err := clients.NewLomsClient(
		fmt.Sprintf("%s:%s", app.config.LomsService.Host, app.config.LomsService.Port),
	)
	if err != nil {
		panic(fmt.Errorf("failed to init LOMS client: %w", err))
	}

	cartRepository := repository.NewInMemoryRepository()
	cartService := service.NewCartService(cartRepository, productService, lomsClient.Client)

	l := logger.With("service", "cart")
	s := server.NewServer(cartService, l)

	mx := http.NewServeMux()
	mx.HandleFunc("POST /user/{user_id}/cart/{sku_id}", s.AddItemHandler)
	mx.HandleFunc("GET /user/{user_id}/cart", s.GetCartByUserIDHandler)
	mx.HandleFunc("DELETE /user/{user_id}/cart/{sku_id}", s.RemoveItemHandler)
	mx.HandleFunc("DELETE /user/{user_id}/cart", s.RemoveCartHandler)
	mx.HandleFunc("POST /checkout/{user_id}", s.CheckoutHandler)
	mx.Handle("/metrics", promhttp.Handler())

	h := middlewares.NewTimerMiddleware(mx)

	return h
}
