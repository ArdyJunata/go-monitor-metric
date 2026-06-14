package repository_test

import (
	"context"

	"testing"

	"sneakfeet/internal/adapters/repository"
	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/internal/ports"
)

func newTestStore() *store.MemoryStore {
	return store.NewMemoryStore()
}

// ────────────────────────────────────────────────────
// UserRepository tests
// ────────────────────────────────────────────────────

func TestUserRepo_CreateAndFindByID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewUserRepository(s)

	user := &domain.User{ID: "u1", Name: "Alice", Email: "alice@example.com", Role: "customer"}
	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	found, err := repo.FindByID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Email != "alice@example.com" {
		t.Errorf("expected email alice@example.com, got %s", found.Email)
	}
}

func TestUserRepo_FindByID_NotFound(t *testing.T) {
	s := newTestStore()
	repo := repository.NewUserRepository(s)

	_, err := repo.FindByID(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
}

func TestUserRepo_FindByEmail(t *testing.T) {
	s := newTestStore()
	repo := repository.NewUserRepository(s)

	user := &domain.User{ID: "u2", Name: "Bob", Email: "bob@example.com", Role: "customer"}
	_ = repo.Create(context.Background(), user)

	found, err := repo.FindByEmail(context.Background(), "bob@example.com")
	if err != nil {
		t.Fatalf("FindByEmail failed: %v", err)
	}
	if found.ID != "u2" {
		t.Errorf("expected ID u2, got %s", found.ID)
	}
}

func TestUserRepo_FindByEmail_NotFound(t *testing.T) {
	s := newTestStore()
	repo := repository.NewUserRepository(s)

	_, err := repo.FindByEmail(context.Background(), "nobody@example.com")
	if err == nil {
		t.Fatal("expected error for missing email, got nil")
	}
}

func TestUserRepo_Update(t *testing.T) {
	s := newTestStore()
	repo := repository.NewUserRepository(s)

	user := &domain.User{ID: "u3", Name: "Charlie", Email: "charlie@example.com", Role: "customer"}
	_ = repo.Create(context.Background(), user)
	user.Name = "Charles"
	_ = repo.Update(context.Background(), user)

	found, _ := repo.FindByID(context.Background(), "u3")
	if found.Name != "Charles" {
		t.Errorf("expected name Charles, got %s", found.Name)
	}
}

// ────────────────────────────────────────────────────
// ProductRepository tests
// ────────────────────────────────────────────────────

func TestProductRepo_CreateAndFindByID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewProductRepository(s)

	p := &domain.Product{ID: "p1", Name: "Test Shoe", Category: "Running", Price: 100000}
	if err := repo.Create(context.Background(), p); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	found, err := repo.FindByID(context.Background(), "p1")
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Name != "Test Shoe" {
		t.Errorf("expected Test Shoe, got %s", found.Name)
	}
}

func TestProductRepo_FindByID_NotFound(t *testing.T) {
	s := newTestStore()
	repo := repository.NewProductRepository(s)

	_, err := repo.FindByID(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for missing product, got nil")
	}
}

func TestProductRepo_FindAll_Pagination(t *testing.T) {
	s := newTestStore()
	repo := repository.NewProductRepository(s)

	for i := 0; i < 5; i++ {
		p := &domain.Product{
			ID:       string(rune('a' + i)),
			Name:     string(rune('a'+i)) + " Shoe",
			Category: "Casual",
			Price:    float64(100000 * (i + 1)),
		}
		_ = repo.Create(context.Background(), p)
	}

	filter := ports.ProductFilter{Page: 1, Limit: 2}
	products, total, err := repo.FindAll(context.Background(), filter)
	if err != nil {
		t.Fatalf("FindAll failed: %v", err)
	}
	if total != 5 {
		t.Errorf("expected total=5, got %d", total)
	}
	if len(products) != 2 {
		t.Errorf("expected 2 products on page 1, got %d", len(products))
	}
}

