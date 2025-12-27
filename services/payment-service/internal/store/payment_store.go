package store

import (
	"sync"
	"time"

	"github.com/ecommerce-platform/payment-service/internal/models"
	"github.com/google/uuid"
)

// PaymentStore is an in-memory store for payments (mock implementation)
// In production, this would be replaced with a database
type PaymentStore struct {
	mu       sync.RWMutex
	payments map[string]*models.Payment
	idempotency map[string]string // idempotency_key -> payment_id
}

// NewPaymentStore creates a new payment store
func NewPaymentStore() *PaymentStore {
	return &PaymentStore{
		payments:    make(map[string]*models.Payment),
		idempotency: make(map[string]string),
	}
}

// Get retrieves a payment by ID
func (s *PaymentStore) Get(id string) (*models.Payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	payment, exists := s.payments[id]
	return payment, exists
}

// GetByOrderID retrieves a payment by order ID
func (s *PaymentStore) GetByOrderID(orderID string) (*models.Payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, payment := range s.payments {
		if payment.OrderID == orderID {
			return payment, true
		}
	}
	return nil, false
}

// GetByIdempotencyKey retrieves a payment by idempotency key
func (s *PaymentStore) GetByIdempotencyKey(key string) (*models.Payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	paymentID, exists := s.idempotency[key]
	if !exists {
		return nil, false
	}

	payment, exists := s.payments[paymentID]
	return payment, exists
}

// Create creates a new payment
func (s *PaymentStore) Create(payment *models.Payment, idempotencyKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check idempotency
	if idempotencyKey != "" {
		if existingID, exists := s.idempotency[idempotencyKey]; exists {
			if existingPayment, ok := s.payments[existingID]; ok {
				*payment = *existingPayment
				return nil
			}
		}
	}

	payment.ID = uuid.New().String()
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	s.payments[payment.ID] = payment

	if idempotencyKey != "" {
		s.idempotency[idempotencyKey] = payment.ID
	}

	return nil
}

// Update updates a payment
func (s *PaymentStore) Update(payment *models.Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.payments[payment.ID]
	if !exists {
		return nil
	}

	payment.CreatedAt = existing.CreatedAt
	payment.UpdatedAt = time.Now()

	s.payments[payment.ID] = payment
	return nil
}

