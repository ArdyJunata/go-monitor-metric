package seed

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/infrastructure/store"
)

// Seed populates the MemoryStore with initial data on application startup.
func Seed(s *store.MemoryStore, bcryptCost int) error {
	// ────────────────────────────────────────────────────
	// Step 1: Categories (4)
	// ────────────────────────────────────────────────────
	categories := []domain.Category{
		{ID: uuid.NewString(), Name: "Running", Slug: "running"},
		{ID: uuid.NewString(), Name: "Casual", Slug: "casual"},
		{ID: uuid.NewString(), Name: "Sport", Slug: "sport"},
		{ID: uuid.NewString(), Name: "Limited Edition", Slug: "limited-edition"},
	}

	s.Lock()
	for i := range categories {
		s.Categories[categories[i].ID] = &categories[i]
	}
	s.Unlock()

	// ────────────────────────────────────────────────────
	// Step 2: Products (10) — 4 Running, 2 Casual, 2 Sport, 2 Limited Edition
	//         3 marked as featured
	// ────────────────────────────────────────────────────
	now := time.Now()
	products := []domain.Product{
		// Running (4)
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet Velocity X",
			Description: "High-performance running shoe engineered for speed and distance.",
			Brand:       "SneakFeet",
			Category:    "Running",
			Price:       1299000,
			Images:      []string{"https://placehold.co/600x400?text=VelocityX-1", "https://placehold.co/600x400?text=VelocityX-2"},
			IsFeatured:  true,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet AeroStride",
			Description: "Lightweight marathon runner with breathable mesh upper.",
			Brand:       "SneakFeet",
			Category:    "Running",
			Price:       1099000,
			Images:      []string{"https://placehold.co/600x400?text=AeroStride-1", "https://placehold.co/600x400?text=AeroStride-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet TrailBlazer",
			Description: "Rugged trail running shoe with superior grip and ankle support.",
			Brand:       "SneakFeet",
			Category:    "Running",
			Price:       1499000,
			Images:      []string{"https://placehold.co/600x400?text=TrailBlazer-1", "https://placehold.co/600x400?text=TrailBlazer-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet PaceKeeper",
			Description: "Everyday training shoe with responsive cushioning.",
			Brand:       "SneakFeet",
			Category:    "Running",
			Price:       899000,
			Images:      []string{"https://placehold.co/600x400?text=PaceKeeper-1", "https://placehold.co/600x400?text=PaceKeeper-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		// Casual (2)
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet Urban Walk",
			Description: "Sleek casual sneaker perfect for everyday street style.",
			Brand:       "SneakFeet",
			Category:    "Casual",
			Price:       850000,
			Images:      []string{"https://placehold.co/600x400?text=UrbanWalk-1", "https://placehold.co/600x400?text=UrbanWalk-2"},
			IsFeatured:  true,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet ClassicStep",
			Description: "Timeless leather-look sneaker for a clean minimalist look.",
			Brand:       "SneakFeet",
			Category:    "Casual",
			Price:       950000,
			Images:      []string{"https://placehold.co/600x400?text=ClassicStep-1", "https://placehold.co/600x400?text=ClassicStep-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		// Sport (2)
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet CourtKing",
			Description: "Versatile court sport shoe with lateral support.",
			Brand:       "SneakFeet",
			Category:    "Sport",
			Price:       1150000,
			Images:      []string{"https://placehold.co/600x400?text=CourtKing-1", "https://placehold.co/600x400?text=CourtKing-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet PowerPlay",
			Description: "Multi-sport training shoe built for intensity.",
			Brand:       "SneakFeet",
			Category:    "Sport",
			Price:       1250000,
			Images:      []string{"https://placehold.co/600x400?text=PowerPlay-1", "https://placehold.co/600x400?text=PowerPlay-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
		// Limited Edition (2)
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet Aurora LE",
			Description: "Limited-edition iridescent colorway inspired by the northern lights.",
			Brand:       "SneakFeet",
			Category:    "Limited Edition",
			Price:       2200000,
			Images:      []string{"https://placehold.co/600x400?text=AuroraLE-1", "https://placehold.co/600x400?text=AuroraLE-2"},
			IsFeatured:  true,
			CreatedAt:   now,
		},
		{
			ID:          uuid.NewString(),
			Name:        "SneakFeet Obsidian LE",
			Description: "Premium all-black limited edition with midnight suede finish.",
			Brand:       "SneakFeet",
			Category:    "Limited Edition",
			Price:       2500000,
			Images:      []string{"https://placehold.co/600x400?text=ObsidianLE-1", "https://placehold.co/600x400?text=ObsidianLE-2"},
			IsFeatured:  false,
			CreatedAt:   now,
		},
	}

	s.Lock()
	for i := range products {
		s.Products[products[i].ID] = &products[i]
	}
	s.Unlock()

	// ────────────────────────────────────────────────────
	// Step 3: ProductVariants (80) — 10 products × 4 sizes × 2 colors
	// ────────────────────────────────────────────────────
	sizes := []string{"40", "41", "42", "43"}
	colors := []struct {
		Name  string
		Abbrev string
	}{
		{"Black", "BLK"},
		{"White", "WHT"},
	}

	s.Lock()
	for idx, p := range products {
		for _, size := range sizes {
			for _, color := range colors {
				sku := fmt.Sprintf("SNKFT-%02d-%s-%s", idx+1, size, color.Abbrev)
				variant := &domain.ProductVariant{
					ID:        uuid.NewString(),
					ProductID: p.ID,
					Size:      size,
					Color:     color.Name,
					Stock:     10,
					SKU:       sku,
				}
				s.Variants[variant.ID] = variant
			}
		}
	}
	s.Unlock()

	// ────────────────────────────────────────────────────
	// Step 4: Demo User
	// ────────────────────────────────────────────────────
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcryptCost)
	if err != nil {
		return fmt.Errorf("seed: failed to hash demo password: %w", err)
	}

	demoUser := &domain.User{
		ID:           uuid.NewString(),
		Name:         "Demo User",
		Email:        "demo@sneakfeet.com",
		PasswordHash: string(hash),
		Role:         "customer",
		CreatedAt:    now,
	}

	cartID := uuid.NewString()
	wishlistID := uuid.NewString()

	s.Lock()
	s.Users[demoUser.ID] = demoUser
	s.Carts[cartID] = &domain.Cart{ID: cartID, UserID: demoUser.ID}
	s.Wishlists[wishlistID] = &domain.Wishlist{ID: wishlistID, UserID: demoUser.ID}
	s.Unlock()

	return nil
}
