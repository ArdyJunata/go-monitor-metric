package application_test

import (
	"sneakfeet/internal/ports"

	"context"

	"strings"
	"testing"

	"sneakfeet/internal/adapters/repository"
	"sneakfeet/internal/application"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/domain"
)

func newUserSvc() ports.UserService {
	s := store.NewMemoryStore()
	userRepo := repository.NewUserRepository(s)
	cartRepo := repository.NewCartRepository(s)
	wishlistRepo := repository.NewWishlistRepository(s)
	return application.NewUserService(userRepo, cartRepo, wishlistRepo, "test-secret")
}

// ────────────────────────────────────────────────────
// UserService tests
// ────────────────────────────────────────────────────

func TestUserService_Register_Success(t *testing.T) {
	svc := newUserSvc()
	user, err := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("expected alice@example.com, got %s", user.Email)
	}
	if user.Role != "customer" {
		t.Errorf("expected role customer, got %s", user.Role)
	}
	if user.PasswordHash == "" {
		t.Error("expected non-empty PasswordHash")
	}
}

func TestUserService_Register_DuplicateEmail(t *testing.T) {
	svc := newUserSvc()
	_, _ = svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	_, err := svc.Register(context.Background(), "Alice2", "alice@example.com", "password456")
	if err == nil {
		t.Fatal("expected AUTH_EMAIL_TAKEN error, got nil")
	}
	if !strings.Contains(err.Error(), "AUTH_EMAIL_TAKEN") {
		t.Errorf("expected AUTH_EMAIL_TAKEN in error, got: %v", err)
	}
}

func TestUserService_Register_ShortPassword(t *testing.T) {
	svc := newUserSvc()
	_, err := svc.Register(context.Background(), "Bob", "bob@example.com", "short")
	if err == nil {
		t.Fatal("expected VALIDATION_ERROR for short password, got nil")
	}
	if !strings.Contains(err.Error(), "VALIDATION_ERROR") {
		t.Errorf("expected VALIDATION_ERROR in error, got: %v", err)
	}
}

func TestUserService_Register_InvalidEmail(t *testing.T) {
	svc := newUserSvc()
	_, err := svc.Register(context.Background(), "Bob", "notanemail", "password123")
	if err == nil {
		t.Fatal("expected VALIDATION_ERROR for invalid email, got nil")
	}
	if !strings.Contains(err.Error(), "VALIDATION_ERROR") {
		t.Errorf("expected VALIDATION_ERROR, got: %v", err)
	}
}

func TestUserService_Register_EmptyName(t *testing.T) {
	svc := newUserSvc()
	_, err := svc.Register(context.Background(), "", "test@example.com", "password123")
	if err == nil {
		t.Fatal("expected VALIDATION_ERROR for empty name, got nil")
	}
}

func TestUserService_Login_Success(t *testing.T) {
	svc := newUserSvc()
	_, _ = svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	token, user, err := svc.Login(context.Background(), "alice@example.com", "password123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty JWT token")
	}
	if user.Email != "alice@example.com" {
		t.Errorf("expected alice@example.com, got %s", user.Email)
	}
}

func TestUserService_Login_WrongPassword(t *testing.T) {
	svc := newUserSvc()
	_, _ = svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	_, _, err := svc.Login(context.Background(), "alice@example.com", "wrongpassword")
	if err == nil {
		t.Fatal("expected AUTH_INVALID_CREDENTIALS, got nil")
	}
	if !strings.Contains(err.Error(), "AUTH_INVALID_CREDENTIALS") {
		t.Errorf("expected AUTH_INVALID_CREDENTIALS, got: %v", err)
	}
}

func TestUserService_Login_UnknownEmail(t *testing.T) {
	svc := newUserSvc()
	_, _, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	if err == nil {
		t.Fatal("expected AUTH_INVALID_CREDENTIALS, got nil")
	}
}

func TestUserService_ChangePassword_Success(t *testing.T) {
	svc := newUserSvc()
	user, _ := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	err := svc.ChangePassword(context.Background(), user.ID, "password123", "newpassword456")
	if err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}
	// Verify new password works
	_, _, err = svc.Login(context.Background(), "alice@example.com", "newpassword456")
	if err != nil {
		t.Fatalf("Login with new password failed: %v", err)
	}
}

