package payment

import (
    "context"
    "fmt"
    "log"
    "time"

    paymentpb "github.com/ruandg/microservices-proto/golang/payment"
    "github.com/bruza/microservices/order/internal/application/core/domain"
    grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Adapter struct {
    payment paymentpb.PaymentClient
}

func NewAdapter(paymentServiceUrl string) (*Adapter, error) {
    var opts []grpc.DialOption
    opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
    
    // Configure retry interceptor
    retryOpts := []grpc_retry.CallOption{
        grpc_retry.WithCodes(codes.Unavailable, codes.ResourceExhausted),
        grpc_retry.WithMax(5),
        grpc_retry.WithBackoff(grpc_retry.BackoffLinear(1 * time.Second)),
    }
    opts = append(opts, grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(retryOpts...)))

    conn, err := grpc.Dial(paymentServiceUrl, opts...)
    if err != nil {
        return nil, err
    }
    client := paymentpb.NewPaymentClient(conn)
    return &Adapter{payment: client}, nil
}

func (a *Adapter) Charge(order *domain.Order) error {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    _, err := a.payment.Create(ctx, &paymentpb.CreatePaymentRequest{
        UserId:     order.CustomerID,
        OrderId:    order.ID,
        TotalPrice: order.TotalPrice(),
    })
    if err == nil {
        return nil
    }

    st, ok := status.FromError(err)
    if ok {
        if st.Code() == codes.DeadlineExceeded {
            log.Printf("[payment] charge failed: deadline exceeded for order %d", order.ID)
            return err
        }
        if st.Code() == codes.InvalidArgument {
            return err
        }
        return status.New(codes.Internal, fmt.Sprintf("failed to charge: %v", err)).Err()
    }
    return status.New(codes.Internal, fmt.Sprintf("failed to charge: %v", err)).Err()
}

