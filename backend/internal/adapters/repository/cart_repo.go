package repository

import (
	"errors"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryCartRepository implements ports.CartRepository using the shared MemoryStore.
type InMemoryCartRepository struct {
	store *store.MemoryStore
}

// NewCartRepository creates a new InMemoryCartRepository.
func NewCartRepository(s *store.MemoryStore) ports.CartRepository {
	return &InMemoryCartRepository{store: s}
}

// FindByUserID retrieves the Cart belonging to the given user.
func (r *InMemoryCartRepository) FindByUserID(userID string) (*domain.Cart, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	for _, c := range r.store.Carts {
		if c.UserID == userID {
			return c, nil
		}
	}
	return nil, errors.New("cart not found")
}

// Create persists a new Cart.
func (r *InMemoryCartRepository) Create(cart *domain.Cart) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Carts[cart.ID] = cart
	return nil
}

// AddItem adds a CartItem to the store.
func (r *InMemoryCartRepository) AddItem(item *domain.CartItem) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.CartItems[item.ID] = item
	return nil
}

// FindItem retrieves a CartItem by ID.
func (r *InMemoryCartRepository) FindItem(itemID string) (*domain.CartItem, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	item, ok := r.store.CartItems[itemID]
	if !ok {
		return nil, errors.New("cart item not found")
	}
	return item, nil
}

// FindItemsByCartID retrieves all items belonging to the given cart.
func (r *InMemoryCartRepository) FindItemsByCartID(cartID string) ([]*domain.CartItem, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var items []*domain.CartItem
	for _, item := range r.store.CartItems {
		if item.CartID == cartID {
			items = append(items, item)
		}
	}
	return items, nil
}

// UpdateItem overwrites an existing CartItem.
func (r *InMemoryCartRepository) UpdateItem(item *domain.CartItem) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.CartItems[item.ID] = item
	return nil
}

// DeleteItem removes a CartItem from the store.
func (r *InMemoryCartRepository) DeleteItem(itemID string) error {
	r.store.Lock()
	defer r.store.Unlock()
	delete(r.store.CartItems, itemID)
	return nil
}

// ClearCart removes all items belonging to the given cart.
func (r *InMemoryCartRepository) ClearCart(cartID string) error {
	r.store.Lock()
	defer r.store.Unlock()
	for id, item := range r.store.CartItems {
		if item.CartID == cartID {
			delete(r.store.CartItems, id)
		}
	}
	return nil
}
