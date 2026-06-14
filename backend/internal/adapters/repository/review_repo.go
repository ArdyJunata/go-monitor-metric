package repository

import (
	"context"

	"errors"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryReviewRepository implements ports.ReviewRepository using the shared MemoryStore.
type InMemoryReviewRepository struct {
	store *store.MemoryStore
}

// NewReviewRepository creates a new InMemoryReviewRepository.
func NewReviewRepository(s *store.MemoryStore) ports.ReviewRepository {
	return &InMemoryReviewRepository{store: s}
}

// Create persists a new Review.
func (r *InMemoryReviewRepository) Create(ctx context.Context, rev *domain.Review) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Reviews[rev.ID] = rev
	return nil
}

// FindByID retrieves a Review by ID.
func (r *InMemoryReviewRepository) FindByID(ctx context.Context, id string) (*domain.Review, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	rev, ok := r.store.Reviews[id]
	if !ok {
		return nil, errors.New("review not found")
	}
	return rev, nil
}

// FindByProductID retrieves all Reviews for the given product.
func (r *InMemoryReviewRepository) FindByProductID(ctx context.Context, productID string) ([]*domain.Review, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var reviews []*domain.Review
	for _, rev := range r.store.Reviews {
		if rev.ProductID == productID {
			reviews = append(reviews, rev)
		}
	}
	return reviews, nil
}

// FindByUserAndProduct retrieves a Review for a specific user+product combination.
// Returns nil (not an error) if not found.
func (r *InMemoryReviewRepository) FindByUserAndProduct(ctx context.Context, userID, productID string) (*domain.Review, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	for _, rev := range r.store.Reviews {
		if rev.UserID == userID && rev.ProductID == productID {
			return rev, nil
		}
	}
	return nil, nil
}

// Delete removes a Review from the store.
func (r *InMemoryReviewRepository) Delete(ctx context.Context, id string) error {
	r.store.Lock()
	defer r.store.Unlock()
	delete(r.store.Reviews, id)
	return nil
}

// FindDeliveredOrderForUserProduct finds a delivered order that contains the given product
// for the specified user. Returns nil if no such order exists.
func (r *InMemoryReviewRepository) FindDeliveredOrderForUserProduct(ctx context.Context, userID, productID string) (*domain.Order, error) {
	r.store.RLock()
	defer r.store.RUnlock()

	// Step 1: Collect delivered orders for this user
	var deliveredOrders []*domain.Order
	for _, o := range r.store.Orders {
		if o.UserID == userID && o.Status == "delivered" {
			deliveredOrders = append(deliveredOrders, o)
		}
	}

	// Step 2: For each delivered order, check if any item references the product
	for _, order := range deliveredOrders {
		for _, item := range r.store.OrderItems {
			if item.OrderID != order.ID {
				continue
			}
			// Look up variant to get ProductID
			variant, ok := r.store.Variants[item.VariantID]
			if !ok {
				continue
			}
			if variant.ProductID == productID {
				return order, nil
			}
		}
	}

	return nil, nil
}
