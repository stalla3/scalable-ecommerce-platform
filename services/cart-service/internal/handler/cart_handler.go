package handler

import (
	"context"

	"github.com/ecommerce-platform/cart-service/internal/models"
	"github.com/ecommerce-platform/cart-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/ecommerce-platform/proto/cart"
)

// CartHandler implements the CartService gRPC interface
type CartHandler struct {
	pb.UnimplementedCartServiceServer
	service *service.CartService
}

// NewCartHandler creates a new cart handler
func NewCartHandler(svc *service.CartService) *CartHandler {
	return &CartHandler{
		service: svc,
	}
}

// AddItem adds an item to the cart
func (h *CartHandler) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.AddItemResponse, error) {
	// Note: In production, product name and price should be fetched from Product Service
	// For now, we'll use placeholder values. This is a simplification.
	productName := "Product " + req.ProductId
	price := 0.0 // Should be fetched from Product Service

	cart, err := h.service.AddItem(ctx, req.UserId, req.ProductId, productName, price, req.Quantity)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add item: %v", err)
	}

	return &pb.AddItemResponse{
		Cart: toProtoCart(cart),
	}, nil
}

// RemoveItem removes an item from the cart
func (h *CartHandler) RemoveItem(ctx context.Context, req *pb.RemoveItemRequest) (*pb.RemoveItemResponse, error) {
	cart, err := h.service.RemoveItem(ctx, req.UserId, req.ProductId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to remove item: %v", err)
	}

	return &pb.RemoveItemResponse{
		Cart: toProtoCart(cart),
	}, nil
}

// GetCart retrieves a cart
func (h *CartHandler) GetCart(ctx context.Context, req *pb.GetCartRequest) (*pb.GetCartResponse, error) {
	cart, err := h.service.GetCart(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get cart: %v", err)
	}

	return &pb.GetCartResponse{
		Cart: toProtoCart(cart),
	}, nil
}

// UpdateItemQuantity updates the quantity of an item in the cart
func (h *CartHandler) UpdateItemQuantity(ctx context.Context, req *pb.UpdateItemQuantityRequest) (*pb.UpdateItemQuantityResponse, error) {
	cart, err := h.service.UpdateItemQuantity(ctx, req.UserId, req.ProductId, req.Quantity)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update item quantity: %v", err)
	}

	return &pb.UpdateItemQuantityResponse{
		Cart: toProtoCart(cart),
	}, nil
}

// ClearCart clears the cart
func (h *CartHandler) ClearCart(ctx context.Context, req *pb.ClearCartRequest) (*pb.ClearCartResponse, error) {
	if err := h.service.ClearCart(ctx, req.UserId); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to clear cart: %v", err)
	}

	return &pb.ClearCartResponse{
		Success: true,
	}, nil
}

// toProtoCart converts a domain model to proto message
func toProtoCart(c *models.Cart) *pb.Cart {
	items := make([]*pb.CartItem, len(c.Items))
	for i, item := range c.Items {
		items[i] = &pb.CartItem{
			ProductId:   item.ProductID,
			ProductName: item.ProductName,
			Price:       item.Price,
			Quantity:    item.Quantity,
		}
	}

	return &pb.Cart{
		UserId: c.UserID,
		Items:  items,
		Total:  c.Total,
	}
}

