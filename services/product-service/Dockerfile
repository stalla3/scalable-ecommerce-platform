# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate proto files (if needed, adjust path based on your proto setup)
# This assumes proto files are generated elsewhere or we copy them
# For now, we'll build assuming proto files are already generated

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o product-service ./cmd/server

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/product-service .

# Copy schema file for migrations (if needed at runtime)
COPY --from=builder /app/internal/database/schema.sql ./schema.sql

# Expose ports
EXPOSE 50051 8080

# Run the binary
CMD ["./product-service"]

