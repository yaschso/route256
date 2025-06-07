package main

import (
	"fmt"
	"log"
	"net"
	"route256/loms/internal/app/loms"
	order_repository "route256/loms/internal/domain/order/repository"
	stocks_repository "route256/loms/internal/domain/stocks/repository"
	loms_usecase "route256/loms/internal/service/loms"
	desc "route256/loms/pkg/api/loms/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	grpcPort = 50051
	//httpPort = 8081
)

func main() {
	orderRepo := order_repository.NewOrderRepository()
	stockRepo, err := stocks_repository.NewStocksRepository()
	if err != nil {
		log.Fatalf("failed to create stocks repository: %v", err)
	}

	useCase := loms_usecase.NewService(orderRepo, stockRepo)

	lomsService := loms.NewService(useCase)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)
	desc.RegisterLomsServer(grpcServer, lomsService)

	log.Printf("gRPC server started on port %d", grpcPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
