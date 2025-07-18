package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"route256/loms/internal/app/loms"
	order_repository "route256/loms/internal/domain/order/repository"
	stocks_repository "route256/loms/internal/domain/stocks/repository"
	"route256/loms/internal/infra/config"
	"route256/loms/internal/infra/http/metrics"
	"route256/loms/internal/infra/kafka"
	"route256/loms/internal/infra/postgres"
	"route256/loms/internal/mw"
	loms_usecase "route256/loms/internal/service/loms"
	"route256/loms/internal/service/outbox"
	desc "route256/loms/pkg/api/loms/v1"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/credentials/insecure"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	c, err := config.LoadConfig(os.Getenv("CONFIG_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	metrics.Init()

	kafkaProducer, err := kafka.NewAsyncProducer([]string{c.Kafka.Brokers}, c.Kafka.OrderTopic)
	if err != nil {
		println(fmt.Sprintf("Failed to create Kafka producer: %v", err))
	}
	defer kafkaProducer.Close()
	println("kafka producer created")

	writePool, err := postgres.CreatePool(*c)
	if err != nil {
		log.Fatal(err)
	}
	println("write pool created")

	readPoolMaster, err := postgres.CreatePool(*c)
	if err != nil {
		log.Fatal(err)
	}
	println("read pool created")

	outboxRepo := order_repository.NewOutboxRepository(writePool)
	orderRepo := order_repository.NewPgxOrderRepository(writePool, readPoolMaster, outboxRepo, c.Kafka.OrderTopic)

	stockRepo := stocks_repository.NewPgxStocksRepository(writePool, readPoolMaster)

	useCase := loms_usecase.NewService(orderRepo, stockRepo)

	lomsService := loms.NewService(useCase, kafkaProducer)

	dispatcher := outbox.NewDispatcher(
		outboxRepo,
		*kafkaProducer,
		1*time.Second,
		100,
	)
	go dispatcher.Run(context.Background())

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", c.Server.GRPCPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			mw.Validate,
			metrics.UnaryServerInterceptor(),
		),
	)
	reflection.Register(grpcServer)
	desc.RegisterLomsServer(grpcServer, lomsService)

	log.Printf("gRPC server started on port %s", c.Server.GRPCPort)
	go func() {
		if err = grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	conn, err := grpc.NewClient(
		fmt.Sprintf(":%s", c.Server.GRPCPort),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalln("Failed to deal:", err)
	}

	gwmux := runtime.NewServeMux()
	if err = desc.RegisterLomsHandler(context.Background(), gwmux, conn); err != nil {
		log.Fatalln("Failed to register gateway:", err)
	}

	rootMux := http.NewServeMux()
	rootMux.Handle("/", mw.NewTimerMiddleware(gwmux))
	rootMux.Handle("/metrics", promhttp.Handler())

	gwServer := &http.Server{
		Addr:              fmt.Sprintf(":%s", c.Server.HTTPPort),
		Handler:           rootMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Serving gRPC-Gateway on %s\n", gwServer.Addr)
	log.Fatalln(gwServer.ListenAndServe())
}
