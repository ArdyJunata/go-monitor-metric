package domain

import "time"

// Product represents a shoe product in the SneakFeet catalogue.
type Product struct {
	ID          string
	Name        string
	Description string
	Brand       string    // always "SneakFeet"
	Category    string    // matches Category.Name
	Price       float64
	Images      []string  // image URLs (strings only, no upload)
	IsFeatured  bool
	CreatedAt   time.Time
}

// ProductVariant represents a specific size/color combination of a Product.
type ProductVariant struct {
	ID        string
	ProductID string
	Size      string // "38"|"39"|"40"|"41"|"42"|"43"|"44"
	Color     string // e.g. "Black"|"White"|"Red"
	Stock     int
	SKU       string // e.g. "SNKFT-001-42-BLK"
}
