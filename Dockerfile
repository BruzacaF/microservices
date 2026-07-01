FROM golang:1.25.8-alpine AS builder

WORKDIR /app

COPY microservices/go.mod microservices/go.sum* ./microservices/
COPY microservices-proto ./microservices-proto/

WORKDIR /app/microservices
RUN go mod download || true

COPY microservices/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /tmp/order ./cmd/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /tmp/payment ./cmd/payment/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /tmp/shipping ./cmd/shipping/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /tmp/order ./order
COPY --from=builder /tmp/payment ./payment
COPY --from=builder /tmp/shipping ./shipping

EXPOSE 3000 3001 50051 50052

CMD ["./order"]
