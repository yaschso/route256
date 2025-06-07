package main

import (
	"context"
	"fmt"
	"log"
	"route256/loms/pkg/api/loms/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(":50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	client := loms.NewLomsClient(conn)

	ctx := context.Background()

	info, err := client.StocksInfo(ctx, &loms.StocksInfoRequest{
		Sku: 1076963,
	})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info)

	info1, err := client.OrderCreate(ctx, &loms.OrderCreateRequest{
		UserId: 31337,
		Items: []*loms.OrderItem{
			{
				Sku:   1076963,
				Count: 3,
			},
			{
				Sku:   135717466,
				Count: 2,
			},
		},
	})
	if err != nil {
		log.Fatalf("client.OrderCreate: %v", err)
	}
	fmt.Println(info1)

	info, err = client.StocksInfo(ctx, &loms.StocksInfoRequest{
		Sku: 1076963,
	})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info)

	info2, err := client.OrderInfo(ctx, &loms.OrderInfoRequest{OrderId: 1})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info2)

	info3, err := client.OrderPay(ctx, &loms.OrderPayRequest{OrderId: 1})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info3)

	info2, err = client.OrderInfo(ctx, &loms.OrderInfoRequest{OrderId: 1})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info2)

	info, err = client.StocksInfo(ctx, &loms.StocksInfoRequest{
		Sku: 1076963,
	})
	if err != nil {
		log.Fatalf("client.StocksInfo: %v", err)
	}
	fmt.Println(info)
}
