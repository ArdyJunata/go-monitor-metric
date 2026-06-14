package repository

import (
	"context"

	"errors"
	"sort"
	"strings"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

// InMemoryProductRepository implements ports.ProductRepository using the shared MemoryStore.
type InMemoryProductRepository struct {
	store *store.MemoryStore
}

// NewProductRepository creates a new InMemoryProductRepository.
func NewProductRepository(s *store.MemoryStore) ports.ProductRepository {
	return &InMemoryProductRepository{store: s}
}

// Create persists a new Product.
func (r *InMemoryProductRepository) Create(ctx context.Context, p *domain.Product) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Products[p.ID] = p
	return nil
}

// FindByID retrieves a Product by ID.
func (r *InMemoryProductRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	p, ok := r.store.Products[id]
	if !ok {
		return nil, errors.New("product not found")
	}
	return p, nil
}

// FindAll returns products matching the given filter with pagination.
func (r *InMemoryProductRepository) FindAll(ctx context.Context, filter ports.ProductFilter) ([]*domain.Product, int, error) {
	r.store.RLock()
	defer r.store.RUnlock()

	var matched []*domain.Product

	for _, p := range r.store.Products {
		// Category filter (case-insensitive)
		if filter.Category != "" && !strings.EqualFold(p.Category, filter.Category) {
			continue
		}

		// Search filter (substring match on Name or Description)
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(p.Name), search) &&
				!strings.Contains(strings.ToLower(p.Description), search) {
				continue
			}
		}

		// Price range filter
		if filter.MinPrice > 0 && p.Price < filter.MinPrice {
			continue
		}
		if filter.MaxPrice > 0 && p.Price > filter.MaxPrice {
			continue
		}

		// Color/Size filter: product included only if at least one variant matches both
		if filter.Color != "" || filter.Size != "" {
			hasMatch := false
			for _, v := range r.store.Variants {
				if v.ProductID != p.ID {
					continue
				}
				colorOk := filter.Color == "" || strings.EqualFold(v.Color, filter.Color)
				sizeOk := filter.Size == "" || v.Size == filter.Size
				if colorOk && sizeOk {
					hasMatch = true
					break
				}
			}
			if !hasMatch {
				continue
			}
		}

		matched = append(matched, p)
	}

	// Sort by name for stable pagination
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Name < matched[j].Name
	})

	total := len(matched)

	// Pagination
	page := filter.Page
	limit := filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 12
	}
	start := (page - 1) * limit
	if start >= total {
		return []*domain.Product{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}

	return matched[start:end], total, nil
}

// FindFeatured returns all products marked as featured.
func (r *InMemoryProductRepository) FindFeatured(ctx context.Context) ([]*domain.Product, error) {
	r.store.RLock()
	defer r.store.RUnlock()

	var featured []*domain.Product
	for _, p := range r.store.Products {
		if p.IsFeatured {
			featured = append(featured, p)
		}
	}
	return featured, nil
}

// FindByCategorySlug returns all products matching the category identified by slug.
func (r *InMemoryProductRepository) FindByCategorySlug(ctx context.Context, slug string) ([]*domain.Product, error) {
	r.store.RLock()
	defer r.store.RUnlock()

	// Find category by slug first (under lock)
	var categoryName string
	for _, c := range r.store.Categories {
		if c.Slug == slug {
			categoryName = c.Name
			break
		}
	}
	if categoryName == "" {
		return nil, errors.New("category not found")
	}

	var products []*domain.Product
	for _, p := range r.store.Products {
		if strings.EqualFold(p.Category, categoryName) {
			products = append(products, p)
		}
	}
	return products, nil
}

// InMemoryVariantRepository implements ports.VariantRepository using the shared MemoryStore.
type InMemoryVariantRepository struct {
	store *store.MemoryStore
}

// NewVariantRepository creates a new InMemoryVariantRepository.
func NewVariantRepository(s *store.MemoryStore) ports.VariantRepository {
	return &InMemoryVariantRepository{store: s}
}

// Create persists a new ProductVariant.
func (r *InMemoryVariantRepository) Create(ctx context.Context, v *domain.ProductVariant) error {
	r.store.Lock()
	defer r.store.Unlock()
	r.store.Variants[v.ID] = v
	return nil
}

// FindByID retrieves a ProductVariant by ID.
func (r *InMemoryVariantRepository) FindByID(ctx context.Context, id string) (*domain.ProductVariant, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	v, ok := r.store.Variants[id]
	if !ok {
		return nil, errors.New("variant not found")
	}
	return v, nil
}

// FindByProductID retrieves all variants for a given product.
func (r *InMemoryVariantRepository) FindByProductID(ctx context.Context, productID string) ([]*domain.ProductVariant, error) {
	r.store.RLock()
	defer r.store.RUnlock()
	var variants []*domain.ProductVariant
	for _, v := range r.store.Variants {
		if v.ProductID == productID {
			variants = append(variants, v)
		}
	}
	return variants, nil
}

// UpdateStock adjusts the stock for a variant by the given delta (can be negative to deduct).
// Returns an error if the resulting stock would go below zero.
func (r *InMemoryVariantRepository) UpdateStock(ctx context.Context, variantID string, delta int) error {
	r.store.Lock()
	defer r.store.Unlock()
	v, ok := r.store.Variants[variantID]
	if !ok {
		return errors.New("variant not found")
	}
	newStock := v.Stock + delta
	if newStock < 0 {
		return errors.New("VARIANT_OUT_OF_STOCK")
	}
	v.Stock = newStock
	return nil
}
