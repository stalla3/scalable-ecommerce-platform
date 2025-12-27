package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ecommerce-platform/cart-service/internal/cache"
	"github.com/ecommerce-platform/cart-service/internal/models"
)

// CartService handles cart business logic
type CartService struct {
	cache *cache.Cache
	ttl   time.Duration
}

// NewCartService creates a new cart service
func NewCartService(cache *cache.Cache) *CartService {
	return &CartService{
		cache: cache,
		ttl:   30 * 24 * time.Hour, // 30 days TTL for carts
	}
}

// GetCart retrieves a cart for a user
func (s *CartService) GetCart(ctx context.Context, userID string) (*models.Cart, error) {
	cacheKey := s.cartKey(userID)

	var cart models.Cart
	if err := s.cache.Get(ctx, cacheKey, &cart); err != nil {
		// Return empty cart if not found
		return &models.Cart{
			UserID: userID,
			Items:  []models.CartItem{},
			Total:  0,
		}, nil
	}

	// Recalculate total
	s.calculateTotal(&cart)

	return &cart, nil
}

// AddItem adds an item to the cart
func (s *CartService) AddItem(ctx context.Context, userID, productID, productName string, price float64, quantity int32) (*models.Cart, error) {
	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Check if item already exists
	found := false
	for i := range cart.Items {
		if cart.Items[i].ProductID == productID {
			cart.Items[i].Quantity += quantity
			found = true
			break
		}
	}

	// Add new item if not found
	if !found {
		cart.Items = append(cart.Items, models.CartItem{
			ProductID:   productID,
			ProductName: productName,
			Price:       price,
			Quantity:    quantity,
		})
	}

	// Recalculate total
	s.calculateTotal(cart)

	// Save to cache
	if err := s.saveCart(ctx, userID, cart); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	return cart, nil
}

// RemoveItem removes an item from the cart
func (s *CartService) RemoveItem(ctx context.Context, userID, productID string) (*models.Cart, error) {
	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Remove item
	newItems := []models.CartItem{}
	for _, item := range cart.Items {
		if item.ProductID != productID {
			newItems = append(newItems, item)
		}
	}
	cart.Items = newItems

	// Recalculate total
	s.calculateTotal(cart)

	// Save to cache
	if err := s.saveCart(ctx, userID, cart); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	return cart, nil
}

// UpdateItemQuantity updates the quantity of an item in the cart
func (s *CartService) UpdateItemQuantity(ctx context.Context, userID, productID string, quantity int32) (*models.Cart, error) {
	if quantity <= 0 {
		return s.RemoveItem(ctx, userID, productID)
	}

	cart, err := s.GetCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Update quantity
	found := false
	for i := range cart.Items {
		if cart.Items[i].ProductID == productID {
			cart.Items[i].Quantity = quantity
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("item not found in cart: %s", productID)
	}

	// Recalculate total
	s.calculateTotal(cart)

	// Save to cache
	if err := s.saveCart(ctx, userID, cart); err != nil {
		return nil, fmt.Errorf("failed to save cart: %w", err)
	}

	return cart, nil
}

// ClearCart clears all items from the cart
func (s *CartService) ClearCart(ctx context.Context, userID string) error {
	cacheKey := s.cartKey(userID)
	return s.cache.Delete(ctx, cacheKey)
}

// cartKey generates a cache key for a cart
func (s *CartService) cartKey(userID string) string {
	return fmt.Sprintf("cart:%s", userID)
}

// saveCart saves a cart to cache
func (s *CartService) saveCart(ctx context.Context, userID string, cart *models.Cart) error {
	cacheKey := s.cartKey(userID)
	return s.cache.Set(ctx, cacheKey, cart, s.ttl)
}

// calculateTotal calculates the total price of all items in the cart
func (s *CartService) calculateTotal(cart *models.Cart) {
	total := 0.0
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}
	cart.Total = total
}

