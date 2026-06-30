package api

import (
	"fmt"

	"github.com/bruza/microservices/order/internal/application/core/domain"
	"github.com/bruza/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db      ports.DBPort
	payment ports.PaymentPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort) *Application {
	return &Application{
		db:      db,
		payment: payment,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	// validate total quantity of items (sum of quantities)
	var totalItems int32
	for _, oi := range order.OrderItems {
		totalItems += oi.Quantity
	}
	if totalItems > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "total item quantity exceeds limit of 50: %d", totalItems)
	}

	// initial save (Pending)
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	// attempt to charge
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		// mark canceled and persist
		order.Status = "Canceled"
		if saveErr := a.db.Save(&order); saveErr != nil {
			return domain.Order{}, fmt.Errorf("payment error: %v; additionally failed to update order status: %v", paymentErr, saveErr)
		}
		// propagate InvalidArgument from payment directly
		if status.Code(paymentErr) == codes.InvalidArgument {
			return domain.Order{}, paymentErr
		}
		// otherwise return internal error
		return domain.Order{}, status.Errorf(codes.Internal, "failed to charge: %v", paymentErr)
	}

	// success — update status to Paid
	order.Status = "Paid"
	if saveErr := a.db.Save(&order); saveErr != nil {
		return domain.Order{}, fmt.Errorf("payment succeeded but failed to update order status: %v", saveErr)
	}
	return order, nil
}
