package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ecommerce-platform/order-service/internal/database"
	"github.com/ecommerce-platform/order-service/internal/handler"
	"github.com/ecommerce-platform/order-service/internal/repository"
	"github.com/ecommerce-platform/order-service/internal/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	pb "github.com/ecommerce-platform/proto/order"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db.DB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Get service addresses
	cartAddr := os.Getenv("CART_SERVICE_ADDR")
	if cartAddr == "" {
		cartAddr = "localhost:50052"
	}

	paymentAddr := os.Getenv("PAYMENT_SERVICE_ADDR")
	if paymentAddr == "" {
		paymentAddr = "localhost:50053"
	}

	// Initialize dependencies
	orderRepo := repository.NewOrderRepository(db.DB)
	orderService, err := service.NewOrderService(orderRepo, cartAddr, paymentAddr)
	if err != nil {
		log.Fatalf("Failed to create order service: %v", err)
	}
	orderHandler := handler.NewOrderHandler(orderService)

	// Setup gRPC server
	port := os.Getenv("PORT")
	if port == "" {
		port = "50054"
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, orderHandler)

	// Start health check server
	go startHealthCheckServer()

	// Graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down gracefully...")
		s.GracefulStop()
	}()

	log.Printf("Order Service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// startHealthCheckServer starts a simple HTTP server for health checks
func startHealthCheckServer() {
	httpPort := os.Getenv("HEALTH_PORT")
	if httpPort == "" {
		httpPort = "8082"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("READY"))
	})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%s", httpPort),
		Handler: mux,
	}

	log.Printf("Health check server listening on :%s", httpPort)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Health check server error: %v", err)
	}
}

