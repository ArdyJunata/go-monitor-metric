package application

import (
	"fmt"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/ports"
)

// ProductServiceImpl implements ports.ProductService.
type ProductServiceImpl struct {
	productRepo  ports.ProductRepository
	variantRepo  ports.VariantRepository
	categoryRepo ports.CategoryRepository
}

// NewProductService creates and returns a new ProductServiceImpl.
func NewProductService(
	productRepo ports.ProductRepository,
	variantRepo ports.VariantRepository,
	categoryRepo ports.CategoryRepository,
) ports.ProductService {
	return &ProductServiceImpl{
		productRepo:  productRepo,
		variantRepo:  variantRepo,
		categoryRepo: categoryRepo,
	}
}

// ListProducts returns a paginated, filtered list of products.
func (s *ProductServiceImpl) ListProducts(filter ports.ProductFilter) ([]*domain.Product, int, error) {
	return s.productRepo.FindAll(filter)
}

// GetFeatured returns products marked as featured.
func (s *ProductServiceImpl) GetFeatured() ([]*domain.Product, error) {
	return s.productRepo.FindFeatured()
}

// GetByID retrieves a product by ID, returning PRODUCT_NOT_FOUND if missing.
func (s *ProductServiceImpl) GetByID(id string) (*domain.Product, error) {
	p, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("PRODUCT_NOT_FOUND: product with ID %s not found", id)
	}
	return p, nil
}

// GetVariants retrieves all size/color variants for a product.
func (s *ProductServiceImpl) GetVariants(productID string) ([]*domain.ProductVariant, error) {
	// Confirm product exists
	if _, err := s.GetByID(productID); err != nil {
		return nil, err
	}
	return s.variantRepo.FindByProductID(productID)
}

// GetCategories returns all categories.
func (s *ProductServiceImpl) GetCategories() ([]*domain.Category, error) {
	return s.categoryRepo.FindAll()
}

// GetProductsByCategory returns all products in the category identified by slug.
func (s *ProductServiceImpl) GetProductsByCategory(slug string) ([]*domain.Product, error) {
	_, err := s.categoryRepo.FindBySlug(slug)
	if err != nil {
		return nil, fmt.Errorf("PRODUCT_NOT_FOUND: category with slug %s not found", slug)
	}
	return s.productRepo.FindByCategorySlug(slug)
}