func TestUserService_ChangePassword_WrongOld(t *testing.T) {
	svc := newUserSvc()
	user, _ := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	err := svc.ChangePassword(context.Background(), user.ID, "wrongold", "newpassword456")
	if err == nil {
		t.Fatal("expected error for wrong old password, got nil")
	}
}

func TestUserService_UpdateProfile_EmailTaken(t *testing.T) {
	svc := newUserSvc()
	u1, _ := svc.Register(context.Background(), "Alice", "alice@example.com", "password123")
	_, _ = svc.Register(context.Background(), "Bob", "bob@example.com", "password123")

	_, err := svc.UpdateProfile(context.Background(), u1.ID, "Alice", "bob@example.com")
	if err == nil {
		t.Fatal("expected AUTH_EMAIL_TAKEN, got nil")
	}
	if !strings.Contains(err.Error(), "AUTH_EMAIL_TAKEN") {
		t.Errorf("expected AUTH_EMAIL_TAKEN, got: %v", err)
	}
}

// ────────────────────────────────────────────────────
// CartService tests
// ────────────────────────────────────────────────────

func setupCartSvc() (ports.CartService, *store.MemoryStore) {
	s := store.NewMemoryStore()
	// Create cart for user "u1"
	s.Lock()
	s.Carts["cart1"] = &domain.Cart{ID: "cart1", UserID: "u1"}
	s.Variants["v1"] = &domain.ProductVariant{ID: "v1", ProductID: "p1", Stock: 10, Size: "42", Color: "Black"}
	s.Variants["v2"] = &domain.ProductVariant{ID: "v2", ProductID: "p1", Stock: 0, Size: "43", Color: "White"}
	s.Unlock()

	cartRepo := repository.NewCartRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	return application.NewCartService(cartRepo, variantRepo), s
}

func TestCartService_AddItem_Success(t *testing.T) {
	svc, _ := setupCartSvc()
	item, err := svc.AddItem(context.Background(), "u1", "v1", 2)
	if err != nil {
		t.Fatalf("AddItem failed: %v", err)
	}
	if item.Quantity != 2 {
		t.Errorf("expected quantity 2, got %d", item.Quantity)
	}
}

func TestCartService_AddItem_OutOfStock(t *testing.T) {
	svc, _ := setupCartSvc()
	_, err := svc.AddItem(context.Background(), "u1", "v2", 1)
	if err == nil {
		t.Fatal("expected VARIANT_OUT_OF_STOCK, got nil")
	}
	if !strings.Contains(err.Error(), "VARIANT_OUT_OF_STOCK") {
		t.Errorf("expected VARIANT_OUT_OF_STOCK, got: %v", err)
	}
}

func TestCartService_AddItem_VariantNotFound(t *testing.T) {
	svc, _ := setupCartSvc()
	_, err := svc.AddItem(context.Background(), "u1", "nonexistent", 1)
	if err == nil {
		t.Fatal("expected VARIANT_NOT_FOUND, got nil")
	}
	if !strings.Contains(err.Error(), "VARIANT_NOT_FOUND") {
		t.Errorf("expected VARIANT_NOT_FOUND, got: %v", err)
	}
}

func TestCartService_AddItem_Merge(t *testing.T) {
	svc, _ := setupCartSvc()
	_, _ = svc.AddItem(context.Background(), "u1", "v1", 2)
	item, err := svc.AddItem(context.Background(), "u1", "v1", 3)
	if err != nil {
		t.Fatalf("AddItem merge failed: %v", err)
	}
	if item.Quantity != 5 {
		t.Errorf("expected merged quantity 5, got %d", item.Quantity)
	}
}

func TestCartService_RemoveItem(t *testing.T) {
	svc, _ := setupCartSvc()
	item, _ := svc.AddItem(context.Background(), "u1", "v1", 2)
	err := svc.RemoveItem(context.Background(), "u1", item.ID)
	if err != nil {
		t.Fatalf("RemoveItem failed: %v", err)
	}
}

func TestCartService_RemoveItem_NotFound(t *testing.T) {
	svc, _ := setupCartSvc()
	err := svc.RemoveItem(context.Background(), "u1", "nonexistent")
	if err == nil {
		t.Fatal("expected CART_ITEM_NOT_FOUND, got nil")
	}
}

