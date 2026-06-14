package ports

import "sneakfeet/internal/domain"

// UserService defines business operations for user management and authentication.
type UserService interface {
	Register(name, email, password string) (*domain.User, error)
	Login(email, password string) (string, *domain.User, error) // returns (JWT token, user, error)
	GetProfile(userID string) (*domain.User, error)
	UpdateProfile(userID, name, email string) (*domain.User, error)
	ChangePassword(userID, oldPassword, newPassword string) error
}

// ProductService defines business operations for products, variants, and categories.
type ProductService interface {
	ListProducts(filter ProductFilter) ([]*domain.Product, int, error)
	GetFeatured() ([]*domain.Product, error)
	GetByID(id string) (*domain.Product, error)
	GetVariants(productID string) ([]*domain.ProductVariant, error)
	GetCategories() ([]*domain.Category, error)
	GetProductsByCategory(slug string) ([]*domain.Product, error)
}

// CartService defines business operations for the shopping cart.
type CartService interface {
	GetCart(userID string) (*domain.Cart, []*domain.CartItem, error)
	AddItem(userID, variantID string, quantity int) (*domain.CartItem, error)
	UpdateItem(userID, itemID string, quantity int) (*domain.CartItem, error)
	RemoveItem(userID, itemID string) error
	ClearCart(userID string) error
}

// WishlistService defines business operations for the wishlist.
type WishlistService interface {
	GetWishlist(userID string) (*domain.Wishlist, []*domain.WishlistItem, error)
	AddItem(userID, productID string) (*domain.WishlistItem, error)
	RemoveItem(userID, itemID string) error
}

// OrderService defines business operations for orders and checkout.
type OrderService interface {
	ListOrders(userID string) ([]*domain.Order, error)
	GetOrder(userID, orderID string) (*domain.Order, []*domain.OrderItem, error)
	Checkout(userID string) (*domain.Order, error)
	Pay(userID, orderID string) (*domain.Order, error)
	CancelOrder(userID, orderID string) (*domain.Order, error)
}

// ReviewService defines business operations for product reviews.
type ReviewService interface {
	GetReviews(productID string) ([]*domain.Review, error)
	SubmitReview(userID, productID, orderID string, rating int, comment string) (*domain.Review, error)
	DeleteReview(userID, reviewID string) error
}
