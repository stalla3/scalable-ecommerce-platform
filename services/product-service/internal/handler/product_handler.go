package handler

import (
	"context"

	"github.com/ecommerce-platform/product-service/internal/models"
	"github.com/ecommerce-platform/product-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/ecommerce-platform/proto/product"
)

// ProductHandler implements the ProductService gRPC interface
type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	service *service.ProductService
}

// NewProductHandler creates a new product handler
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service: svc,
	}
}

// CreateProduct creates a new product
func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	svcReq := &service.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
	}

	product, err := h.service.CreateProduct(ctx, svcReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}

	return &pb.CreateProductResponse{
		Product: toProtoProduct(product),
	}, nil
}

// GetProduct retrieves a product by ID
func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	product, err := h.service.GetProduct(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "product not found: %v", err)
	}

	return &pb.GetProductResponse{
		Product: toProtoProduct(product),
	}, nil
}

// ListProducts retrieves a paginated list of products
func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	products, total, err := h.service.ListProducts(ctx, page, pageSize, req.Category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list products: %v", err)
	}

	protoProducts := make([]*pb.Product, len(products))
	for i, p := range products {
		protoProducts[i] = toProtoProduct(p)
	}

	return &pb.ListProductsResponse{
		Products: protoProducts,
		Total:    int32(total),
		Page:     int32(page),
		PageSize: int32(pageSize),
	}, nil
}

// UpdateProduct updates an existing product
func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	svcReq := &service.UpdateProductRequest{
		ID: req.Id,
	}

	if req.Name != "" {
		svcReq.Name = &req.Name
	}
	if req.Description != "" {
		svcReq.Description = &req.Description
	}
	if req.Price > 0 {
		svcReq.Price = &req.Price
	}
	if req.Stock >= 0 {
		svcReq.Stock = &req.Stock
	}
	if req.Category != "" {
		svcReq.Category = &req.Category
	}

	product, err := h.service.UpdateProduct(ctx, svcReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update product: %v", err)
	}

	return &pb.UpdateProductResponse{
		Product: toProtoProduct(product),
	}, nil
}

// DeleteProduct deletes a product
func (h *ProductHandler) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if err := h.service.DeleteProduct(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete product: %v", err)
	}

	return &pb.DeleteProductResponse{
		Success: true,
	}, nil
}

// toProtoProduct converts a domain model to proto message
func toProtoProduct(p *models.Product) *pb.Product {
	return &pb.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		Category:    p.Category,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

