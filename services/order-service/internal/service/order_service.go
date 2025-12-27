package service

import (
	"context"
	"fmt"

	"github.com/ecommerce-platform/order-service/internal/models"
	"github.com/ecommerce-platform/order-service/internal/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pbCart "github.com/ecommerce-platform/proto/cart"
	pbOrder "github.com/ecommerce-platform/proto/order"
	pbPayment "github.com/ecommerce-platform/proto/payment"
)

// OrderService handles order business logic
type OrderService struct {
	repo          *repository.OrderRepository
	cartClient    pbCart.CartServiceClient
	paymentClient pbPayment.PaymentServiceClient
}

// NewOrderService creates a new order service
func NewOrderService(repo *repository.OrderRepository, cartAddr, paymentAddr string) (*OrderService, error) {
	// Connect to Cart Service
	cartConn, err := grpc.Dial(cartAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to cart service: %w", err)
	}

	// Connect to Payment Service
	paymentConn, err := grpc.Dial(paymentAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	return &OrderService{
		repo:          repo,
		cartClient:    pbCart.NewCartServiceClient(cartConn),
		paymentClient: pbPayment.NewPaymentServiceClient(paymentConn),
	}, nil
}

// CreateOrder creates a new order from cart or items
func (s *OrderService) CreateOrder(ctx context.Context, userID string, items []*pbOrder.OrderItem) (*models.Order, error) {
	// Calculate total
	total := 0.0
	orderItems := make([]models.OrderItem, 0, len(items))
	for _, item := range items {
		subtotal := item.Price * float64(item.Quantity)
		total += subtotal
		orderItems = append(orderItems, models.OrderItem{
			ProductID:   item.ProductId,
			ProductName: item.ProductName,
			Price:       item.Price,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	// Create order
	order := &models.Order{
		UserID: userID,
		Items:  orderItems,
		Total:  total,
		Status: models.OrderStatusPending,
	}

	if err := s.repo.Create(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Process payment
	paymentReq := &pbPayment.ProcessPaymentRequest{
		OrderId:        order.ID,
		Amount:         order.Total,
		Currency:       "USD",
		PaymentMethod:  "card",
		IdempotencyKey: order.ID, // Use order ID as idempotency key
	}

	paymentResp, err := s.paymentClient.ProcessPayment(ctx, paymentReq)
	if err != nil {
		// Update order status to failed
		_ = s.repo.UpdateStatus(order.ID, models.OrderStatusCancelled, "")
		return nil, fmt.Errorf("failed to process payment: %w", err)
	}

	// Update order with payment ID and status
	orderStatus := models.OrderStatusPending
	if paymentResp.Payment.Status == pbPayment.PaymentStatus_PAYMENT_STATUS_SUCCESS {
		orderStatus = models.OrderStatusPaid
	}

	if err := s.repo.UpdateStatus(order.ID, orderStatus, paymentResp.Payment.Id); err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}

	order.PaymentID = paymentResp.Payment.Id
	order.Status = orderStatus

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *OrderService) GetOrder(ctx context.Context, id string) (*models.Order, error) {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Load items if not loaded
	if len(order.Items) == 0 {
		// Items should already be loaded by GetByID
		// This is just a safety check
		order, err = s.repo.GetByID(id)
		if err != nil {
			return nil, err
		}
	}

	return order, nil
}

// ListOrders retrieves orders for a user
func (s *OrderService) ListOrders(ctx context.Context, userID string, page, pageSize int) ([]*models.Order, int, error) {
	return s.repo.List(userID, page, pageSize)
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(ctx context.Context, id string) error {
	order, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if order.Status == models.OrderStatusShipped || order.Status == models.OrderStatusDelivered {
		return fmt.Errorf("cannot cancel order with status: %s", order.Status)
	}

	return s.repo.UpdateStatus(id, models.OrderStatusCancelled, order.PaymentID)
}