func TestCartService_ClearCart(t *testing.T) {
	svc, _ := setupCartSvc()
	_, _ = svc.AddItem(context.Background(), "u1", "v1", 2)
	err := svc.ClearCart(context.Background(), "u1")
	if err != nil {
		t.Fatalf("ClearCart failed: %v", err)
	}
	_, items, _ := svc.GetCart(context.Background(), "u1")
	if len(items) != 0 {
		t.Errorf("expected empty cart after clear, got %d items", len(items))
	}
}

// ────────────────────────────────────────────────────
// OrderService tests
// ────────────────────────────────────────────────────

func setupOrderSvc() (ports.OrderService, *store.MemoryStore) {
	s := store.NewMemoryStore()

	s.Lock()
	s.Carts["cart1"] = &domain.Cart{ID: "cart1", UserID: "u1"}
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Test Shoe", Price: 100000, Category: "Running"}
	s.Variants["v1"] = &domain.ProductVariant{ID: "v1", ProductID: "p1", Stock: 10}
	s.CartItems["ci1"] = &domain.CartItem{ID: "ci1", CartID: "cart1", VariantID: "v1", Quantity: 2}
	s.Unlock()

	orderRepo := repository.NewOrderRepository(s)
	cartRepo := repository.NewCartRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	productRepo := repository.NewProductRepository(s)
	return application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo), s
}

func TestOrderService_Checkout_Success(t *testing.T) {
	svc, s := setupOrderSvc()
	order, err := svc.Checkout(context.Background(), "u1")
	if err != nil {
		t.Fatalf("Checkout failed: %v", err)
	}
	if order.Status != "pending" {
		t.Errorf("expected status pending, got %s", order.Status)
	}
	if order.TotalPrice != 200000 {
		t.Errorf("expected total 200000, got %f", order.TotalPrice)
	}
	// Verify stock was deducted
	s.RLock()
	v := s.Variants["v1"]
	s.RUnlock()
	if v.Stock != 8 {
		t.Errorf("expected stock 8 after checkout, got %d", v.Stock)
	}
	// Verify cart was cleared
	s.RLock()
	cartItemCount := 0
	for _, ci := range s.CartItems {
		if ci.CartID == "cart1" {
			cartItemCount++
		}
	}
	s.RUnlock()
	if cartItemCount != 0 {
		t.Errorf("expected empty cart after checkout, got %d items", cartItemCount)
	}
}

func TestOrderService_Checkout_EmptyCart(t *testing.T) {
	s := store.NewMemoryStore()
	s.Lock()
	s.Carts["cart1"] = &domain.Cart{ID: "cart1", UserID: "u1"}
	s.Unlock()

	orderRepo := repository.NewOrderRepository(s)
	cartRepo := repository.NewCartRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	productRepo := repository.NewProductRepository(s)
	svc := application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo)

	_, err := svc.Checkout(context.Background(), "u1")
	if err == nil {
		t.Fatal("expected error for empty cart, got nil")
	}
}

func TestOrderService_Pay_Success(t *testing.T) {
	svc, _ := setupOrderSvc()
	order, _ := svc.Checkout(context.Background(), "u1")
	paid, err := svc.Pay(context.Background(), "u1", order.ID)
	if err != nil {
		t.Fatalf("Pay failed: %v", err)
	}
	if paid.Status != "paid" {
		t.Errorf("expected status paid, got %s", paid.Status)
	}
}

func TestOrderService_Pay_AlreadyPaid(t *testing.T) {
	svc, _ := setupOrderSvc()
	order, _ := svc.Checkout(context.Background(), "u1")
	_, _ = svc.Pay(context.Background(), "u1", order.ID)
	_, err := svc.Pay(context.Background(), "u1", order.ID)
	if err == nil {
		t.Fatal("expected ORDER_ALREADY_PAID, got nil")
	}
	if !strings.Contains(err.Error(), "ORDER_ALREADY_PAID") {
		t.Errorf("expected ORDER_ALREADY_PAID, got: %v", err)
	}
}

