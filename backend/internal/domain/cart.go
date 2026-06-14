package domain

// Cart represents the shopping cart belonging to a single user.
type Cart struct {
	ID     string
	UserID string // one cart per user
}

// CartItem represents one line item in a Cart.
type CartItem struct {
	ID        string
	CartID    string
	VariantID string // references ProductVariant.ID
	Quantity  int
}
