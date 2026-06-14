package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/handler"
	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/adapters/repository"
	"sneakfeet/internal/application"
	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
	pkgjwt "sneakfeet/pkg/jwt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

const testJWTSecret = "test-secret"

func setupRouter() (*gin.Engine, *store.MemoryStore) {
	s := store.NewMemoryStore()

	userRepo := repository.NewUserRepository(s)
	cartRepo := repository.NewCartRepository(s)
	wishlistRepo := repository.NewWishlistRepository(s)
	productRepo := repository.NewProductRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	categoryRepo := repository.NewCategoryRepository(s)
	orderRepo := repository.NewOrderRepository(s)
	reviewRepo := repository.NewReviewRepository(s)

	userSvc := application.NewUserService(userRepo, cartRepo, wishlistRepo, testJWTSecret)
	productSvc := application.NewProductService(productRepo, variantRepo, categoryRepo)
	cartSvc := application.NewCartService(cartRepo, variantRepo)
	wishlistSvc := application.NewWishlistService(wishlistRepo, productRepo)
	orderSvc := application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo)
	reviewSvc := application.NewReviewService(reviewRepo, orderRepo, variantRepo)

	userH := handler.NewUserHandler(userSvc)
	productH := handler.NewProductHandler(productSvc)
	cartH := handler.NewCartHandler(cartSvc)
	wishlistH := handler.NewWishlistHandler(wishlistSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	reviewH := handler.NewReviewHandler(reviewSvc)

	r := gin.New()
	api := r.Group("/api/v1")

	// Public
	api.POST("/auth/register", userH.Register)
	api.POST("/auth/login", userH.Login)
	api.GET("/products", productH.ListProducts)
	api.GET("/products/featured", productH.GetFeatured)
	api.GET("/products/:id", productH.GetProduct)
	api.GET("/products/:id/variants", productH.GetVariants)
	api.GET("/products/:id/reviews", reviewH.GetReviews)
	api.GET("/categories", productH.ListCategories)
	api.GET("/categories/:slug/products", productH.GetProductsByCategory)
	api.GET("/search", productH.Search)

	// Protected
	auth := api.Group("").Use(middleware.AuthMiddleware(testJWTSecret))
	auth.GET("/auth/me", userH.GetProfile)
	auth.PUT("/auth/me", userH.UpdateProfile)
	auth.PUT("/auth/me/password", userH.ChangePassword)
	auth.GET("/cart", cartH.GetCart)
	auth.POST("/cart/items", cartH.AddItem)
	auth.PUT("/cart/items/:itemId", cartH.UpdateItem)
	auth.DELETE("/cart/items/:itemId", cartH.RemoveItem)
	auth.DELETE("/cart", cartH.ClearCart)
	auth.GET("/wishlist", wishlistH.GetWishlist)
	auth.POST("/wishlist/items", wishlistH.AddItem)
	auth.DELETE("/wishlist/items/:itemId", wishlistH.RemoveItem)
	auth.GET("/orders", orderH.ListOrders)
	auth.GET("/orders/:id", orderH.GetOrder)
	auth.POST("/orders", orderH.Checkout)
	auth.POST("/orders/:id/pay", orderH.Pay)
	auth.PUT("/orders/:id/cancel", orderH.CancelOrder)
	auth.POST("/products/:id/reviews", reviewH.SubmitReview)
	auth.DELETE("/reviews/:id", reviewH.DeleteReview)

	return r, s
}

func makeJWT(userID, email string) string {
	token, _ := pkgjwt.GenerateToken(userID, email, "customer", testJWTSecret, 24*time.Hour)
	return token
}

func doRequest(r *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var bodyReader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req, _ := http.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ────────────────────────────────────────────────────
// Auth handler tests
// ────────────────────────────────────────────────────

func TestHandler_Register_Success(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	}, "")

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_Register_DuplicateEmail(t *testing.T) {
	r, _ := setupRouter()
	doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	}, "")

	w := doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Alice2",
		"email":    "alice@example.com",
		"password": "password456",
	}, "")

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_Register_ShortPassword(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Bob",
		"email":    "bob@example.com",
		"password": "short",
	}, "")

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_Login_Success(t *testing.T) {
	r, _ := setupRouter()
	doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	}, "")

	w := doRequest(r, "POST", "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "password123",
	}, "")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data object in response")
	}
	if data["token"] == "" {
		t.Error("expected non-empty token")
	}
}

