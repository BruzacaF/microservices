package db

import (
	"fmt"

	"github.com/bruza/microservices/order/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	CustomerID int64
	Status     string
	OrderItems []OrderItem
}

type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint
}

type Stock struct {
	gorm.Model
	ProductCode string `gorm:"type:varchar(255);uniqueIndex"`
	Quantity    int32
}

type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}
	err := db.AutoMigrate(&Order{}, &OrderItem{}, &Stock{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	// seed initial stock if empty
	var count int64
	db.Model(&Stock{}).Count(&count)
	if count == 0 {
		initialStock := []Stock{
			{ProductCode: "prod_1", Quantity: 100},
			{ProductCode: "prod_2", Quantity: 50},
			{ProductCode: "prod_3", Quantity: 200},
		}
		for _, s := range initialStock {
			db.Create(&s)
		}
	}

	return &Adapter{db: db}, nil
}

func (a Adapter) Get(id string) (domain.Order, error) {
	var orderEntity Order
	res := a.db.First(&orderEntity, id)
	var orderItems []domain.OrderItem
	for _, orderItem := range orderEntity.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}
	order := domain.Order{
		ID:         int64(orderEntity.ID),
		CustomerID: orderEntity.CustomerID,
		Status:     orderEntity.Status,
		OrderItems: orderItems,
		CreatedAt:  orderEntity.CreatedAt.UnixNano(),
	}
	return order, res.Error
}

func (a Adapter) Save(order *domain.Order) error {
	var orderItems []OrderItem
	for _, orderItem := range order.OrderItems {
		orderItems = append(orderItems, OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}
	orderModel := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: orderItems,
	}

	// if order.ID is set, perform update; otherwise create
	if order.ID != 0 {
		var existingOrder Order
		if err := a.db.First(&existingOrder, order.ID).Error; err != nil {
			return err
		}
		existingOrder.Status = order.Status
		res := a.db.Save(&existingOrder)
		return res.Error
	}

	res := a.db.Create(&orderModel)
	if res.Error == nil {
		order.ID = int64(orderModel.ID)
	}
	return res.Error
}

func (a Adapter) CheckStock(productCode string) (bool, error) {
	var stockEntity Stock
	res := a.db.Where("product_code = ?", productCode).First(&stockEntity)
	if res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, res.Error
	}
	return true, nil
}
