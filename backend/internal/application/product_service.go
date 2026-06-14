package application

import (
	"context"
	"sneakfeet/pkg/logger"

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
func (s *ProductServiceImpl) ListProducts(ctx context.Context, filter ports.ProductFilter) ([]*domain.Product, int, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.ListProducts called")
	return s.productRepo.FindAll(ctx, filter)
}

// GetFeatured returns products marked as featured.
func (s *ProductServiceImpl) GetFeatured(ctx context.Context) ([]*domain.Product, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.GetFeatured called")
	return s.productRepo.FindFeatured(ctx)
}

// GetByID retrieves a product by ID, returning PRODUCT_NOT_FOUND if missing.
func (s *ProductServiceImpl) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.GetByID called")
	p, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("PRODUCT_NOT_FOUND: product with ID %s not found", id)
	}
	return p, nil
}

// GetVariants retrieves all size/color variants for a product.
func (s *ProductServiceImpl) GetVariants(ctx context.Context, productID string) ([]*domain.ProductVariant, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.GetVariants called")
	// Confirm product exists
	if _, err := s.GetByID(ctx, productID); err != nil {
		return nil, err
	}
	return s.variantRepo.FindByProductID(ctx, productID)
}

// GetCategories returns all categories.
func (s *ProductServiceImpl) GetCategories(ctx context.Context) ([]*domain.Category, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.GetCategories called")
	return s.categoryRepo.FindAll(ctx)
}

// GetProductsByCategory returns all products in the category identified by slug.
func (s *ProductServiceImpl) GetProductsByCategory(ctx context.Context, slug string) ([]*domain.Product, error) {
	logger.FromContext(ctx).Info("ProductServiceImpl.GetProductsByCategory called")
	_, err := s.categoryRepo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("PRODUCT_NOT_FOUND: category with slug %s not found", slug)
	}
	return s.productRepo.FindByCategorySlug(ctx, slug)
}
