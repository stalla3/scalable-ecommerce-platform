package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ecommerce-platform/product-service/internal/cache"
	"github.com/ecommerce-platform/product-service/internal/database"
	"github.com/ecommerce-platform/product-service/internal/handler"
	"github.com/ecommerce-platform/product-service/internal/repository"
	"github.com/ecommerce-platform/product-service/internal/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	pb "github.com/ecommerce-platform/proto/product"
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

	// Initialize cache
	cacheClient, err := cache.NewCache()
	if err != nil {
		log.Fatalf("Failed to connect to cache: %v", err)
	}

	// Initialize dependencies
	productRepo := repository.NewProductRepository(db.DB)
	productService := service.NewProductService(productRepo, cacheClient)
	productHandler := handler.NewProductHandler(productService)

	// Setup gRPC server
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterProductServiceServer(s, productHandler)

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

	log.Printf("Product Service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// startHealthCheckServer starts a simple HTTP server for health checks
func startHealthCheckServer() {
	httpPort := os.Getenv("HEALTH_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	// Simple HTTP server for health checks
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

