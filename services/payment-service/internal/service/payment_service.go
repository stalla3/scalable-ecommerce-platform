package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/ecommerce-platform/payment-service/internal/models"
	"github.com/ecommerce-platform/payment-service/internal/store"
	"math/big"
)

// PaymentService handles payment business logic (mock implementation)
type PaymentService struct {
	store *store.PaymentStore
}

// NewPaymentService creates a new payment service
func NewPaymentService(store *store.PaymentStore) *PaymentService {
	return &PaymentService{
		store: store,
	}
}

// ProcessPayment processes a payment (mock implementation)
func (s *PaymentService) ProcessPayment(orderID string, amount float64, currency, paymentMethod, cardToken, idempotencyKey string) (*models.Payment, error) {
	// Check idempotency
	if idempotencyKey != "" {
		if existingPayment, exists := s.store.GetByIdempotencyKey(idempotencyKey); exists {
			return existingPayment, nil
		}
	}

	// Create payment
	payment := &models.Payment{
		OrderID:       orderID,
		Amount:        amount,
		Currency:      currency,
		Status:        models.PaymentStatusPending,
		PaymentMethod: paymentMethod,
		TransactionID: generateTransactionID(),
	}

	if err := s.store.Create(payment, idempotencyKey); err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Mock payment processing - simulate success/failure
	// In production, this would call a real payment gateway
	success := mockProcessPayment(amount)
	
	if success {
		payment.Status = models.PaymentStatusSuccess
	} else {
		payment.Status = models.PaymentStatusFailed
	}

	if err := s.store.Update(payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	return payment, nil
}

// GetPaymentStatus retrieves the status of a payment
func (s *PaymentService) GetPaymentStatus(paymentID string) (*models.Payment, error) {
	payment, exists := s.store.Get(paymentID)
	if !exists {
		return nil, fmt.Errorf("payment not found: %s", paymentID)
	}

	return payment, nil
}

// RefundPayment processes a refund (mock implementation)
func (s *PaymentService) RefundPayment(paymentID string, amount float64, idempotencyKey string) (*models.Payment, error) {
	payment, exists := s.store.Get(paymentID)
	if !exists {
		return nil, fmt.Errorf("payment not found: %s", paymentID)
	}

	if payment.Status != models.PaymentStatusSuccess {
		return nil, fmt.Errorf("cannot refund payment with status: %s", payment.Status)
	}

	// Update payment status
	payment.Status = models.PaymentStatusRefunded

	if err := s.store.Update(payment); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}

	return payment, nil
}

// mockProcessPayment simulates payment processing
// Returns true for success, false for failure
// In a real implementation, this would call a payment gateway
func mockProcessPayment(amount float64) bool {
	// Simulate 95% success rate
	// Generate a random number between 0 and 100
	n, _ := rand.Int(rand.Reader, big.NewInt(100))
	randomValue := int(n.Int64())

	// 95% success rate
	return randomValue < 95
}

// generateTransactionID generates a random transaction ID
func generateTransactionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
