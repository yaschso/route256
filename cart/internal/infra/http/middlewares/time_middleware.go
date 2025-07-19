package middlewares

import (
	"net/http"
	"route256/cart/internal/infra/http/metrics"
	"route256/cart/pkg/utils"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type TimerMiddleware struct {
	h http.Handler
}

func NewTimerMiddleware(h http.Handler) http.Handler {
	return &TimerMiddleware{h: h}
}

func (m *TimerMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	_, span := otel.Tracer("cart-service").Start(ctx, r.URL.Path)
	defer span.End()

	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
	)

	start := time.Now()

	sw := utils.NewStatusResponseWriter(w)
	m.h.ServeHTTP(sw, r)

	duration := time.Since(start).Seconds()
	metrics.ObserveHTTPRequest(r.Method, r.URL.Path, sw.Status(), duration)
}