func TestOrderService_CancelOrder_Pending(t *testing.T) {
	svc, s := setupOrderSvc()
	order, _ := svc.Checkout(context.Background(), "u1")
	cancelled, err := svc.CancelOrder(context.Background(), "u1", order.ID)
	if err != nil {
		t.Fatalf("CancelOrder failed: %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Errorf("expected cancelled, got %s", cancelled.Status)
	}
	// Stock should be restored
	s.RLock()
	v := s.Variants["v1"]
	s.RUnlock()
	if v.Stock != 10 {
		t.Errorf("expected stock restored to 10, got %d", v.Stock)
	}
}

func TestOrderService_CancelOrder_Paid(t *testing.T) {
	svc, _ := setupOrderSvc()
	order, _ := svc.Checkout(context.Background(), "u1")
	paid, _ := svc.Pay(context.Background(), "u1", order.ID)
	cancelled, err := svc.CancelOrder(context.Background(), "u1", paid.ID)
	if err != nil {
		t.Fatalf("CancelOrder on paid order failed: %v", err)
	}
	if cancelled.Status != "cancelled" {
		t.Errorf("expected cancelled, got %s", cancelled.Status)
	}
}

func TestOrderService_CancelOrder_CannotCancelDelivered(t *testing.T) {
	s := store.NewMemoryStore()
	s.Lock()
	s.Orders["o1"] = &domain.Order{ID: "o1", UserID: "u1", Status: "delivered"}
	s.Unlock()

	orderRepo := repository.NewOrderRepository(s)
	cartRepo := repository.NewCartRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	productRepo := repository.NewProductRepository(s)
	svc := application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo)

	_, err := svc.CancelOrder(context.Background(), "u1", "o1")
	if err == nil {
		t.Fatal("expected ORDER_CANNOT_CANCEL for delivered order, got nil")
	}
	if !strings.Contains(err.Error(), "ORDER_CANNOT_CANCEL") {
		t.Errorf("expected ORDER_CANNOT_CANCEL, got: %v", err)
	}
}

// ────────────────────────────────────────────────────
// ReviewService tests
// ────────────────────────────────────────────────────

func setupReviewSvc() (ports.ReviewService, *store.MemoryStore) {
	s := store.NewMemoryStore()

	s.Lock()
	// Delivered order for u1 containing product p1 (via variant v1)
	s.Orders["o1"] = &domain.Order{ID: "o1", UserID: "u1", Status: "delivered"}
	s.OrderItems["oi1"] = &domain.OrderItem{ID: "oi1", OrderID: "o1", VariantID: "v1", Quantity: 1}
	s.Variants["v1"] = &domain.ProductVariant{ID: "v1", ProductID: "p1"}
	s.Unlock()

	reviewRepo := repository.NewReviewRepository(s)
	orderRepo := repository.NewOrderRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	return application.NewReviewService(reviewRepo, orderRepo, variantRepo), s
}

func TestReviewService_Submit_Success(t *testing.T) {
	svc, _ := setupReviewSvc()
	review, err := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 5, "Great shoe!")
	if err != nil {
		t.Fatalf("SubmitReview failed: %v", err)
	}
	if review.Rating != 5 {
		t.Errorf("expected rating 5, got %d", review.Rating)
	}
}

func TestReviewService_Submit_InvalidRating(t *testing.T) {
	svc, _ := setupReviewSvc()
	_, err := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 6, "Great!")
	if err == nil {
		t.Fatal("expected VALIDATION_ERROR for rating > 5, got nil")
	}
	if !strings.Contains(err.Error(), "VALIDATION_ERROR") {
		t.Errorf("expected VALIDATION_ERROR, got: %v", err)
	}
}

func TestReviewService_Submit_ZeroRating(t *testing.T) {
	svc, _ := setupReviewSvc()
	_, err := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 0, "Hmm")
	if err == nil {
		t.Fatal("expected VALIDATION_ERROR for rating 0, got nil")
	}
}

func TestReviewService_Submit_NoDeliveredOrder(t *testing.T) {
	s := store.NewMemoryStore()
	reviewRepo := repository.NewReviewRepository(s)
	orderRepo := repository.NewOrderRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	svc := application.NewReviewService(reviewRepo, orderRepo, variantRepo)

	_, err := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 4, "Nice")
	if err == nil {
		t.Fatal("expected REVIEW_NO_DELIVERED_ORDER, got nil")
	}
	if !strings.Contains(err.Error(), "REVIEW_NO_DELIVERED_ORDER") {
		t.Errorf("expected REVIEW_NO_DELIVERED_ORDER, got: %v", err)
	}
}

