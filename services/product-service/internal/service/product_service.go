package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ecommerce-platform/product-service/internal/cache"
	"github.com/ecommerce-platform/product-service/internal/models"
	"github.com/ecommerce-platform/product-service/internal/repository"
)

// ProductService handles product business logic
type ProductService struct {
	repo  *repository.ProductRepository
	cache *cache.Cache
}

// NewProductService creates a new product service
func NewProductService(repo *repository.ProductRepository, cache *cache.Cache) *ProductService {
	return &ProductService{
		repo:  repo,
		cache: cache,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error) {
	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Invalidate cache for list queries
	s.invalidateListCache(ctx, req.Category)

	return product, nil
}

// GetProduct retrieves a product by ID (with caching)
func (s *ProductService) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	cacheKey := fmt.Sprintf("product:%s", id)

	// Try cache first (cache-aside pattern)
	var product models.Product
	if err := s.cache.Get(ctx, cacheKey, &product); err == nil {
		return &product, nil
	}

	// Cache miss - fetch from database
	productPtr, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Store in cache with 5 minute TTL
	if err := s.cache.Set(ctx, cacheKey, productPtr, 5*time.Minute); err != nil {
		// Log error but don't fail the request
		// In production, use proper logging
	}

	return productPtr, nil
}

// ListProducts retrieves a paginated list of products (with caching)
func (s *ProductService) ListProducts(ctx context.Context, page, pageSize int, category string) ([]*models.Product, int, error) {
	cacheKey := fmt.Sprintf("products:list:page:%d:size:%d:category:%s", page, pageSize, category)

	// Try cache first
	var cachedResult struct {
		Products []*models.Product `json:"products"`
		Total    int               `json:"total"`
	}
	if err := s.cache.Get(ctx, cacheKey, &cachedResult); err == nil {
		return cachedResult.Products, cachedResult.Total, nil
	}

	// Cache miss - fetch from database
	products, total, err := s.repo.List(page, pageSize, category)
	if err != nil {
		return nil, 0, err
	}

	// Store in cache with 2 minute TTL
	cachedResult = struct {
		Products []*models.Product `json:"products"`
		Total    int               `json:"total"`
	}{
		Products: products,
		Total:    total,
	}
	if err := s.cache.Set(ctx, cacheKey, cachedResult, 2*time.Minute); err != nil {
		// Log error but don't fail the request
	}

	return products, total, nil
}

// UpdateProduct updates an existing product
func (s *ProductService) UpdateProduct(ctx context.Context, req *UpdateProductRequest) (*models.Product, error) {
	// Get existing product
	product, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.Category != nil {
		product.Category = *req.Category
	}

	if err := s.repo.Update(product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Invalidate cache
	s.invalidateProductCache(ctx, req.ID)
	s.invalidateListCache(ctx, product.Category)

	return product, nil
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	// Get product first to know category for cache invalidation
	product, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// Invalidate cache
	s.invalidateProductCache(ctx, id)
	s.invalidateListCache(ctx, product.Category)

	return nil
}

// invalidateProductCache removes a product from cache
func (s *ProductService) invalidateProductCache(ctx context.Context, id string) {
	cacheKey := fmt.Sprintf("product:%s", id)
	_ = s.cache.Delete(ctx, cacheKey) // Ignore errors for cache operations
}

// invalidateListCache removes list cache entries
func (s *ProductService) invalidateListCache(ctx context.Context, category string) {
	// Invalidate all list cache entries for this category
	pattern := "products:list:*"
	if category != "" {
		pattern = fmt.Sprintf("products:list:*:category:%s", category)
	}
	_ = s.cache.DeletePattern(ctx, pattern) // Ignore errors for cache operations
}

// Request/Response types for service layer
type CreateProductRequest struct {
	Name        string
	Description string
	Price       float64
	Stock       int32
	Category    string
}

type UpdateProductRequest struct {
	ID          string
	Name        *string
	Description *string
	Price       *float64
	Stock       *int32
	Category    *string
}

