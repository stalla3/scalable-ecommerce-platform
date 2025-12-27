package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ecommerce-platform/api-gateway/internal/client"
	"github.com/ecommerce-platform/api-gateway/internal/handlers"
	"github.com/ecommerce-platform/api-gateway/internal/middleware"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// Initialize gRPC client manager
	clientManager := client.NewGRPCClientManager()
	defer clientManager.Close()

	// Get service addresses
	productAddr := os.Getenv("PRODUCT_SERVICE_ADDR")
	if productAddr == "" {
		productAddr = "localhost:50051"
	}

	cartAddr := os.Getenv("CART_SERVICE_ADDR")
	if cartAddr == "" {
		cartAddr = "localhost:50052"
	}

	orderAddr := os.Getenv("ORDER_SERVICE_ADDR")
	if orderAddr == "" {
		orderAddr = "localhost:50054"
	}

	// Create gRPC connections
	productConn, err := clientManager.GetConnection("product", productAddr)
	if err != nil {
		log.Fatalf("Failed to connect to product service: %v", err)
	}

	cartConn, err := clientManager.GetConnection("cart", cartAddr)
	if err != nil {
		log.Fatalf("Failed to connect to cart service: %v", err)
	}

	orderConn, err := clientManager.GetConnection("order", orderAddr)
	if err != nil {
		log.Fatalf("Failed to connect to order service: %v", err)
	}

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productConn)
	cartHandler := handlers.NewCartHandler(cartConn)
	orderHandler := handlers.NewOrderHandler(orderConn)

	// Initialize rate limiter (100 requests per minute per IP)
	rateLimiter := middleware.NewRateLimiter(100, time.Minute)

	// Setup router
	router := mux.NewRouter()

	// API v1 routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Apply middleware
	api.Use(middleware.AuthMiddleware)
	api.Use(rateLimiter.RateLimitMiddleware)

	// Product routes
	productRouter := api.PathPrefix("/products").Subrouter()
	productRouter.HandleFunc("", productHandler.ListProducts).Methods("GET")
	productRouter.HandleFunc("/{id}", productHandler.GetProduct).Methods("GET")
	productRouter.HandleFunc("", productHandler.CreateProduct).Methods("POST")
	productRouter.HandleFunc("/{id}", productHandler.UpdateProduct).Methods("PUT")
	productRouter.HandleFunc("/{id}", productHandler.DeleteProduct).Methods("DELETE")

	// Cart routes
	cartRouter := api.PathPrefix("/cart").Subrouter()
	cartRouter.HandleFunc("/{user_id}", cartHandler.GetCart).Methods("GET")
	cartRouter.HandleFunc("/{user_id}/items", cartHandler.AddItem).Methods("POST")
	cartRouter.HandleFunc("/{user_id}/items/{product_id}", cartHandler.UpdateItemQuantity).Methods("PUT")
	cartRouter.HandleFunc("/{user_id}/items/{product_id}", cartHandler.RemoveItem).Methods("DELETE")
	cartRouter.HandleFunc("/{user_id}", cartHandler.ClearCart).Methods("DELETE")

	// Order routes
	orderRouter := api.PathPrefix("/orders").Subrouter()
	orderRouter.HandleFunc("", orderHandler.ListOrders).Methods("GET")
	orderRouter.HandleFunc("/{id}", orderHandler.GetOrder).Methods("GET")
	orderRouter.HandleFunc("", orderHandler.CreateOrder).Methods("POST")
	orderRouter.HandleFunc("/{id}", orderHandler.CancelOrder).Methods("DELETE")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway listening on :%s", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