func TestProductRepo_FindAll_CategoryFilter(t *testing.T) {
	s := newTestStore()
	repo := repository.NewProductRepository(s)

	_ = repo.Create(context.Background(), &domain.Product{ID: "r1", Name: "Running Shoe", Category: "Running"})
	_ = repo.Create(context.Background(), &domain.Product{ID: "c1", Name: "Casual Shoe", Category: "Casual"})

	filter := ports.ProductFilter{Category: "running", Page: 1, Limit: 10}
	products, total, err := repo.FindAll(context.Background(), filter)
	if err != nil {
		t.Fatalf("FindAll with category filter failed: %v", err)
	}
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}
	if len(products) != 1 || products[0].Category != "Running" {
		t.Errorf("expected 1 Running product, got unexpected result")
	}
}

func TestProductRepo_FindFeatured(t *testing.T) {
	s := newTestStore()
	repo := repository.NewProductRepository(s)

	_ = repo.Create(context.Background(), &domain.Product{ID: "f1", Name: "Featured", IsFeatured: true})
	_ = repo.Create(context.Background(), &domain.Product{ID: "f2", Name: "Regular", IsFeatured: false})

	featured, err := repo.FindFeatured(context.Background())
	if err != nil {
		t.Fatalf("FindFeatured failed: %v", err)
	}
	if len(featured) != 1 {
		t.Errorf("expected 1 featured product, got %d", len(featured))
	}
}

// ────────────────────────────────────────────────────
// VariantRepository tests
// ────────────────────────────────────────────────────

func TestVariantRepo_CreateAndFindByID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewVariantRepository(s)

	v := &domain.ProductVariant{ID: "v1", ProductID: "p1", Size: "42", Color: "Black", Stock: 10}
	if err := repo.Create(context.Background(), v); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	found, err := repo.FindByID(context.Background(), "v1")
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Stock != 10 {
		t.Errorf("expected stock 10, got %d", found.Stock)
	}
}

func TestVariantRepo_FindByProductID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewVariantRepository(s)

	_ = repo.Create(context.Background(), &domain.ProductVariant{ID: "v1", ProductID: "p1"})
	_ = repo.Create(context.Background(), &domain.ProductVariant{ID: "v2", ProductID: "p1"})
	_ = repo.Create(context.Background(), &domain.ProductVariant{ID: "v3", ProductID: "p2"})

	variants, err := repo.FindByProductID(context.Background(), "p1")
	if err != nil {
		t.Fatalf("FindByProductID failed: %v", err)
	}
	if len(variants) != 2 {
		t.Errorf("expected 2 variants for p1, got %d", len(variants))
	}
}

func TestVariantRepo_UpdateStock_Deduct(t *testing.T) {
	s := newTestStore()
	repo := repository.NewVariantRepository(s)

	v := &domain.ProductVariant{ID: "v1", Stock: 10}
	_ = repo.Create(context.Background(), v)

	if err := repo.UpdateStock(context.Background(), "v1", -3); err != nil {
		t.Fatalf("UpdateStock deduct failed: %v", err)
	}
	found, _ := repo.FindByID(context.Background(), "v1")
	if found.Stock != 7 {
		t.Errorf("expected stock 7, got %d", found.Stock)
	}
}

func TestVariantRepo_UpdateStock_Restore(t *testing.T) {
	s := newTestStore()
	repo := repository.NewVariantRepository(s)

	v := &domain.ProductVariant{ID: "v1", Stock: 5}
	_ = repo.Create(context.Background(), v)

	if err := repo.UpdateStock(context.Background(), "v1", 5); err != nil {
		t.Fatalf("UpdateStock restore failed: %v", err)
	}
	found, _ := repo.FindByID(context.Background(), "v1")
	if found.Stock != 10 {
		t.Errorf("expected stock 10, got %d", found.Stock)
	}
}

func TestVariantRepo_UpdateStock_OutOfStock(t *testing.T) {
	s := newTestStore()
	repo := repository.NewVariantRepository(s)

	v := &domain.ProductVariant{ID: "v2", Stock: 2}
	_ = repo.Create(context.Background(), v)

	err := repo.UpdateStock(context.Background(), "v2", -5)
	if err == nil {
		t.Fatal("expected VARIANT_OUT_OF_STOCK error, got nil")
	}
}

