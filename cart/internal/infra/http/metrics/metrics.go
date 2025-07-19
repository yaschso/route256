package metrics

import (
	"regexp"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	externalRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "external_requests_total",
			Help: "Total number of external HTTP requests",
		},
		[]string{"host", "path"},
	)

	externalRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "external_request_duration_seconds",
			Help:    "Duration of external HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"host", "path", "status_code"},
	)
)

func ObserveExternalRequest(host, path, statusCode string, duration float64) {
	externalRequests.WithLabelValues(host, path).Inc()
	externalRequestDuration.WithLabelValues(host, path, statusCode).Observe(duration)
}

var (
	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of incoming HTTP requests",
		},
		[]string{"method", "path"},
	)

	httpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of incoming HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status_code"},
	)
)

func ObserveHTTPRequest(method, rawPath string, status int, duration float64) {
	path := CleanPath(rawPath)
	statusCode := strconv.Itoa(status)

	httpRequests.WithLabelValues(method, path).Inc()
	httpDuration.WithLabelValues(method, path, statusCode).Observe(duration)
}

func Init() {
	prometheus.MustRegister(
		httpRequests,
		httpDuration,
		externalRequests,
		externalRequestDuration,
	)
}

var numericPathParam = regexp.MustCompile(`/\d+`)

func CleanPath(path string) string {
	return numericPathParam.ReplaceAllString(path, "/{id}")
}
