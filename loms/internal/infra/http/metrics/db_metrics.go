package metrics

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	DBRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_requests_total",
			Help: "Total number of database requests",
		},
		[]string{"type", "pool", "status"},
	)

	DBRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_request_duration_seconds",
			Help:    "Database request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"type", "pool"},
	)
)

// Метрики для outbox чтобы не засорять общую статистику
var (
	DBOutboxRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_outbox_requests_total",
			Help: "Total number of outbox table requests",
		},
		[]string{"operation", "status"},
	)

	DBOutboxRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_outbox_request_duration_seconds",
			Help:    "Outbox table request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

const SuccessStatus = "success"
const ErrorStatus = "error"

func ObserveDBRequest(queryType, poolName string, duration float64, err error) {
	if strings.Contains(strings.ToLower(queryType), "outbox") {
		status := SuccessStatus
		if err != nil {
			status = ErrorStatus
		}
		operation := getOutboxOperation(queryType)

		DBOutboxRequestsTotal.WithLabelValues(operation, status).Inc()
		DBOutboxRequestDuration.WithLabelValues(operation).Observe(duration)
		return
	}
	status := SuccessStatus
	if err != nil {
		status = ErrorStatus
	}

	DBRequestsTotal.WithLabelValues(queryType, poolName, status).Inc()

	DBRequestDuration.WithLabelValues(queryType, poolName).Observe(duration)
}

func getOutboxOperation(sql string) string {
	switch {
	case strings.HasPrefix(sql, "insert"):
		return "insert"
	case strings.HasPrefix(sql, "select"):
		return "select"
	case strings.HasPrefix(sql, "update"):
		return "update"
	default:
		return "other"
	}
}
