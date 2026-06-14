package store

import (
	"sync"

	"sneakfeet/internal/domain"
)

// MemoryStore is the shared in-memory data store protected by a single RWMutex.
type MemoryStore struct {
	sync.RWMutex

	Users         map[string]*domain.User
	Products      map[string]*domain.Product
	Variants      map[string]*domain.ProductVariant
	Categories    map[string]*domain.Category
	Carts         map[string]*domain.Cart
	CartItems     map[string]*domain.CartItem
	Wishlists     map[string]*domain.Wishlist
	WishlistItems map[string]*domain.WishlistItem
	Orders        map[string]*domain.Order
	OrderItems    map[string]*domain.OrderItem
	Reviews       map[string]*domain.Review
}

// NewMemoryStore creates and returns an initialized MemoryStore with all maps ready.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		Users:         make(map[string]*domain.User),
		Products:      make(map[string]*domain.Product),
		Variants:      make(map[string]*domain.ProductVariant),
		Categories:    make(map[string]*domain.Category),
		Carts:         make(map[string]*domain.Cart),
		CartItems:     make(map[string]*domain.CartItem),
		Wishlists:     make(map[string]*domain.Wishlist),
		WishlistItems: make(map[string]*domain.WishlistItem),
		Orders:        make(map[string]*domain.Order),
		OrderItems:    make(map[string]*domain.OrderItem),
		Reviews:       make(map[string]*domain.Review),
	}
}
