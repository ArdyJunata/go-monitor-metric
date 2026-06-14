package ports

import (
	"context"

	"sneakfeet/internal/domain"
)

// UserService defines business operations for user management and authentication.
type UserService interface {
	Register(ctx context.Context, name, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, *domain.User, error) // returns (JWT token, user, error)
	GetProfile(ctx context.Context, userID string) (*domain.User, error)
	UpdateProfile(ctx context.Context, userID, name, email string) (*domain.User, error)
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

// ProductService defines business operations for products, variants, and categories.
type ProductService interface {
	ListProducts(ctx context.Context, filter ProductFilter) ([]*domain.Product, int, error)
	GetFeatured(ctx context.Context) ([]*domain.Product, error)
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	GetVariants(ctx context.Context, productID string) ([]*domain.ProductVariant, error)
	GetCategories(ctx context.Context) ([]*domain.Category, error)
	GetProductsByCategory(ctx context.Context, slug string) ([]*domain.Product, error)
}

// CartService defines business operations for the shopping cart.
type CartService interface {
	GetCart(ctx context.Context, userID string) (*domain.Cart, []*domain.CartItem, error)
	AddItem(ctx context.Context, userID, variantID string, quantity int) (*domain.CartItem, error)
	UpdateItem(ctx context.Context, userID, itemID string, quantity int) (*domain.CartItem, error)
	RemoveItem(ctx context.Context, userID, itemID string) error
	ClearCart(ctx context.Context, userID string) error
}

// WishlistService defines business operations for the wishlist.
type WishlistService interface {
	GetWishlist(ctx context.Context, userID string) (*domain.Wishlist, []*domain.WishlistItem, error)
	AddItem(ctx context.Context, userID, productID string) (*domain.WishlistItem, error)
	RemoveItem(ctx context.Context, userID, itemID string) error
}

// OrderService defines business operations for orders and checkout.
type OrderService interface {
	ListOrders(ctx context.Context, userID string) ([]*domain.Order, error)
	GetOrder(ctx context.Context, userID, orderID string) (*domain.Order, []*domain.OrderItem, error)
	Checkout(ctx context.Context, userID string) (*domain.Order, error)
	Pay(ctx context.Context, userID, orderID string) (*domain.Order, error)
	CancelOrder(ctx context.Context, userID, orderID string) (*domain.Order, error)
}

// ReviewService defines business operations for product reviews.
type ReviewService interface {
	GetReviews(ctx context.Context, productID string) ([]*domain.Review, error)
	SubmitReview(ctx context.Context, userID, productID, orderID string, rating int, comment string) (*domain.Review, error)
	DeleteReview(ctx context.Context, userID, reviewID string) error
}
