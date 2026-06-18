package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	promhttp "github.com/prometheus/client_golang/prometheus/promhttp"

	"sneakfeet/internal/adapters/http/handler"
	"sneakfeet/internal/adapters/http/middleware"
)

// NewRouter creates and configures the Gin engine with all API routes.
func NewRouter(
	userH *handler.UserHandler,
	productH *handler.ProductHandler,
	cartH *handler.CartHandler,
	wishlistH *handler.WishlistHandler,
	orderH *handler.OrderHandler,
	reviewH *handler.ReviewHandler,
	jwtSecret string,
) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.Logger())
	r.Use(middleware.PrometheusMiddleware())

	// Observability endpoints (outside /api/v1 group)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	api := r.Group("/api/v1")

	// ──────────────────────────────────────────────
	// Public routes — no auth required
	// ──────────────────────────────────────────────
	pub := api.Group("")
	{
		pub.POST("/auth/register", userH.Register)
		pub.POST("/auth/login", userH.Login)

		pub.GET("/products", productH.ListProducts)
		pub.GET("/products/featured", productH.GetFeatured)
		pub.GET("/products/:id", productH.GetProduct)
		pub.GET("/products/:id/variants", productH.GetVariants)
		pub.GET("/products/:id/reviews", reviewH.GetReviews)

		pub.GET("/categories", productH.ListCategories)
		pub.GET("/categories/:slug/products", productH.GetProductsByCategory)

		pub.GET("/search", productH.Search)
	}

	// ──────────────────────────────────────────────
	// Protected routes — JWT required
	// ──────────────────────────────────────────────
	auth := api.Group("").Use(middleware.AuthMiddleware(jwtSecret))
	{
		// Auth/profile
		auth.GET("/auth/me", userH.GetProfile)
		auth.PUT("/auth/me", userH.UpdateProfile)
		auth.PUT("/auth/me/password", userH.ChangePassword)

		// Cart
		auth.GET("/cart", cartH.GetCart)
		auth.POST("/cart/items", cartH.AddItem)
		auth.PUT("/cart/items/:itemId", cartH.UpdateItem)
		auth.DELETE("/cart/items/:itemId", cartH.RemoveItem)
		auth.DELETE("/cart", cartH.ClearCart)

		// Wishlist
		auth.GET("/wishlist", wishlistH.GetWishlist)
		auth.POST("/wishlist/items", wishlistH.AddItem)
		auth.DELETE("/wishlist/items/:itemId", wishlistH.RemoveItem)

		// Orders
		auth.GET("/orders", orderH.ListOrders)
		auth.GET("/orders/:id", orderH.GetOrder)
		auth.POST("/orders", orderH.Checkout)
		auth.POST("/orders/:id/pay", orderH.Pay)
		auth.PUT("/orders/:id/cancel", orderH.CancelOrder)

		// Reviews (protected)
		auth.POST("/products/:id/reviews", reviewH.SubmitReview)
		auth.DELETE("/reviews/:id", reviewH.DeleteReview)
	}

	return r
}
