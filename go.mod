module github.com/bruza/microservices/order

go 1.25.8

require (
	google.golang.org/grpc v1.81.1
	google.golang.org/protobuf v1.36.11 // indirect
	gorm.io/driver/mysql v1.5.4
	gorm.io/gorm v1.25.7-0.20240204074919-46816ad31dde
)

require (
	github.com/go-sql-driver/mysql v1.7.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
)

require github.com/ruandg/microservices-proto/golang/payment v0.0.0-00010101000000-000000000000
require github.com/ruandg/microservices-proto/golang/shipping v0.0.0-00010101000000-000000000000

require (
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.3 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260610212136-7ab31c22f7ad // indirect
)

replace github.com/ruandg/microservices-proto/golang/payment => ../microservices-proto/golang/payment
replace github.com/ruandg/microservices-proto/golang/shipping => ../microservices-proto/golang/shipping
