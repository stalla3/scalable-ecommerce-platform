package handler

import (
	"context"

	"github.com/ecommerce-platform/payment-service/internal/models"
	"github.com/ecommerce-platform/payment-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/ecommerce-platform/proto/payment"
)

// PaymentHandler implements the PaymentService gRPC interface
type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	service *service.PaymentService
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		service: svc,
	}
}

// ProcessPayment processes a payment
func (h *PaymentHandler) ProcessPayment(ctx context.Context, req *pb.ProcessPaymentRequest) (*pb.ProcessPaymentResponse, error) {
	payment, err := h.service.ProcessPayment(
		req.OrderId,
		req.Amount,
		req.Currency,
		req.PaymentMethod,
		req.CardToken,
		req.IdempotencyKey,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to process payment: %v", err)
	}

	return &pb.ProcessPaymentResponse{
		Payment: toProtoPayment(payment),
	}, nil
}

// GetPaymentStatus retrieves the status of a payment
func (h *PaymentHandler) GetPaymentStatus(ctx context.Context, req *pb.GetPaymentStatusRequest) (*pb.GetPaymentStatusResponse, error) {
	payment, err := h.service.GetPaymentStatus(req.PaymentId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "payment not found: %v", err)
	}

	return &pb.GetPaymentStatusResponse{
		Payment: toProtoPayment(payment),
	}, nil
}

// RefundPayment processes a refund
func (h *PaymentHandler) RefundPayment(ctx context.Context, req *pb.RefundPaymentRequest) (*pb.RefundPaymentResponse, error) {
	payment, err := h.service.RefundPayment(req.PaymentId, req.Amount, req.IdempotencyKey)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to refund payment: %v", err)
	}

	return &pb.RefundPaymentResponse{
		Payment: toProtoPayment(payment),
	}, nil
}

// toProtoPayment converts a domain model to proto message
func toProtoPayment(p *models.Payment) *pb.Payment {
	status := pb.PaymentStatus_PAYMENT_STATUS_UNKNOWN
	switch p.Status {
	case models.PaymentStatusPending:
		status = pb.PaymentStatus_PAYMENT_STATUS_PENDING
	case models.PaymentStatusSuccess:
		status = pb.PaymentStatus_PAYMENT_STATUS_SUCCESS
	case models.PaymentStatusFailed:
		status = pb.PaymentStatus_PAYMENT_STATUS_FAILED
	case models.PaymentStatusRefunded:
		status = pb.PaymentStatus_PAYMENT_STATUS_REFUNDED
	}

	return &pb.Payment{
		Id:            p.ID,
		OrderId:       p.OrderID,
		Amount:        p.Amount,
		Currency:      p.Currency,
		Status:        status,
		PaymentMethod: p.PaymentMethod,
		TransactionId: p.TransactionID,
		CreatedAt:     p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

