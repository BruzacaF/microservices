package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	shippingpb "github.com/ruandg/microservices-proto/golang/shipping"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	shippingpb.UnimplementedShippingServer
}

func (s *server) Create(ctx context.Context, req *shippingpb.CreateShippingRequest) (*shippingpb.CreateShippingResponse, error) {
	log.Printf("[shipping] calculating delivery time for order %d with %d item types", req.OrderId, len(req.Items))

	var totalItems int32
	for _, item := range req.Items {
		totalItems += item.Quantity
	}

	// Prazo mínimo de 1 dia, adicionando 1 dia a mais para cada 5 unidades totais
	deliveryDays := int32(1) + (totalItems / 5)

	log.Printf("[shipping] order %d total items %d -> delivery days: %d", req.OrderId, totalItems, deliveryDays)

	return &shippingpb.CreateShippingResponse{
		DeliveryDays: deliveryDays,
	}, nil
}

func getPort() string {
	if p := os.Getenv("SHIPPING_SERVICE_PORT"); p != "" {
		return p
	}
	return "50052"
}

func main() {
	port := getPort()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	shippingpb.RegisterShippingServer(grpcServer, &server{})
	reflection.Register(grpcServer)
	
	log.Printf("shipping server listening on :%s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
