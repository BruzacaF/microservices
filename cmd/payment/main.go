package main

import (
    "context"
    "fmt"
    "log"
    "net"
    "os"

    paymentpb "github.com/ruandg/microservices-proto/golang/payment"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/reflection"
    "google.golang.org/grpc/status"
)

type server struct {
    paymentpb.UnimplementedPaymentServer
}

func (s *server) Create(ctx context.Context, req *paymentpb.CreatePaymentRequest) (*paymentpb.CreatePaymentResponse, error) {
    if req.TotalPrice > 1000 {
        return nil, status.Errorf(codes.InvalidArgument, "Payment over 1000 is not allowed.")
    }
    // simple stub: always succeed and return PaymentId 1
    return &paymentpb.CreatePaymentResponse{PaymentId: 1}, nil
}

func getPort() string {
    if p := os.Getenv("PAYMENT_SERVICE_PORT"); p != "" {
        return p
    }
    return "50051"
}

func main() {
    port := getPort()
    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    grpcServer := grpc.NewServer()
    paymentpb.RegisterPaymentServer(grpcServer, &server{})
    reflection.Register(grpcServer)
    log.Printf("payment server listening on :%s", port)
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
