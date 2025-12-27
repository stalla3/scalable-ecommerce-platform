# Scalable E-Commerce Platform

A production-grade, microservices-based E-Commerce Platform built with Go, gRPC, Kubernetes, and AWS EKS.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Clients                               │
└────────────────────┬────────────────────────────────────────┘
                     │
                     │ HTTPS/REST
                     │
         ┌───────────▼────────────┐
         │     API Gateway        │
         │   (REST Interface)     │
         └───────────┬────────────┘
                     │
        ┌────────────┼────────────┐
        │            │            │
        │   gRPC     │   gRPC     │   gRPC
        │            │            │
┌───────▼─────┐ ┌───▼──────┐ ┌───▼──────┐ ┌──────────┐
│   Product   │ │   Cart   │ │  Order   │ │ Payment  │
│   Service   │ │  Service │ │ Service  │ │ Service  │
└───────┬─────┘ └───┬──────┘ └───┬──────┘ └──────────┘
        │           │            │
        │           │            │
   ┌────▼────┐  ┌───▼───┐  ┌────▼────┐
   │PostgreSQL│  │ Redis │  │PostgreSQL│
   │ + Redis  │  │       │  │         │
   └──────────┘  └───────┘  └─────────┘
```

## Services

### 1. Product Service
- **Responsibility**: Product catalog management
- **Protocol**: gRPC
- **Database**: PostgreSQL
- **Cache**: Redis (cache-aside pattern)
- **Endpoints**:
  - CreateProduct
  - GetProduct
  - ListProducts
  - UpdateProduct
  - DeleteProduct

### 2. Cart Service
- **Responsibility**: Shopping cart management
- **Protocol**: gRPC
- **Storage**: Redis (with TTL)
- **Endpoints**:
  - AddItem
  - RemoveItem
  - GetCart
  - UpdateItemQuantity
  - ClearCart

### 3. Order Service
- **Responsibility**: Order processing
- **Protocol**: gRPC
- **Database**: PostgreSQL
- **Endpoints**:
  - CreateOrder
  - GetOrder
  - ListOrders
  - CancelOrder

### 4. Payment Service
- **Responsibility**: Payment processing (mock)
- **Protocol**: gRPC
- **Endpoints**:
  - ProcessPayment
  - GetPaymentStatus
  - RefundPayment

### 5. API Gateway
- **Responsibility**: Single entry point, routing, auth, rate limiting
- **Protocol**: REST
- **Features**:
  - JWT authentication (stub)
  - Rate limiting
  - Request routing to backend services

## Technology Stack

- **Language**: Go 1.21+
- **Inter-service Communication**: gRPC
- **External API**: REST (via API Gateway)
- **Databases**: PostgreSQL (per service)
- **Caching**: Redis
- **Containerization**: Docker
- **Orchestration**: Kubernetes
- **Cloud**: AWS EKS
- **Infrastructure as Code**: Terraform
- **CI/CD**: GitHub Actions

## Project Structure

```
ecommerce-platform/
├── services/
│   ├── product-service/
│   ├── cart-service/
│   ├── order-service/
│   └── payment-service/
├── api-gateway/
├── proto/
│   ├── product.proto
│   ├── cart.proto
│   ├── order.proto
│   └── payment.proto
├── k8s/
│   ├── product-service/
│   ├── cart-service/
│   ├── order-service/
│   ├── payment-service/
│   └── api-gateway/
├── terraform/
│   ├── main.tf
│   ├── vpc.tf
│   ├── eks.tf
│   └── variables.tf
├── .github/
│   └── workflows/
│       └── ci-cd.yml
├── docker-compose.yml
└── README.md
```

## Proto File Generation

Before building services, you need to generate Go code from proto files:

```bash
# Install protoc and Go plugins
# macOS
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Linux
# Follow instructions at https://grpc.io/docs/protoc-installation/

# Generate Go code for all proto files
cd proto
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       product.proto cart.proto order.proto payment.proto
```

Note: Each service should copy or vendor the generated proto code. In production, consider using a shared proto repository or module.

## Local Development

### Prerequisites
- Go 1.21+
- Docker & Docker Compose
- Protocol Buffers compiler (protoc)
- Make (optional, for convenience)

### Running Locally

1. **Start infrastructure services**:
```bash
docker-compose up -d postgres-product postgres-order redis
```

2. **Run database migrations**:
```bash
cd services/product-service && go run cmd/migrate/main.go
cd services/order-service && go run cmd/migrate/main.go
```

3. **Start services** (in separate terminals):
```bash
# Product Service
cd services/product-service && go run cmd/server/main.go

# Cart Service
cd services/cart-service && go run cmd/server/main.go

# Order Service
cd services/order-service && go run cmd/server/main.go

