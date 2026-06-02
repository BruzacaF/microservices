package pb

import (
	"context"

	"github.com/bruza/microservices/order/internal/application/core/domain"
)

type OrderServiceServer interface {
	Create(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error)
	mustEmbedUnimplementedOrderServer()
}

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
