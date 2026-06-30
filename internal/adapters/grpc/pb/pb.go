package pb

import (
	"context"
	"google.golang.org/grpc"

	"github.com/bruza/microservices/order/internal/application/core/domain"
)

// OrderServer is the server API for Order service.
type OrderServer interface {
	Create(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error)
	mustEmbedUnimplementedOrderServer()
}

// UnimplementedOrderServer must be embedded to have forward compatible implementations.
type UnimplementedOrderServer struct{}

func (UnimplementedOrderServer) Create(context.Context, *CreateOrderRequest) (*CreateOrderResponse, error) {
	return nil, nil
}

func (UnimplementedOrderServer) mustEmbedUnimplementedOrderServer() {}

type CreateOrderRequest struct {
	CostumerId int32
	OrderItems []*OrderItem
	TotalPrice float32
}

type OrderItem struct {
	ProductCode string
	UnitPrice   float32
	Quantity    int32
}

type CreateOrderResponse struct {
	OrderId int32
}

func NewOrderItemFromDomain(oi domain.OrderItem) *OrderItem {
	return &OrderItem{
		ProductCode: oi.ProductCode,
		UnitPrice:   oi.UnitPrice,
		Quantity:    oi.Quantity,
	}
}

func NewCreateOrderRequest(customerId int32, items []*OrderItem, totalPrice float32) *CreateOrderRequest {
	return &CreateOrderRequest{
		CostumerId: customerId,
		OrderItems: items,
		TotalPrice: totalPrice,
	}
}

func NewCreateOrderResponse(orderId int32) *CreateOrderResponse {
	return &CreateOrderResponse{
		OrderId: orderId,
	}
}

// RegisterOrderServer registers the Order service with the given gRPC server.
func RegisterOrderServer(s grpc.ServiceRegistrar, srv OrderServer) {
	s.RegisterService(&Order_ServiceDesc, srv)
}

var Order_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "Order",
	HandlerType: (*OrderServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Create",
			Handler:    _Order_Create_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "order/order.proto",
}

func _Order_Create_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateOrderRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OrderServer).Create(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/Order/Create"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OrderServer).Create(ctx, req.(*CreateOrderRequest))
	}
	return interceptor(ctx, in, info, handler)
}
