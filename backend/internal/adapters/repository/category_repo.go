package repository

import (
	"context"

	"errors"
	"sort"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryCategoryRepository implements ports.CategoryRepository using the shared MemoryStore.
type InMemoryCategoryRepository struct {
	store *store.MemoryStore
}

// NewCategoryRepository creates a new InMemoryCategoryRepository.
func NewCategoryRepository(s *store.MemoryStore) ports.CategoryRepository {
	return &InMemoryCategoryRepository{store: s}
}

// Create persists a new Category.
func (r *InMemoryCategoryRepository) Create(ctx context.Context, c *domain.Category) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Categories[c.ID] = c
	return nil
}

// FindAll returns all categories sorted by Name.
func (r *InMemoryCategoryRepository) FindAll(ctx context.Context) ([]*domain.Category, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	categories := make([]*domain.Category, 0, len(r.store.Categories))
	for _, c := range r.store.Categories {
		categories = append(categories, c)
	}
	sort.Slice(categories, func(i, j int) bool {
		return categories[i].Name < categories[j].Name
	})
	return categories, nil
}

// FindBySlug retrieves a Category by its slug.
func (r *InMemoryCategoryRepository) FindBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	for _, c := range r.store.Categories {
		if c.Slug == slug {
			return c, nil
		}
	}
	return nil, errors.New("category not found")
}
