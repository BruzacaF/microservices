package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/bruza/microservices/order/internal/adapters/grpc/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type OrderClient interface {
	Create(ctx context.Context, in *pb.CreateOrderRequest, opts ...grpc.CallOption) (*pb.CreateOrderResponse, error)
}

type orderClient struct {
	cc grpc.ClientConnInterface
}

func NewOrderClient(cc grpc.ClientConnInterface) OrderClient {
	return &orderClient{cc}
}

func (c *orderClient) Create(ctx context.Context, in *pb.CreateOrderRequest, opts ...grpc.CallOption) (*pb.CreateOrderResponse, error) {
	out := new(pb.CreateOrderResponse)
	err := c.cc.Invoke(ctx, "/Order/Create", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	conn, err := grpc.Dial("localhost:3000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := NewOrderClient(conn)

	// Scenario 1: Product NOT in stock (should fail)
	fmt.Println("--- Test 1: Placing order with invalid product 'invalid_prod' ---")
	req1 := &pb.CreateOrderRequest{
		CostumerId: 123,
		OrderItems: []*pb.OrderItem{
			{ProductCode: "invalid_prod", UnitPrice: 10.0, Quantity: 2},
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	res1, err1 := client.Create(ctx, req1)
	cancel()
	if err1 != nil {
		fmt.Printf("Expected Failure: %v\n\n", err1)
	} else {
		fmt.Printf("Unexpected Success: Order ID %d\n\n", res1.OrderId)
	}

	// Scenario 2: Product IN stock (should succeed)
	fmt.Println("--- Test 2: Placing order with valid product 'prod_1' ---")
	req2 := &pb.CreateOrderRequest{
		CostumerId: 123,
		OrderItems: []*pb.OrderItem{
			{ProductCode: "prod_1", UnitPrice: 10.0, Quantity: 2},
		},
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	res2, err2 := client.Create(ctx, req2)
	cancel()
	if err2 != nil {
		fmt.Printf("Unexpected Failure: %v\n\n", err2)
	} else {
		fmt.Printf("Success: Order ID %d\n\n", res2.OrderId)
	}
}
