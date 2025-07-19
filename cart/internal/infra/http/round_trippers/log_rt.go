package round_trippers

import (
	"net/http"
	"route256/cart/internal/infra/http/metrics"
	"strconv"
	"time"
)

type LogRoundTripper struct {
	rt http.RoundTripper
}

func NewLogRoundTripper(rt http.RoundTripper) http.RoundTripper {
	return &LogRoundTripper{rt: rt}
}

func (l *LogRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := l.rt.RoundTrip(r)

	host := r.URL.Host
	path := metrics.CleanPath(r.URL.Path)
	status := 200

	if resp != nil {
		status = resp.StatusCode
	}

	metrics.ObserveExternalRequest(host, path, strconv.Itoa(status), time.Since(start).Seconds())

	return resp, err
}
