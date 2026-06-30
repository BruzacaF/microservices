# gRPC Microservices - Order Service

Um projeto de microsserviço implementado em Go usando gRPC e arquitetura hexagonal. O serviço gerencia pedidos de e-commerce, persistindo dados em MySQL.

## 🏗️ Arquitetura

O projeto utiliza **arquitetura hexagonal** (ports & adapters):

```
┌─────────────────────────────────────────┐
│       Camada de Adaptadores             │
│  ┌──────────────┐  ┌──────────────┐    │
│  │ gRPC Server  │  │ DB (MySQL)   │    │
│  └──────┬───────┘  └──────┬───────┘    │
└─────────┼──────────────────┼────────────┘
          │                  │
    ┌─────▼──────────────────▼────┐
    │     Núcleo da Aplicação      │
    │  ┌──────────────────────┐    │
    │  │ Business Logic (API) │    │
    │  └──────────────────────┘    │
    └──────────────────────────────┘
```

## 📋 Estrutura do Projeto

```
.
├── cmd/
│   └── main.go                 # Ponto de entrada da aplicação
├── config/
│   └── config.go               # Gerenciamento de variáveis de ambiente
├── internal/
│   ├── adapters/
│   │   ├── db/
│   │   │   └── db.go           # Adaptador MySQL com GORM
│   │   └── grpc/
│   │       ├── pb/
│   │       │   └── pb.go       # Protobuf gerado
│   │       └── server.go       # Servidor gRPC
│   ├── application/
│   │   └── core/
│   │       ├── api/
│   │       │   └── api.go      # Lógica de negócio
│   │       └── domain/
│   │           └── order.go    # Entidades de domínio
│   └── ports/
│       ├── api_port.go         # Interface do serviço
│       └── db_port.go          # Interface do banco
├── microservices-proto/        # Definições protobuf

## Protobuf generation

To generate the Go stubs for the `payment` proto, run the script included in the `microservices-proto` folder.

On Unix / Git Bash:

```bash
cd microservices-proto
./run_proto.sh
```

On Windows PowerShell:

```powershell
cd microservices-proto
.\run_proto.ps1
```

Alternatively you can call `protoc` directly:

```bash
protoc --proto_path=./microservices-proto --go_out=./microservices-proto/golang --go-grpc_out=./microservices-proto/golang microservices-proto/payment/payment.proto
```

After generating the stubs, in the `microservices` module run:

```bash
cd microservices
go mod tidy
go build ./...
```

│   └── order/
│       └── order.proto
├── go.mod                      # Dependências do projeto
├── main.go                     # Versão simplificada
└── README.md                   # Este arquivo
```

## 🚀 Quickstart

### 1. Pré-requisitos

- **Go 1.21+** - https://golang.org/dl/
- **Docker** - Para executar MySQL
- **grpcurl** (opcional) - Para testar via CLI

### 2. Clonar o Repositório

```bash
git clone https://github.com/BruzacaF/microservices.git
cd microservices
```

### 3. Instalar Dependências

```bash
go mod download
go mod tidy
```

### 4. Iniciar MySQL com Docker

```bash
docker run -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=minhasenha \
  -e MYSQL_DATABASE=order \
  -d mysql:latest
```

### 5. Executar o Serviço

```bash
export DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order"
export APPLICATION_PORT=3000
export ENV=development

go run cmd/main.go
```

## 🧪 Testando o Serviço

### Usando grpcurl

```bash
grpcurl -d '{
  "costumer_id": 123,
  "order_items": [
    {
      "product_code": "PROD001",
      "quantity": 2,
      "unit_price": 29.99
    }
  ],
  "total_price": 59.98
}' -plaintext localhost:3000 Order/Create
```

## 📚 Endpoints

### Order.Create
Cria um novo pedido com itens.

## 🚀 Deploy

### Docker

```bash
docker build -t order-service .
docker run -p 3000:3000 \
  -e DATA_SOURCE_URL="mysql-url" \
  -e APPLICATION_PORT=3000 \
  order-service
```

## 📝 Licença

Este projeto é fornecido para fins educacionais.
