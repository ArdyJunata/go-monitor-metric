package main

import (
	"log"
	"log/slog"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"

	httpAdapter "sneakfeet/internal/adapters/http"
	"sneakfeet/internal/adapters/http/handler"
	"sneakfeet/internal/adapters/repository"
	"sneakfeet/internal/application"
	"sneakfeet/internal/infrastructure/store"
	"sneakfeet/pkg/logger"
	"sneakfeet/pkg/metrics"
	"sneakfeet/seed"
)

func main() {
	// 1. Read environment variables with defaults
	jwtSecret := getEnvOrDefault("JWT_SECRET", "sneakfeet-secret-key")
	port := getEnvOrDefault("PORT", "8080")

	// Logger setup
	logLevelStr := getEnvOrDefault("LOG_LEVEL", "info")
	logEnabled := getEnvOrDefault("LOG_ENABLED", "true")

	var level slog.Level
	switch strings.ToLower(logLevelStr) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	logCloser, err := logger.SetupLogger(level, logEnabled)
	if err != nil {
		log.Fatalf("logger setup failed: %v", err)
	}
	if logCloser != nil {
		defer logCloser.Close()
	}

	// Initialize Prometheus metrics (must run before NewRouter)
	metrics.Init()

	// 2. Create shared in-memory store
	s := store.NewMemoryStore()

	// 3. Instantiate repositories
	userRepo := repository.NewUserRepository(s)
	productRepo := repository.NewProductRepository(s)
	variantRepo := repository.NewVariantRepository(s)
	categoryRepo := repository.NewCategoryRepository(s)
	cartRepo := repository.NewCartRepository(s)
	wishlistRepo := repository.NewWishlistRepository(s)
	orderRepo := repository.NewOrderRepository(s)
	reviewRepo := repository.NewReviewRepository(s)

	// 4. Run seeder (must run before services start)
	if err := seed.Seed(s, bcrypt.DefaultCost); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	// 5. Instantiate services
	userSvc := application.NewUserService(userRepo, cartRepo, wishlistRepo, jwtSecret)
	productSvc := application.NewProductService(productRepo, variantRepo, categoryRepo)
	cartSvc := application.NewCartService(cartRepo, variantRepo)
	wishlistSvc := application.NewWishlistService(wishlistRepo, productRepo)
	orderSvc := application.NewOrderService(orderRepo, cartRepo, variantRepo, productRepo)
	reviewSvc := application.NewReviewService(reviewRepo, orderRepo, variantRepo)

	// 6. Instantiate handlers
	userH := handler.NewUserHandler(userSvc)
	productH := handler.NewProductHandler(productSvc)
	cartH := handler.NewCartHandler(cartSvc)
	wishlistH := handler.NewWishlistHandler(wishlistSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	reviewH := handler.NewReviewHandler(reviewSvc)

	// 7. Wire router
	r := httpAdapter.NewRouter(userH, productH, cartH, wishlistH, orderH, reviewH, jwtSecret)

	// 8. Start server
	log.Printf("SneakFeet API listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// getEnvOrDefault returns the value of the environment variable identified by key,
// or fallback if the variable is not set.
func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
