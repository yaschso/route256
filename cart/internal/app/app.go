package app

import (
	"fmt"
	"net"
	"net/http"
	"route256/cart/internal/app/server"
	"route256/cart/internal/domain/carts/repository"
	"route256/cart/internal/domain/carts/service"
	product_service "route256/cart/internal/domain/products/service"
	"route256/cart/internal/infra/config"
	"route256/cart/internal/infra/http/middlewares"
	"route256/cart/internal/infra/http/round_trippers"
	"time"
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

func (app *App) ListenAndServe() error {
	address := fmt.Sprintf("%s:%s", app.config.Server.Host, app.config.Server.Port)

	l, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	fmt.Println("app bootstrap")

	return app.server.Serve(l)
}

func (app *App) bootstrapHandlers() http.Handler {

	transport := http.DefaultTransport
	transport = round_trippers.NewLogRoundTripper(transport)
	httpClient := http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	productService := product_service.NewProductService(
		httpClient,
		app.config.ProductService.Token,
		fmt.Sprintf("http://%s:%s", app.config.ProductService.Host, app.config.ProductService.Port),
	)

	cartRepository := repository.NewInMemoryRepository()
	reviewService := service.NewCartService(cartRepository, productService)

	s := server.NewServer(reviewService)

	mx := http.NewServeMux()
	mx.HandleFunc("POST /user/{user_id}/cart/{sku_id}", s.AddItemHandler)
	mx.HandleFunc("GET /user/{user_id}/cart", s.GetCartByUserIDHandler)
	mx.HandleFunc("DELETE /user/{user_id}/cart/{sku_id}", s.RemoveItemHandler)
	mx.HandleFunc("DELETE /user/{user_id}/cart", s.RemoveCartHandler)

	h := middlewares.NewTimerMiddleware(mx)

	return h
}
