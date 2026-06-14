package domain

import "time"

// Review represents a star rating submitted by a user for a product.
type Review struct {
	ID        string
	UserID    string
	ProductID string
	OrderID   string    // must reference a delivered order
	Rating    int       // 1 to 5 inclusive
	Comment   string
	CreatedAt time.Time
}