func TestReviewService_Submit_Duplicate(t *testing.T) {
	svc, _ := setupReviewSvc()
	_, _ = svc.SubmitReview(context.Background(), "u1", "p1", "o1", 5, "Great!")
	_, err := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 4, "Again")
	if err == nil {
		t.Fatal("expected REVIEW_ALREADY_SUBMITTED, got nil")
	}
	if !strings.Contains(err.Error(), "REVIEW_ALREADY_SUBMITTED") {
		t.Errorf("expected REVIEW_ALREADY_SUBMITTED, got: %v", err)
	}
}

func TestReviewService_Delete_Success(t *testing.T) {
	svc, _ := setupReviewSvc()
	review, _ := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 5, "Great!")
	err := svc.DeleteReview(context.Background(), "u1", review.ID)
	if err != nil {
		t.Fatalf("DeleteReview failed: %v", err)
	}
}

func TestReviewService_Delete_NotOwner(t *testing.T) {
	svc, _ := setupReviewSvc()
	review, _ := svc.SubmitReview(context.Background(), "u1", "p1", "o1", 5, "Great!")
	err := svc.DeleteReview(context.Background(), "u2", review.ID)
	if err == nil {
		t.Fatal("expected error for non-owner delete, got nil")
	}
}

// ────────────────────────────────────────────────────
// WishlistService tests
// ────────────────────────────────────────────────────

func setupWishlistSvc() (ports.WishlistService, *store.MemoryStore) {
	s := store.NewMemoryStore()
	s.Lock()
	s.Wishlists["wl1"] = &domain.Wishlist{ID: "wl1", UserID: "u1"}
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Test Shoe", Category: "Casual", Price: 100000}
	s.Unlock()

	wishlistRepo := repository.NewWishlistRepository(s)
	productRepo := repository.NewProductRepository(s)
	return application.NewWishlistService(wishlistRepo, productRepo), s
}

func TestWishlistService_AddItem_Success(t *testing.T) {
	svc, _ := setupWishlistSvc()
	item, err := svc.AddItem(context.Background(), "u1", "p1")
	if err != nil {
		t.Fatalf("AddItem failed: %v", err)
	}
	if item.ProductID != "p1" {
		t.Errorf("expected product p1, got %s", item.ProductID)
	}
}

func TestWishlistService_AddItem_Idempotent(t *testing.T) {
	svc, _ := setupWishlistSvc()
	item1, _ := svc.AddItem(context.Background(), "u1", "p1")
	item2, _ := svc.AddItem(context.Background(), "u1", "p1")
	if item1.ID != item2.ID {
		t.Error("expected idempotent add to return same item")
	}
}

func TestWishlistService_AddItem_ProductNotFound(t *testing.T) {
	svc, _ := setupWishlistSvc()
	_, err := svc.AddItem(context.Background(), "u1", "nonexistent")
	if err == nil {
		t.Fatal("expected PRODUCT_NOT_FOUND, got nil")
	}
}

func TestWishlistService_RemoveItem_Success(t *testing.T) {
	svc, _ := setupWishlistSvc()
	item, _ := svc.AddItem(context.Background(), "u1", "p1")
	err := svc.RemoveItem(context.Background(), "u1", item.ID)
	if err != nil {
		t.Fatalf("RemoveItem failed: %v", err)
	}
}

func TestWishlistService_RemoveItem_NotOwner(t *testing.T) {
	s := store.NewMemoryStore()
	s.Lock()
	s.Wishlists["wl1"] = &domain.Wishlist{ID: "wl1", UserID: "u1"}
	s.Wishlists["wl2"] = &domain.Wishlist{ID: "wl2", UserID: "u2"}
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Test Shoe", Price: 100000}
	s.Unlock()

	wishlistRepo := repository.NewWishlistRepository(s)
	productRepo := repository.NewProductRepository(s)
	svc := application.NewWishlistService(wishlistRepo, productRepo)

	item, _ := svc.AddItem(context.Background(), "u1", "p1")
	// u2 tries to remove u1's item
	err := svc.RemoveItem(context.Background(), "u2", item.ID)
	if err == nil {
		t.Fatal("expected error for non-owner remove, got nil")
	}
}
