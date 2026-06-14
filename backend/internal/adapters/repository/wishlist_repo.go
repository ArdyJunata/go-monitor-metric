package repository

import (
	"context"

	"errors"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryWishlistRepository implements ports.WishlistRepository using the shared MemoryStore.
type InMemoryWishlistRepository struct {
	store *store.MemoryStore
}

// NewWishlistRepository creates a new InMemoryWishlistRepository.
func NewWishlistRepository(s *store.MemoryStore) ports.WishlistRepository {
	return &InMemoryWishlistRepository{store: s}
}

// FindByUserID retrieves the Wishlist belonging to the given user.
func (r *InMemoryWishlistRepository) FindByUserID(ctx context.Context, userID string) (*domain.Wishlist, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	for _, w := range r.store.Wishlists {
		if w.UserID == userID {
			return w, nil
		}
	}
	return nil, errors.New("wishlist not found")
}

// Create persists a new Wishlist.
func (r *InMemoryWishlistRepository) Create(ctx context.Context, w *domain.Wishlist) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Wishlists[w.ID] = w
	return nil
}

// AddItem adds a WishlistItem to the store.
func (r *InMemoryWishlistRepository) AddItem(ctx context.Context, item *domain.WishlistItem) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.WishlistItems[item.ID] = item
	return nil
}

// FindItem retrieves a WishlistItem by ID.
func (r *InMemoryWishlistRepository) FindItem(ctx context.Context, itemID string) (*domain.WishlistItem, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	item, ok := r.store.WishlistItems[itemID]
	if !ok {
		return nil, errors.New("wishlist item not found")
	}
	return item, nil
}

// FindItemsByWishlistID retrieves all items belonging to the given wishlist.
func (r *InMemoryWishlistRepository) FindItemsByWishlistID(ctx context.Context, wishlistID string) ([]*domain.WishlistItem, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var items []*domain.WishlistItem
	for _, item := range r.store.WishlistItems {
		if item.WishlistID == wishlistID {
			items = append(items, item)
		}
	}
	return items, nil
}

// DeleteItem removes a WishlistItem from the store.
func (r *InMemoryWishlistRepository) DeleteItem(ctx context.Context, itemID string) error {
	r.store.Lock()
	defer r.store.Unlock()
	delete(r.store.WishlistItems, itemID)
	return nil
}
