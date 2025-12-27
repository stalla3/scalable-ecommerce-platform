package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	pb "github.com/ecommerce-platform/proto/cart"
	"google.golang.org/grpc"
)

// CartHandler handles cart-related HTTP requests
type CartHandler struct {
	client pb.CartServiceClient
}

// NewCartHandler creates a new cart handler
func NewCartHandler(conn *grpc.ClientConn) *CartHandler {
	return &CartHandler{
		client: pb.NewCartServiceClient(conn),
	}
}

// GetCart gets a cart for a user
func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	req := &pb.GetCartRequest{UserId: userID}
	resp, err := h.client.GetCart(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Cart)
}

// AddItem adds an item to the cart
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	var req pb.AddItemRequest
	req.UserId = userID
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.client.AddItem(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Cart)
}

// UpdateItemQuantity updates item quantity in cart
func (h *CartHandler) UpdateItemQuantity(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	productID := vars["product_id"]

	var req pb.UpdateItemQuantityRequest
	req.UserId = userID
	req.ProductId = productID
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.client.UpdateItemQuantity(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Cart)
}

// RemoveItem removes an item from cart
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	productID := vars["product_id"]

	req := &pb.RemoveItemRequest{
		UserId:    userID,
		ProductId: productID,
	}

	resp, err := h.client.RemoveItem(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Cart)
}

// ClearCart clears the cart
func (h *CartHandler) ClearCart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	req := &pb.ClearCartRequest{UserId: userID}
	_, err := h.client.ClearCart(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

