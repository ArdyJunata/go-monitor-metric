package application

import (
	"fmt"

	"github.com/google/uuid"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/ports"
)

// WishlistServiceImpl implements ports.WishlistService.
type WishlistServiceImpl struct {
	wishlistRepo ports.WishlistRepository
	productRepo  ports.ProductRepository
}

// NewWishlistService creates and returns a new WishlistServiceImpl.
func NewWishlistService(wishlistRepo ports.WishlistRepository, productRepo ports.ProductRepository) ports.WishlistService {
	return &WishlistServiceImpl{
		wishlistRepo: wishlistRepo,
		productRepo:  productRepo,
	}
}

// GetWishlist retrieves the wishlist and its items for the given user.
func (s *WishlistServiceImpl) GetWishlist(userID string) (*domain.Wishlist, []*domain.WishlistItem, error) {
	wishlist, err := s.wishlistRepo.FindByUserID(userID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.wishlistRepo.FindItemsByWishlistID(wishlist.ID)
	if err != nil {
		return nil, nil, err
	}
	return wishlist, items, nil
}

// AddItem adds a product to the user's wishlist (idempotent — no duplicate error).
func (s *WishlistServiceImpl) AddItem(userID, productID string) (*domain.WishlistItem, error) {
	// Confirm product exists
	if _, err := s.productRepo.FindByID(productID); err != nil {
		return nil, fmt.Errorf("PRODUCT_NOT_FOUND: product not found")
	}

	wishlist, err := s.wishlistRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Check if already in wishlist (idempotent)
	items, err := s.wishlistRepo.FindItemsByWishlistID(wishlist.ID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.ProductID == productID {
			return item, nil
		}
	}

	// New wishlist item
	newItem := &domain.WishlistItem{
		ID:         uuid.NewString(),
		WishlistID: wishlist.ID,
		ProductID:  productID,
	}
	if err := s.wishlistRepo.AddItem(newItem); err != nil {
		return nil, err
	}
	return newItem, nil
}

// RemoveItem removes a product from the user's wishlist.
func (s *WishlistServiceImpl) RemoveItem(userID, itemID string) error {
	item, err := s.wishlistRepo.FindItem(itemID)
	if err != nil {
		return fmt.Errorf("CART_ITEM_NOT_FOUND: wishlist item not found")
	}

	wishlist, err := s.wishlistRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	if item.WishlistID != wishlist.ID {
		return fmt.Errorf("AUTH_UNAUTHORIZED: not your wishlist item")
	}

	return s.wishlistRepo.DeleteItem(itemID)
}