# Payment Service
cd services/payment-service && go run cmd/server/main.go

# API Gateway
cd api-gateway && go run cmd/server/main.go
```

Or use docker-compose for all services:
```bash
docker-compose up
```

## AWS Deployment

### Prerequisites
- AWS CLI configured
- Terraform >= 1.0
- kubectl installed
- AWS credentials with appropriate permissions

### Deployment Steps

1. **Configure AWS credentials**:
```bash
export AWS_ACCESS_KEY_ID=your_key
export AWS_SECRET_ACCESS_KEY=your_secret
export AWS_REGION=us-west-2
```

2. **Initialize Terraform**:
```bash
cd terraform
terraform init
```

3. **Plan infrastructure**:
```bash
terraform plan -out=tfplan
```

4. **Apply infrastructure**:
```bash
terraform apply tfplan
```

5. **Configure kubectl**:
```bash
aws eks update-kubeconfig --name ecommerce-platform-cluster --region us-west-2
```

6. **Deploy services**:
```bash
kubectl apply -f k8s/
```

7. **Verify deployment**:
```bash
kubectl get pods -A
kubectl get services -A
```

## CI/CD Pipeline

The GitHub Actions workflow (`/.github/workflows/ci-cd.yml`) handles:

1. **On push to main**:
   - Run unit tests
   - Build Docker images
   - Push to AWS ECR
   - Deploy to EKS (using kubectl)

2. **Manual deployment gate** (optional):
   - Requires approval before applying Terraform changes

## API Documentation

### API Gateway Endpoints

**Base URL**: `http://localhost:8080` (local) or `https://api-gateway.example.com` (production)

#### Products
- `GET /api/v1/products` - List products
- `GET /api/v1/products/{id}` - Get product
- `POST /api/v1/products` - Create product
- `PUT /api/v1/products/{id}` - Update product
- `DELETE /api/v1/products/{id}` - Delete product

#### Cart
- `GET /api/v1/cart/{user_id}` - Get cart
- `POST /api/v1/cart/{user_id}/items` - Add item to cart
- `PUT /api/v1/cart/{user_id}/items/{product_id}` - Update item quantity
- `DELETE /api/v1/cart/{user_id}/items/{product_id}` - Remove item
- `DELETE /api/v1/cart/{user_id}` - Clear cart

#### Orders
- `GET /api/v1/orders` - List orders
- `GET /api/v1/orders/{id}` - Get order
- `POST /api/v1/orders` - Create order
- `DELETE /api/v1/orders/{id}` - Cancel order

## Monitoring & Observability

- **Health checks**: `/health` endpoint on all services
- **Readiness probe**: `/ready` endpoint
- **Liveness probe**: `/health` endpoint
- **Structured logging**: JSON format
- **Metrics**: Basic metrics endpoint (to be extended with Prometheus)

## Security Considerations

- JWT authentication (stub implementation)
- Rate limiting on API Gateway
- Secrets management via Kubernetes Secrets
- Network policies (recommended for production)
- SSL/TLS termination at API Gateway

## Scaling

Each service is configured with:
- Horizontal Pod Autoscaler (HPA)
- Resource requests and limits
- Separate scaling policies

## Development Best Practices

- Database-per-service pattern
- Cache-aside pattern for caching
- Idempotent operations
- Proper error handling
- Structured logging
- Health checks
- Graceful shutdown

## Important Notes

### Proto Files

The proto files are defined in the `/proto` directory. Before building services, you need to:

1. Generate Go code from proto files (see Proto File Generation section)
2. Copy the generated code to each service or set up a shared module

### Missing Dependencies

Some services may require `go.sum` files. Run `go mod tidy` in each service directory to generate them:

```bash
cd services/product-service && go mod tidy
cd services/cart-service && go mod tidy
cd services/order-service && go mod tidy
cd services/payment-service && go mod tidy
cd api-gateway && go mod tidy
```

### Database Migrations

Run migrations before starting services:

```bash
# For local development
cd services/product-service && go run cmd/migrate/main.go
cd services/order-service && go run cmd/migrate/main.go
```

### Configuration

- Update Kubernetes manifests with your ECR registry path
- Update Terraform variables for your AWS account
- Configure GitHub Actions secrets:
  - `AWS_ACCESS_KEY_ID`
  - `AWS_SECRET_ACCESS_KEY`
  - `ECR_REGISTRY`

## Makefile Commands

- `make proto` - Generate proto files
- `make build` - Build all services
- `make test` - Run tests
- `make docker-build` - Build Docker images
- `make docker-up` - Start services with Docker Compose
- `make docker-down` - Stop services
- `make migrate` - Run database migrations
- `make clean` - Clean generated files

## License

MIT

