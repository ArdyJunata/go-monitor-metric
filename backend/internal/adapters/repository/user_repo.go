package repository

import (
	"context"

	"errors"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryUserRepository implements ports.UserRepository using the shared MemoryStore.
type InMemoryUserRepository struct {
	store *store.MemoryStore
}

// NewUserRepository creates a new InMemoryUserRepository.
func NewUserRepository(s *store.MemoryStore) ports.UserRepository {
	return &InMemoryUserRepository{store: s}
}

// Create persists a new User to the store.
func (r *InMemoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Users[user.ID] = user
	return nil
}

// FindByID retrieves a User by its ID.
func (r *InMemoryUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	user, ok := r.store.Users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// FindByEmail retrieves a User by email address.
func (r *InMemoryUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	for _, user := range r.store.Users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

// Update overwrites an existing User in the store.
func (r *InMemoryUserRepository) Update(ctx context.Context, user *domain.User) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Users[user.ID] = user
	return nil
}
