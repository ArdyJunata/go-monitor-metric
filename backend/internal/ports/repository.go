package ports

import (
	"context"

	"sneakfeet/internal/domain"
)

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
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}

// ProductRepository defines persistence operations for Product entities.
type ProductRepository interface {
	Create(ctx context.Context, p *domain.Product) error
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	FindAll(ctx context.Context, filter ProductFilter) ([]*domain.Product, int, error)
	FindFeatured(ctx context.Context) ([]*domain.Product, error)
	FindByCategorySlug(ctx context.Context, slug string) ([]*domain.Product, error)
}

// VariantRepository defines persistence operations for ProductVariant entities.
type VariantRepository interface {
	Create(ctx context.Context, v *domain.ProductVariant) error
	FindByID(ctx context.Context, id string) (*domain.ProductVariant, error)
	FindByProductID(ctx context.Context, productID string) ([]*domain.ProductVariant, error)
	UpdateStock(ctx context.Context, variantID string, delta int) error
}

// CategoryRepository defines persistence operations for Category entities.
type CategoryRepository interface {
	Create(ctx context.Context, c *domain.Category) error
	FindAll(ctx context.Context) ([]*domain.Category, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Category, error)
}

// CartRepository defines persistence operations for Cart and CartItem entities.
type CartRepository interface {
	FindByUserID(ctx context.Context, userID string) (*domain.Cart, error)
	Create(ctx context.Context, cart *domain.Cart) error
	AddItem(ctx context.Context, item *domain.CartItem) error
	FindItem(ctx context.Context, itemID string) (*domain.CartItem, error)
	FindItemsByCartID(ctx context.Context, cartID string) ([]*domain.CartItem, error)
	UpdateItem(ctx context.Context, item *domain.CartItem) error
	DeleteItem(ctx context.Context, itemID string) error
	ClearCart(ctx context.Context, cartID string) error
}

// WishlistRepository defines persistence operations for Wishlist and WishlistItem entities.
type WishlistRepository interface {
	FindByUserID(ctx context.Context, userID string) (*domain.Wishlist, error)
	Create(ctx context.Context, w *domain.Wishlist) error
	AddItem(ctx context.Context, item *domain.WishlistItem) error
	FindItem(ctx context.Context, itemID string) (*domain.WishlistItem, error)
	FindItemsByWishlistID(ctx context.Context, wishlistID string) ([]*domain.WishlistItem, error)
	DeleteItem(ctx context.Context, itemID string) error
}

// OrderRepository defines persistence operations for Order and OrderItem entities.
type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id string) (*domain.Order, error)
	FindByUserID(ctx context.Context, userID string) ([]*domain.Order, error)
	UpdateStatus(ctx context.Context, orderID, status string) error
	AddItem(ctx context.Context, item *domain.OrderItem) error
	FindItemsByOrderID(ctx context.Context, orderID string) ([]*domain.OrderItem, error)
}

// ReviewRepository defines persistence operations for Review entities.
type ReviewRepository interface {
	Create(ctx context.Context, r *domain.Review) error
	FindByID(ctx context.Context, id string) (*domain.Review, error)
	FindByProductID(ctx context.Context, productID string) ([]*domain.Review, error)
	FindByUserAndProduct(ctx context.Context, userID, productID string) (*domain.Review, error)
	Delete(ctx context.Context, id string) error
	FindDeliveredOrderForUserProduct(ctx context.Context, userID, productID string) (*domain.Order, error)
}
