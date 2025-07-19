package clients

import (
	"context"
	"log"
	"route256/cart/internal/infra/http/metrics"
	"route256/cart/pkg/api/loms/v1"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	grpcstatus "google.golang.org/grpc/status"
)

type LomsClient struct {
	Conn   *grpc.ClientConn
	Client loms.LomsClient
}

func NewLomsClient(address string) (*LomsClient, error) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(metricsUnaryClientInterceptor),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	return &LomsClient{
		Client: loms.NewLomsClient(conn),
	}, nil
}

func metricsUnaryClientInterceptor(
	ctx context.Context,
	method string,
	req interface{},
	reply interface{},
	cc *grpc.ClientConn,
	invoker grpc.UnaryInvoker,
	opts ...grpc.CallOption,
) error {
	start := time.Now()
	err := invoker(ctx, method, req, reply, cc, opts...)
	duration := time.Since(start).Seconds()

	shortMethod := cleanGRPCMethod(method)

	st, _ := grpcstatus.FromError(err)
	code := int(st.Code())

	metrics.ObserveExternalRequest(cc.Target(), shortMethod, strconv.Itoa(code), duration)
	return err
}

func cleanGRPCMethod(full string) string {
	parts := strings.Split(full, "/")
	if len(parts) > 0 {
		return "/" + parts[len(parts)-1]
	}
	return full
}
