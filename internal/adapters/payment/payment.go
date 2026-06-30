package payment

import (
    "context"

    paymentpb "github.com/ruandg/microservices-proto/golang/payment"
    "github.com/bruza/microservices/order/internal/application/core/domain"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "fmt"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Adapter struct {
    payment paymentpb.PaymentClient
}

func NewAdapter(paymentServiceUrl string) (*Adapter, error) {
    var opts []grpc.DialOption
    opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
    conn, err := grpc.Dial(paymentServiceUrl, opts...)
    if err != nil {
        return nil, err
    }
    client := paymentpb.NewPaymentClient(conn)
    return &Adapter{payment: client}, nil
}

func (a *Adapter) Charge(order *domain.Order) error {
    _, err := a.payment.Create(context.Background(), &paymentpb.CreatePaymentRequest{
        UserId:     order.CustomerID,
        OrderId:    order.ID,
        TotalPrice: order.TotalPrice(),
    })
    if err == nil {
        return nil
    }
    // if the underlying error is a gRPC status, preserve InvalidArgument, otherwise wrap as Internal
    st, ok := status.FromError(err)
    if ok {
        if st.Code() == codes.InvalidArgument {
            return err
        }
        return status.New(codes.Internal, fmt.Sprintf("failed to charge: %v", err)).Err()
    }
    return status.New(codes.Internal, fmt.Sprintf("failed to charge: %v", err)).Err()
}
