package shipping

import (
	"context"
	"fmt"
	"log"
	"time"

	shippingpb "github.com/ruandg/microservices-proto/golang/shipping"
	"github.com/bruza/microservices/order/internal/application/core/domain"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Adapter struct {
	shipping shippingpb.ShippingClient
}

func NewAdapter(shippingServiceUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	// Configure retry interceptor
	retryOpts := []grpc_retry.CallOption{
		grpc_retry.WithCodes(codes.Unavailable, codes.ResourceExhausted),
		grpc_retry.WithMax(5),
		grpc_retry.WithBackoff(grpc_retry.BackoffLinear(1 * time.Second)),
	}
	opts = append(opts, grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(retryOpts...)))

	conn, err := grpc.Dial(shippingServiceUrl, opts...)
	if err != nil {
		return nil, err
	}
	client := shippingpb.NewShippingClient(conn)
	return &Adapter{shipping: client}, nil
}

func (a *Adapter) CalculateShipping(order *domain.Order) (int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var items []*shippingpb.ShippingItem
	for _, item := range order.OrderItems {
		items = append(items, &shippingpb.ShippingItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	res, err := a.shipping.Create(ctx, &shippingpb.CreateShippingRequest{
		OrderId: order.ID,
		Items:   items,
	})
	if err != nil {
		st, ok := status.FromError(err)
		if ok {
			if st.Code() == codes.DeadlineExceeded {
				log.Printf("[shipping] calculate shipping failed: deadline exceeded for order %d", order.ID)
				return 0, err
			}
			return 0, status.New(codes.Internal, fmt.Sprintf("failed to calculate shipping: %v", err)).Err()
		}
		return 0, status.New(codes.Internal, fmt.Sprintf("failed to calculate shipping: %v", err)).Err()
	}

	return res.DeliveryDays, nil
}