func TestHandler_Login_WrongPassword(t *testing.T) {
	r, _ := setupRouter()
	doRequest(r, "POST", "/api/v1/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	}, "")

	w := doRequest(r, "POST", "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "wrongpassword",
	}, "")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d. Body: %s", w.Code, w.Body.String())
	}
}

// ────────────────────────────────────────────────────
// JWT middleware tests
// ────────────────────────────────────────────────────

func TestMiddleware_Auth_MissingToken(t *testing.T) {
	r, s := setupRouter()
	// Create cart for user so endpoint can work if auth passes
	s.Lock()
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Unlock()

	w := doRequest(r, "GET", "/api/v1/cart", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing token, got %d", w.Code)
	}
}

func TestMiddleware_Auth_InvalidToken(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "GET", "/api/v1/cart", nil, "this-is-not-a-jwt")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid token, got %d", w.Code)
	}
}

func TestMiddleware_Auth_ValidToken(t *testing.T) {
	r, s := setupRouter()

	// Pre-create user and cart
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "GET", "/api/v1/cart", nil, token)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with valid token, got %d. Body: %s", w.Code, w.Body.String())
	}
}

// ────────────────────────────────────────────────────
// Product handler tests
// ────────────────────────────────────────────────────

func TestHandler_ListProducts_Empty(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "GET", "/api/v1/products", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandler_GetProduct_NotFound(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "GET", "/api/v1/products/nonexistent", nil, "")
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404 for missing product, got %d", w.Code)
	}
}

func TestHandler_GetProduct_Found(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Test Shoe", Category: "Running", Price: 100000}
	s.Unlock()

	w := doRequest(r, "GET", "/api/v1/products/p1", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_GetFeatured(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Featured Shoe", IsFeatured: true}
	s.Products["p2"] = &domain.Product{ID: "p2", Name: "Regular Shoe", IsFeatured: false}
	s.Unlock()

	w := doRequest(r, "GET", "/api/v1/products/featured", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandler_GetCategories(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Categories["c1"] = &domain.Category{ID: "c1", Name: "Running", Slug: "running"}
	s.Unlock()

	w := doRequest(r, "GET", "/api/v1/categories", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandler_Search(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Products["p1"] = &domain.Product{ID: "p1", Name: "Velocity Runner", Category: "Running"}
	s.Unlock()

	w := doRequest(r, "GET", "/api/v1/search?q=velocity", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

// ────────────────────────────────────────────────────
// Cart handler tests
// ────────────────────────────────────────────────────

func TestHandler_Cart_AddItem_Success(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Variants["v1"] = &domain.ProductVariant{ID: "v1", ProductID: "p1", Stock: 10}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "POST", "/api/v1/cart/items", map[string]interface{}{
		"variant_id": "v1",
		"quantity":   2,
	}, token)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_Cart_AddItem_InvalidQuantity(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "POST", "/api/v1/cart/items", map[string]interface{}{
		"variant_id": "v1",
		"quantity":   0,
	}, token)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d. Body: %s", w.Code, w.Body.String())
	}
}

// ────────────────────────────────────────────────────
// Order handler tests
// ────────────────────────────────────────────────────

func TestHandler_Order_Checkout_EmptyCart(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "POST", "/api/v1/orders", nil, token)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty cart checkout, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestHandler_Order_GetOrder_NotFound(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Carts["c1"] = &domain.Cart{ID: "c1", UserID: "u1"}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "GET", "/api/v1/orders/nonexistent", nil, token)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// ────────────────────────────────────────────────────
// Review handler tests
// ────────────────────────────────────────────────────

func TestHandler_Reviews_GetReviews_Empty(t *testing.T) {
	r, _ := setupRouter()
	w := doRequest(r, "GET", "/api/v1/products/p1/reviews", nil, "")
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandler_Reviews_Submit_NoDeliveredOrder(t *testing.T) {
	r, s := setupRouter()
	s.Lock()
	s.Users["u1"] = &domain.User{ID: "u1", Email: "u1@test.com", Role: "customer"}
	s.Unlock()

	token := makeJWT("u1", "u1@test.com")
	w := doRequest(r, "POST", "/api/v1/products/p1/reviews", map[string]interface{}{
		"order_id": "o1",
		"rating":   5,
		"comment":  "Great!",
	}, token)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for no delivered order, got %d. Body: %s", w.Code, w.Body.String())
	}
}
