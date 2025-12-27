package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/ecommerce-platform/order-service/internal/models"
	"github.com/google/uuid"
)

// OrderRepository handles order data operations
type OrderRepository struct {
	db *sql.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order with items
func (r *OrderRepository) Create(order *models.Order) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	order.ID = uuid.New().String()
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	// Insert order
	orderQuery := `
		INSERT INTO orders (id, user_id, total, status, payment_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = tx.Exec(
		orderQuery,
		order.ID, order.UserID, order.Total, string(order.Status), order.PaymentID, order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	// Insert order items
	for i := range order.Items {
		item := &order.Items[i]
		item.ID = uuid.New().String()
		item.OrderID = order.ID
		item.CreatedAt = time.Now()

		itemQuery := `
			INSERT INTO order_items (id, order_id, product_id, product_name, price, quantity, subtotal, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err = tx.Exec(
			itemQuery,
			item.ID, item.OrderID, item.ProductID, item.ProductName, item.Price, item.Quantity, item.Subtotal, item.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to create order item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetByID retrieves an order by ID with items
func (r *OrderRepository) GetByID(id string) (*models.Order, error) {
	// Get order
	orderQuery := `
		SELECT id, user_id, total, status, payment_id, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	var statusStr string
	err := r.db.QueryRow(orderQuery, id).Scan(
		&order.ID, &order.UserID, &order.Total, &statusStr, &order.PaymentID, &order.CreatedAt, &order.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	order.Status = models.OrderStatus(statusStr)

	// Get order items
	itemsQuery := `
		SELECT id, order_id, product_id, product_name, price, quantity, subtotal, created_at
		FROM order_items
		WHERE order_id = $1
	`

	rows, err := r.db.Query(itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.ProductName,
			&item.Price, &item.Quantity, &item.Subtotal, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate order items: %w", err)
	}

	return &order, nil
}

// List retrieves orders for a user
func (r *OrderRepository) List(userID string, page, pageSize int) ([]*models.Order, int, error) {
	offset := (page - 1) * pageSize

	// Get orders
	query := `
		SELECT id, user_id, total, status, payment_id, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order
		var statusStr string
		if err := rows.Scan(
			&order.ID, &order.UserID, &order.Total, &statusStr, &order.PaymentID, &order.CreatedAt, &order.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan order: %w", err)
		}
		order.Status = models.OrderStatus(statusStr)
		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate orders: %w", err)
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM orders WHERE user_id = $1"
	err = r.db.QueryRow(countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	return orders, total, nil
}

// UpdateStatus updates the status of an order
func (r *OrderRepository) UpdateStatus(id string, status models.OrderStatus, paymentID string) error {
	query := `
		UPDATE orders
		SET status = $1, payment_id = COALESCE($2, payment_id), updated_at = $3
		WHERE id = $4
	`

	result, err := r.db.Exec(query, string(status), paymentID, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("order not found: %s", id)
	}

	return nil
}

