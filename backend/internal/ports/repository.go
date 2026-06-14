package ports

import "sneakfeet/internal/domain"

// ProductFilter holds the filtering and pagination parameters for product queries.
type ProductFilter struct {
	Category string
	Color    string
	Size     string
	MinPrice float64
	MaxPrice float64
	Search   string
	Page     int
	Limit    int
}

// UserRepository defines persistence operations for User entities.
type UserRepository interface {
	Create(user *domain.User) error
	FindByID(id string) (*domain.User, error)
	FindByEmail(email string) (*domain.User, error)
	Update(user *domain.User) error
}

// ProductRepository defines persistence operations for Product entities.
type ProductRepository interface {
	Create(p *domain.Product) error
	FindByID(id string) (*domain.Product, error)
	FindAll(filter ProductFilter) ([]*domain.Product, int, error)
	FindFeatured() ([]*domain.Product, error)
	FindByCategorySlug(slug string) ([]*domain.Product, error)
}

// VariantRepository defines persistence operations for ProductVariant entities.
type VariantRepository interface {
	Create(v *domain.ProductVariant) error
	FindByID(id string) (*domain.ProductVariant, error)
	FindByProductID(productID string) ([]*domain.ProductVariant, error)
	UpdateStock(variantID string, delta int) error
}

// CategoryRepository defines persistence operations for Category entities.
type CategoryRepository interface {
	Create(c *domain.Category) error
	FindAll() ([]*domain.Category, error)
	FindBySlug(slug string) (*domain.Category, error)
}

// CartRepository defines persistence operations for Cart and CartItem entities.
type CartRepository interface {
	FindByUserID(userID string) (*domain.Cart, error)
	Create(cart *domain.Cart) error
	AddItem(item *domain.CartItem) error
	FindItem(itemID string) (*domain.CartItem, error)
	FindItemsByCartID(cartID string) ([]*domain.CartItem, error)
	UpdateItem(item *domain.CartItem) error
	DeleteItem(itemID string) error
	ClearCart(cartID string) error
}

// WishlistRepository defines persistence operations for Wishlist and WishlistItem entities.
type WishlistRepository interface {
	FindByUserID(userID string) (*domain.Wishlist, error)
	Create(w *domain.Wishlist) error
	AddItem(item *domain.WishlistItem) error
	FindItem(itemID string) (*domain.WishlistItem, error)
	FindItemsByWishlistID(wishlistID string) ([]*domain.WishlistItem, error)
	DeleteItem(itemID string) error
}

// OrderRepository defines persistence operations for Order and OrderItem entities.
type OrderRepository interface {
	Create(order *domain.Order) error
	FindByID(id string) (*domain.Order, error)
	FindByUserID(userID string) ([]*domain.Order, error)
	UpdateStatus(orderID, status string) error
	AddItem(item *domain.OrderItem) error
	FindItemsByOrderID(orderID string) ([]*domain.OrderItem, error)
}

// ReviewRepository defines persistence operations for Review entities.
type ReviewRepository interface {
	Create(r *domain.Review) error
	FindByID(id string) (*domain.Review, error)
	FindByProductID(productID string) ([]*domain.Review, error)
	FindByUserAndProduct(userID, productID string) (*domain.Review, error)
	Delete(id string) error
	FindDeliveredOrderForUserProduct(userID, productID string) (*domain.Order, error)
}
