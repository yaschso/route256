package middlewares

import (
	"net/http"
	"route256/cart/internal/infra/http/metrics"
	"route256/cart/pkg/utils"
	"time"
)

type TimerMiddleware struct {
	h http.Handler
}

func NewTimerMiddleware(h http.Handler) http.Handler {
	return &TimerMiddleware{h: h}
}

func (m *TimerMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	sw := utils.NewStatusResponseWriter(w)
	m.h.ServeHTTP(sw, r)

	duration := time.Since(start).Seconds()
	metrics.ObserveHTTPRequest(r.Method, r.URL.Path, sw.Status(), duration)
}
