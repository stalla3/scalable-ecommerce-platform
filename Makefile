.PHONY: proto build test docker-build docker-up docker-down migrate

# Generate proto files
proto:
	@echo "Generating proto files..."
	cd proto && \
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       product.proto cart.proto order.proto payment.proto

# Build all services
build:
	@echo "Building services..."
	cd services/product-service && go build -o bin/product-service ./cmd/server
	cd services/cart-service && go build -o bin/cart-service ./cmd/server
	cd services/order-service && go build -o bin/order-service ./cmd/server
	cd services/payment-service && go build -o bin/payment-service ./cmd/server
	cd api-gateway && go build -o bin/api-gateway ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	cd services/product-service && go test ./...
	cd services/cart-service && go test ./...
	cd services/order-service && go test ./...
	cd services/payment-service && go test ./...
	cd api-gateway && go test ./...

# Build Docker images
docker-build:
	@echo "Building Docker images..."
	docker-compose build

# Start services with Docker Compose
docker-up:
	@echo "Starting services..."
	docker-compose up -d

# Stop services
docker-down:
	@echo "Stopping services..."
	docker-compose down

# Run database migrations
migrate:
	@echo "Running migrations..."
	cd services/product-service && go run cmd/migrate/main.go
	cd services/order-service && go run cmd/migrate/main.go

# Clean generated files
clean:
	@echo "Cleaning..."
	find . -name "bin" -type d -exec rm -rf {} + 2>/dev/null || true
	find . -name "*.pb.go" -delete 2>/dev/null || true

