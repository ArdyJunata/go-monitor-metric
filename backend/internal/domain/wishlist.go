package domain

// Wishlist represents the wishlist belonging to a single user.
type Wishlist struct {
	ID     string
	UserID string
}

// WishlistItem represents one product saved to a Wishlist.
type WishlistItem struct {
	ID         string
	WishlistID string
	ProductID  string // tracks product, not specific variant
}
