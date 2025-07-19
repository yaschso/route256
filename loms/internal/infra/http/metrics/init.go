package metrics

import "github.com/prometheus/client_golang/prometheus"

func Init() {
	prometheus.MustRegister(
		grpcDuration,
		grpcRequests,
		httpRequests,
		httpDuration,
		externalRequests,
		externalRequestDuration,
		DBRequestsTotal,
		DBRequestDuration,
		DBOutboxRequestsTotal,
		DBOutboxRequestDuration,
	)
}
