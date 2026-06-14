package application

import (
	"fmt"

	"github.com/google/uuid"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/ports"
)

// CartServiceImpl implements ports.CartService.
type CartServiceImpl struct {
	cartRepo    ports.CartRepository
	variantRepo ports.VariantRepository
}

// NewCartService creates and returns a new CartServiceImpl.
func NewCartService(cartRepo ports.CartRepository, variantRepo ports.VariantRepository) ports.CartService {
	return &CartServiceImpl{
		cartRepo:    cartRepo,
		variantRepo: variantRepo,
	}
}

// GetCart retrieves the cart and its items for the given user.
func (s *CartServiceImpl) GetCart(userID string) (*domain.Cart, []*domain.CartItem, error) {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.cartRepo.FindItemsByCartID(cart.ID)
	if err != nil {
		return nil, nil, err
	}
	return cart, items, nil
}

// AddItem adds a product variant to the user's cart, merging if already present.
func (s *CartServiceImpl) AddItem(userID, variantID string, quantity int) (*domain.CartItem, error) {
	// Validate variant exists and has enough stock
	variant, err := s.variantRepo.FindByID(variantID)
	if err != nil {
		return nil, fmt.Errorf("VARIANT_NOT_FOUND: variant not found")
	}
	if variant.Stock < quantity {
		return nil, fmt.Errorf("VARIANT_OUT_OF_STOCK: not enough stock available")
	}

	// Get user's cart
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Check if variant already in cart
	items, err := s.cartRepo.FindItemsByCartID(cart.ID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.VariantID == variantID {
			item.Quantity += quantity
			if err := s.cartRepo.UpdateItem(item); err != nil {
				return nil, err
			}
			return item, nil
		}
	}

	// New cart item
	newItem := &domain.CartItem{
		ID:        uuid.NewString(),
		CartID:    cart.ID,
		VariantID: variantID,
		Quantity:  quantity,
	}
	if err := s.cartRepo.AddItem(newItem); err != nil {
		return nil, err
	}
	return newItem, nil
}

// UpdateItem changes the quantity of an existing cart item.
func (s *CartServiceImpl) UpdateItem(userID, itemID string, quantity int) (*domain.CartItem, error) {
	item, err := s.cartRepo.FindItem(itemID)
	if err != nil {
		return nil, fmt.Errorf("CART_ITEM_NOT_FOUND: cart item not found")
	}

	// Validate ownership
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}
	if item.CartID != cart.ID {
		return nil, fmt.Errorf("CART_ITEM_NOT_FOUND: cart item not found")
	}

	// If quantity is 0, remove the item
	if quantity == 0 {
		if err := s.cartRepo.DeleteItem(itemID); err != nil {
			return nil, err
		}
		return nil, nil
	}

	// Check stock
	variant, err := s.variantRepo.FindByID(item.VariantID)
	if err != nil {
		return nil, fmt.Errorf("VARIANT_NOT_FOUND: variant not found")
	}
	if variant.Stock < quantity {
		return nil, fmt.Errorf("VARIANT_OUT_OF_STOCK: not enough stock available")
	}

	item.Quantity = quantity
	if err := s.cartRepo.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

// RemoveItem removes a specific item from the user's cart.
func (s *CartServiceImpl) RemoveItem(userID, itemID string) error {
	item, err := s.cartRepo.FindItem(itemID)
	if err != nil {
		return fmt.Errorf("CART_ITEM_NOT_FOUND: cart item not found")
	}

	// Validate ownership
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	if item.CartID != cart.ID {
		return fmt.Errorf("CART_ITEM_NOT_FOUND: cart item not found")
	}

	return s.cartRepo.DeleteItem(itemID)
}

// ClearCart removes all items from the user's cart.
func (s *CartServiceImpl) ClearCart(userID string) error {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.ClearCart(cart.ID)
}
