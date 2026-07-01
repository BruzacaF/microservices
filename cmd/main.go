package main

import (
	"log"

	"github.com/bruza/microservices/order/config"
	"github.com/bruza/microservices/order/internal/adapters/db"
	"github.com/bruza/microservices/order/internal/adapters/payment"
	"github.com/bruza/microservices/order/internal/adapters/shipping"
	"github.com/bruza/microservices/order/internal/adapters/grpc"
	"github.com/bruza/microservices/order/internal/application/core/api"
)

func main() {
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("Failed to connect to database. Error: %v", err)
	}
    
	paymentAdapter, err := payment.NewAdapter(config.GetPaymentServiceUrl())
	if err != nil {
		log.Fatalf("Failed to initialize payment stub. Error: %v", err)
	}

	shippingAdapter, err := shipping.NewAdapter(config.GetShippingServiceUrl())
	if err != nil {
		log.Fatalf("Failed to initialize shipping stub. Error: %v", err)
	}

	application := api.NewApplication(dbAdapter, paymentAdapter, shippingAdapter)
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}