// ────────────────────────────────────────────────────
// CartRepository tests
// ────────────────────────────────────────────────────

func TestCartRepo_FindByUserID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewCartRepository(s)

	cart := &domain.Cart{ID: "cart1", UserID: "user1"}
	_ = repo.Create(context.Background(), cart)

	found, err := repo.FindByUserID(context.Background(), "user1")
	if err != nil {
		t.Fatalf("FindByUserID failed: %v", err)
	}
	if found.ID != "cart1" {
		t.Errorf("expected cart1, got %s", found.ID)
	}
}

func TestCartRepo_AddAndClearItems(t *testing.T) {
	s := newTestStore()
	repo := repository.NewCartRepository(s)

	cart := &domain.Cart{ID: "cart1", UserID: "user1"}
	_ = repo.Create(context.Background(), cart)

	item := &domain.CartItem{ID: "ci1", CartID: "cart1", VariantID: "v1", Quantity: 2}
	_ = repo.AddItem(context.Background(), item)

	items, _ := repo.FindItemsByCartID(context.Background(), "cart1")
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}

	_ = repo.ClearCart(context.Background(), "cart1")
	items, _ = repo.FindItemsByCartID(context.Background(), "cart1")
	if len(items) != 0 {
		t.Errorf("expected 0 items after clear, got %d", len(items))
	}
}

func TestCartRepo_UpdateItem(t *testing.T) {
	s := newTestStore()
	repo := repository.NewCartRepository(s)

	_ = repo.Create(context.Background(), &domain.Cart{ID: "cart1", UserID: "user1"})
	item := &domain.CartItem{ID: "ci1", CartID: "cart1", VariantID: "v1", Quantity: 2}
	_ = repo.AddItem(context.Background(), item)

	item.Quantity = 5
	_ = repo.UpdateItem(context.Background(), item)

	found, _ := repo.FindItem(context.Background(), "ci1")
	if found.Quantity != 5 {
		t.Errorf("expected quantity 5, got %d", found.Quantity)
	}
}

func TestCartRepo_DeleteItem(t *testing.T) {
	s := newTestStore()
	repo := repository.NewCartRepository(s)

	_ = repo.Create(context.Background(), &domain.Cart{ID: "cart1", UserID: "user1"})
	item := &domain.CartItem{ID: "ci1", CartID: "cart1", VariantID: "v1", Quantity: 1}
	_ = repo.AddItem(context.Background(), item)

	_ = repo.DeleteItem(context.Background(), "ci1")
	_, err := repo.FindItem(context.Background(), "ci1")
	if err == nil {
		t.Fatal("expected error after delete, got nil")
	}
}

// ────────────────────────────────────────────────────
// OrderRepository tests
// ────────────────────────────────────────────────────

func TestOrderRepo_CreateAndUpdateStatus(t *testing.T) {
	s := newTestStore()
	repo := repository.NewOrderRepository(s)

	order := &domain.Order{ID: "o1", UserID: "u1", Status: "pending", TotalPrice: 100000}
	if err := repo.Create(context.Background(), order); err != nil {
		t.Fatalf("Create order failed: %v", err)
	}

	if err := repo.UpdateStatus(context.Background(), "o1", "paid"); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	found, _ := repo.FindByID(context.Background(), "o1")
	if found.Status != "paid" {
		t.Errorf("expected status paid, got %s", found.Status)
	}
}

func TestOrderRepo_FindByUserID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewOrderRepository(s)

	_ = repo.Create(context.Background(), &domain.Order{ID: "o1", UserID: "u1", Status: "pending"})
	_ = repo.Create(context.Background(), &domain.Order{ID: "o2", UserID: "u1", Status: "paid"})
	_ = repo.Create(context.Background(), &domain.Order{ID: "o3", UserID: "u2", Status: "pending"})

	orders, err := repo.FindByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("FindByUserID failed: %v", err)
	}
	if len(orders) != 2 {
		t.Errorf("expected 2 orders for u1, got %d", len(orders))
	}
}

