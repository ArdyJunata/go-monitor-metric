package repository

import (
	"context"

	"errors"
	"time"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryOrderRepository implements ports.OrderRepository using the shared MemoryStore.
type InMemoryOrderRepository struct {
	store *store.MemoryStore
}

// NewOrderRepository creates a new InMemoryOrderRepository.
func NewOrderRepository(s *store.MemoryStore) ports.OrderRepository {
	return &InMemoryOrderRepository{store: s}
}

// Create persists a new Order.
func (r *InMemoryOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Orders[order.ID] = order
	return nil
}

// FindByID retrieves an Order by ID.
func (r *InMemoryOrderRepository) FindByID(ctx context.Context, id string) (*domain.Order, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	order, ok := r.store.Orders[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return order, nil
}

// FindByUserID retrieves all Orders for the given user.
func (r *InMemoryOrderRepository) FindByUserID(ctx context.Context, userID string) ([]*domain.Order, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var orders []*domain.Order
	for _, o := range r.store.Orders {
		if o.UserID == userID {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

// UpdateStatus changes the status of an Order and updates UpdatedAt.
func (r *InMemoryOrderRepository) UpdateStatus(ctx context.Context, orderID, status string) error {
	r.store.Lock()
	defer r.store.Unlock()
	order, ok := r.store.Orders[orderID]
	if !ok {
		return errors.New("order not found")
	}
	order.Status = status
	order.UpdatedAt = time.Now()
	return nil
}

// AddItem adds an OrderItem to the store.
func (r *InMemoryOrderRepository) AddItem(ctx context.Context, item *domain.OrderItem) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.OrderItems[item.ID] = item
	return nil
}

// FindItemsByOrderID retrieves all items belonging to the given order.
func (r *InMemoryOrderRepository) FindItemsByOrderID(ctx context.Context, orderID string) ([]*domain.OrderItem, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var items []*domain.OrderItem
	for _, item := range r.store.OrderItems {
		if item.OrderID == orderID {
			items = append(items, item)
		}
	}
	return items, nil
}
