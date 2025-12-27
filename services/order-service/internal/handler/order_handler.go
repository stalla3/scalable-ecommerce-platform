package handler

import (
	"context"

	"github.com/ecommerce-platform/order-service/internal/models"
	"github.com/ecommerce-platform/order-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/ecommerce-platform/proto/order"
)

// OrderHandler implements the OrderService gRPC interface
type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	service *service.OrderService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{
		service: svc,
	}
}

// CreateOrder creates a new order
func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	order, err := h.service.CreateOrder(ctx, req.UserId, req.Items)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	return &pb.CreateOrderResponse{
		Order: toProtoOrder(order),
	}, nil
}

// GetOrder retrieves an order by ID
func (h *OrderHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	order, err := h.service.GetOrder(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "order not found: %v", err)
	}

	return &pb.GetOrderResponse{
		Order: toProtoOrder(order),
	}, nil
}

// ListOrders retrieves orders for a user
func (h *OrderHandler) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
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

	orders, total, err := h.service.ListOrders(ctx, req.UserId, page, pageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list orders: %v", err)
	}

	protoOrders := make([]*pb.Order, len(orders))
	for i, o := range orders {
		protoOrders[i] = toProtoOrder(o)
	}

	return &pb.ListOrdersResponse{
		Orders:  protoOrders,
		Total:   int32(total),
		Page:    int32(page),
		PageSize: int32(pageSize),
	}, nil
}

// CancelOrder cancels an order
func (h *OrderHandler) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderResponse, error) {
	if err := h.service.CancelOrder(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to cancel order: %v", err)
	}

	return &pb.CancelOrderResponse{
		Success: true,
	}, nil
}

// toProtoOrder converts a domain model to proto message
func toProtoOrder(o *models.Order) *pb.Order {
	items := make([]*pb.OrderItem, len(o.Items))
	for i, item := range o.Items {
		items[i] = &pb.OrderItem{
			ProductId:   item.ProductID,
			ProductName: item.ProductName,
			Price:       item.Price,
			Quantity:    item.Quantity,
			Subtotal:    item.Subtotal,
		}
	}

	status := pb.OrderStatus_ORDER_STATUS_UNKNOWN
	switch o.Status {
	case models.OrderStatusPending:
		status = pb.OrderStatus_ORDER_STATUS_PENDING
	case models.OrderStatusPaid:
		status = pb.OrderStatus_ORDER_STATUS_PAID
	case models.OrderStatusShipped:
		status = pb.OrderStatus_ORDER_STATUS_SHIPPED
	case models.OrderStatusDelivered:
		status = pb.OrderStatus_ORDER_STATUS_DELIVERED
	case models.OrderStatusCancelled:
		status = pb.OrderStatus_ORDER_STATUS_CANCELLED
	}

	return &pb.Order{
		Id:        o.ID,
		UserId:    o.UserID,
		Items:     items,
		Total:     o.Total,
		Status:    status,
		PaymentId: o.PaymentID,
		CreatedAt: o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