func TestOrderRepo_AddAndFindItems(t *testing.T) {
	s := newTestStore()
	repo := repository.NewOrderRepository(s)

	_ = repo.Create(context.Background(), &domain.Order{ID: "o1", UserID: "u1", Status: "pending"})
	_ = repo.AddItem(context.Background(), &domain.OrderItem{ID: "oi1", OrderID: "o1", VariantID: "v1", Quantity: 2, Price: 50000})
	_ = repo.AddItem(context.Background(), &domain.OrderItem{ID: "oi2", OrderID: "o1", VariantID: "v2", Quantity: 1, Price: 30000})

	items, err := repo.FindItemsByOrderID(context.Background(), "o1")
	if err != nil {
		t.Fatalf("FindItemsByOrderID failed: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("expected 2 order items, got %d", len(items))
	}
}

// ────────────────────────────────────────────────────
// ReviewRepository tests
// ────────────────────────────────────────────────────

func TestReviewRepo_CreateAndDelete(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	rev := &domain.Review{ID: "r1", UserID: "u1", ProductID: "p1", Rating: 5}
	if err := repo.Create(context.Background(), rev); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	found, err := repo.FindByID(context.Background(), "r1")
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}
	if found.Rating != 5 {
		t.Errorf("expected rating 5, got %d", found.Rating)
	}

	_ = repo.Delete(context.Background(), "r1")
	_, err = repo.FindByID(context.Background(), "r1")
	if err == nil {
		t.Fatal("expected error after delete, got nil")
	}
}

func TestReviewRepo_FindByUserAndProduct(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	_ = repo.Create(context.Background(), &domain.Review{ID: "r1", UserID: "u1", ProductID: "p1", Rating: 4})

	found, err := repo.FindByUserAndProduct(context.Background(), "u1", "p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found == nil {
		t.Fatal("expected to find review, got nil")
	}
	if found.Rating != 4 {
		t.Errorf("expected rating 4, got %d", found.Rating)
	}
}

func TestReviewRepo_FindByUserAndProduct_NotFound(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	result, err := repo.FindByUserAndProduct(context.Background(), "u1", "p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Fatal("expected nil result for missing review")
	}
}

func TestReviewRepo_FindByProductID(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	_ = repo.Create(context.Background(), &domain.Review{ID: "r1", UserID: "u1", ProductID: "p1", Rating: 5})
	_ = repo.Create(context.Background(), &domain.Review{ID: "r2", UserID: "u2", ProductID: "p1", Rating: 3})
	_ = repo.Create(context.Background(), &domain.Review{ID: "r3", UserID: "u1", ProductID: "p2", Rating: 4})

	reviews, err := repo.FindByProductID(context.Background(), "p1")
	if err != nil {
		t.Fatalf("FindByProductID failed: %v", err)
	}
	if len(reviews) != 2 {
		t.Errorf("expected 2 reviews for p1, got %d", len(reviews))
	}
}

func TestReviewRepo_FindDeliveredOrderForUserProduct(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	// Set up: user u1, product p1, order o1 (delivered), with a variant linking to product p1
	// Add order
	s.Lock()
	s.Orders["o1"] = &domain.Order{ID: "o1", UserID: "u1", Status: "delivered"}
	s.OrderItems["oi1"] = &domain.OrderItem{ID: "oi1", OrderID: "o1", VariantID: "v1", Quantity: 1}
	s.Variants["v1"] = &domain.ProductVariant{ID: "v1", ProductID: "p1"}
	s.Unlock()

	order, err := repo.FindDeliveredOrderForUserProduct(context.Background(), "u1", "p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order == nil {
		t.Fatal("expected to find delivered order, got nil")
	}
	if order.ID != "o1" {
		t.Errorf("expected order o1, got %s", order.ID)
	}
}

func TestReviewRepo_FindDeliveredOrder_NotFound(t *testing.T) {
	s := newTestStore()
	repo := repository.NewReviewRepository(s)

	order, err := repo.FindDeliveredOrderForUserProduct(context.Background(), "u99", "p99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order != nil {
		t.Fatal("expected nil order, got non-nil")
	}
}
