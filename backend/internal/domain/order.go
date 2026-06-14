package domain

import "time"

// Valid order statuses: "pending" | "paid" | "shipped" | "delivered" | "cancelled"

// Order represents a customer purchase.
type Order struct {
	ID         string
	UserID     string
	Status     string
	TotalPrice float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// OrderItem represents one line item in an Order.
// Price is a snapshot of the product price at the time of the order.
type OrderItem struct {
	ID        string
	OrderID   string
	VariantID string
	Quantity  int
	Price     float64 // price snapshot at time of order
}
