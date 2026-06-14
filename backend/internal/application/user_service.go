package application

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"sneakfeet/internal/domain"
	pkgjwt "sneakfeet/pkg/jwt"
	"sneakfeet/internal/ports"
)

// UserServiceImpl implements ports.UserService.
type UserServiceImpl struct {
	userRepo     ports.UserRepository
	cartRepo     ports.CartRepository
	wishlistRepo ports.WishlistRepository
	jwtSecret    string
}

// NewUserService creates and returns a new UserServiceImpl.
func NewUserService(
	userRepo ports.UserRepository,
	cartRepo ports.CartRepository,
	wishlistRepo ports.WishlistRepository,
	jwtSecret string,
) ports.UserService {
	return &UserServiceImpl{
		userRepo:     userRepo,
		cartRepo:     cartRepo,
		wishlistRepo: wishlistRepo,
		jwtSecret:    jwtSecret,
	}
}

// Register creates a new user account, hashes the password, and auto-creates cart & wishlist.
func (s *UserServiceImpl) Register(name, email, password string) (*domain.User, error) {
	// Validate input
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("VALIDATION_ERROR: name is required")
	}
	if !strings.Contains(email, "@") {
		return nil, fmt.Errorf("VALIDATION_ERROR: invalid email address")
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("VALIDATION_ERROR: password must be at least 8 characters")
	}

	// Check email uniqueness
	existing, _ := s.userRepo.FindByEmail(email)
	if existing != nil {
		return nil, fmt.Errorf("AUTH_EMAIL_TAKEN: email already registered")
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &domain.User{
		ID:           uuid.NewString(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "customer",
		CreatedAt:    time.Now(),
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Auto-create cart
	cart := &domain.Cart{
		ID:     uuid.NewString(),
		UserID: user.ID,
	}
	if err := s.cartRepo.Create(cart); err != nil {
		return nil, err
	}

	// Auto-create wishlist
	wishlist := &domain.Wishlist{
		ID:     uuid.NewString(),
		UserID: user.ID,
	}
	if err := s.wishlistRepo.Create(wishlist); err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token.
func (s *UserServiceImpl) Login(email, password string) (string, *domain.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, fmt.Errorf("AUTH_INVALID_CREDENTIALS: invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, fmt.Errorf("AUTH_INVALID_CREDENTIALS: invalid email or password")
	}

	token, err := pkgjwt.GenerateToken(user.ID, user.Email, user.Role, s.jwtSecret, 24*time.Hour)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// GetProfile retrieves a user by ID.
func (s *UserServiceImpl) GetProfile(userID string) (*domain.User, error) {
	return s.userRepo.FindByID(userID)
}

// UpdateProfile updates the user's name and/or email.
func (s *UserServiceImpl) UpdateProfile(userID, name, email string) (*domain.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("VALIDATION_ERROR: name is required")
	}
	if !strings.Contains(email, "@") {
		return nil, fmt.Errorf("VALIDATION_ERROR: invalid email address")
	}

	// Check email uniqueness if changed
	if email != user.Email {
		existing, _ := s.userRepo.FindByEmail(email)
		if existing != nil {
			return nil, fmt.Errorf("AUTH_EMAIL_TAKEN: email already registered")
		}
	}

	user.Name = name
	user.Email = email
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

// ChangePassword validates the old password and sets a new bcrypt hash.
func (s *UserServiceImpl) ChangePassword(userID, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return fmt.Errorf("AUTH_INVALID_CREDENTIALS: current password is incorrect")
	}

	if len(newPassword) < 8 {
		return fmt.Errorf("VALIDATION_ERROR: new password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	return s.userRepo.Update(user)
}
