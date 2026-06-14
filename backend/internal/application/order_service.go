package application

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/ports"
)

// OrderServiceImpl implements ports.OrderService.
type OrderServiceImpl struct {
	orderRepo   ports.OrderRepository
	cartRepo    ports.CartRepository
	variantRepo ports.VariantRepository
	productRepo ports.ProductRepository
}

// NewOrderService creates and returns a new OrderServiceImpl.
func NewOrderService(
	orderRepo ports.OrderRepository,
	cartRepo ports.CartRepository,
	variantRepo ports.VariantRepository,
	productRepo ports.ProductRepository,
) ports.OrderService {
	return &OrderServiceImpl{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		variantRepo: variantRepo,
		productRepo: productRepo,
	}
}

// ListOrders returns all orders for the given user.
func (s *OrderServiceImpl) ListOrders(userID string) ([]*domain.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}

// GetOrder retrieves a specific order and validates the user owns it.
func (s *OrderServiceImpl) GetOrder(userID, orderID string) (*domain.Order, []*domain.OrderItem, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, nil, fmt.Errorf("ORDER_NOT_FOUND: order not found")
	}
	if order.UserID != userID {
		return nil, nil, fmt.Errorf("AUTH_UNAUTHORIZED: you do not own this order")
	}
	items, err := s.orderRepo.FindItemsByOrderID(orderID)
	if err != nil {
		return nil, nil, err
	}
	return order, items, nil
}

// Checkout converts the user's cart into a new order, deducting stock.
func (s *OrderServiceImpl) Checkout(userID string) (*domain.Order, error) {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	cartItems, err := s.cartRepo.FindItemsByCartID(cart.ID)
	if err != nil {
		return nil, err
	}
	if len(cartItems) == 0 {
		return nil, fmt.Errorf("VALIDATION_ERROR: cart is empty")
	}

	// Pre-validate all items before any modifications
	type itemData struct {
		cartItem *domain.CartItem
		variant  *domain.ProductVariant
		product  *domain.Product
	}
	var items []itemData

	for _, ci := range cartItems {
		variant, err := s.variantRepo.FindByID(ci.VariantID)
		if err != nil {
			return nil, fmt.Errorf("VARIANT_NOT_FOUND: variant not found")
		}
		if variant.Stock < ci.Quantity {
			return nil, fmt.Errorf("VARIANT_OUT_OF_STOCK: not enough stock for variant %s", ci.VariantID)
		}
		product, err := s.productRepo.FindByID(variant.ProductID)
		if err != nil {
			return nil, fmt.Errorf("PRODUCT_NOT_FOUND: product not found")
		}
		items = append(items, itemData{cartItem: ci, variant: variant, product: product})
	}

	// Calculate total
	var totalPrice float64
	for _, d := range items {
		totalPrice += d.product.Price * float64(d.cartItem.Quantity)
	}

	// Create order
	now := time.Now()
	order := &domain.Order{
		ID:         uuid.NewString(),
		UserID:     userID,
		Status:     "pending",
		TotalPrice: totalPrice,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	// Create order items and deduct stock
	for _, d := range items {
		orderItem := &domain.OrderItem{
			ID:        uuid.NewString(),
			OrderID:   order.ID,
			VariantID: d.cartItem.VariantID,
			Quantity:  d.cartItem.Quantity,
			Price:     d.product.Price,
		}
		if err := s.orderRepo.AddItem(orderItem); err != nil {
			return nil, err
		}
		if err := s.variantRepo.UpdateStock(d.cartItem.VariantID, -d.cartItem.Quantity); err != nil {
			return nil, err
		}
	}

	// Clear the cart
	if err := s.cartRepo.ClearCart(cart.ID); err != nil {
		return nil, err
	}

	return order, nil
}

// Pay transitions a pending order to paid status.
func (s *OrderServiceImpl) Pay(userID, orderID string) (*domain.Order, error) {
	order, _, err := s.GetOrder(userID, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "pending" {
		return nil, fmt.Errorf("ORDER_ALREADY_PAID: order is not in pending status")
	}
	if err := s.orderRepo.UpdateStatus(orderID, "paid"); err != nil {
		return nil, err
	}
	order.Status = "paid"
	return order, nil
}

// CancelOrder cancels a pending or paid order and restores stock.
func (s *OrderServiceImpl) CancelOrder(userID, orderID string) (*domain.Order, error) {
	order, _, err := s.GetOrder(userID, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != "pending" && order.Status != "paid" {
		return nil, fmt.Errorf("ORDER_CANNOT_CANCEL: order cannot be cancelled at this stage")
	}

	// Restore stock
	items, err := s.orderRepo.FindItemsByOrderID(orderID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if err := s.variantRepo.UpdateStock(item.VariantID, item.Quantity); err != nil {
			return nil, err
		}
	}

	if err := s.orderRepo.UpdateStatus(orderID, "cancelled"); err != nil {
		return nil, err
	}
	order.Status = "cancelled"
	return order, nil
}
