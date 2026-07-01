FROM golang:1.25.8-alpine AS builder

WORKDIR /app

COPY microservices/go.mod microservices/go.sum* ./microservices/
COPY microservices-proto ./microservices-proto/

WORKDIR /app/microservices
RUN go mod download || true

COPY microservices/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /tmp/order ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /tmp/order ./order

EXPOSE 3000

CMD ["./order"]
