package metrics

import (
	"context"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	grpcRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_server_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"host", "path"},
	)

	grpcDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_server_request_duration_seconds",
			Help:    "gRPC request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"host", "path", "status_code"},
	)
)

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		host := "unknown"
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if hosts := md.Get(":authority"); len(hosts) > 0 {
				host = hosts[0]
			}
		}
		path := cleanGRPCMethod(info.FullMethod)
		resp, err := handler(ctx, req)
		st, _ := status.FromError(err)
		statusCode := st.Code()

		grpcRequests.WithLabelValues(host, path).Inc()
		grpcDuration.WithLabelValues(
			host,
			path,
			strconv.Itoa(int(statusCode)),
		).Observe(time.Since(start).Seconds())

		return resp, err
	}
}

func cleanGRPCMethod(full string) string {
	parts := strings.Split(full, "/")
	if len(parts) > 0 {
		return "/" + parts[len(parts)-1]
	}
	return full
}
