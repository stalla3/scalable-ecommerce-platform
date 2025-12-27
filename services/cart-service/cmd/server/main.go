package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ecommerce-platform/cart-service/internal/cache"
	"github.com/ecommerce-platform/cart-service/internal/handler"
	"github.com/ecommerce-platform/cart-service/internal/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"

	pb "github.com/ecommerce-platform/proto/cart"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// Initialize cache
	cacheClient, err := cache.NewCache()
	if err != nil {
		log.Fatalf("Failed to connect to cache: %v", err)
	}

	// Initialize dependencies
	cartService := service.NewCartService(cacheClient)
	cartHandler := handler.NewCartHandler(cartService)

	// Setup gRPC server
	port := os.Getenv("PORT")
	if port == "" {
		port = "50052"
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterCartServiceServer(s, cartHandler)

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

	log.Printf("Cart Service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

// startHealthCheckServer starts a simple HTTP server for health checks
func startHealthCheckServer() {
	httpPort := os.Getenv("HEALTH_PORT")
	if httpPort == "" {
		httpPort = "8081"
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

