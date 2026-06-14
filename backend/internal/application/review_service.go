package application

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"sneakfeet/internal/domain"
	"sneakfeet/internal/ports"
)

// ReviewServiceImpl implements ports.ReviewService.
type ReviewServiceImpl struct {
	reviewRepo  ports.ReviewRepository
	orderRepo   ports.OrderRepository
	variantRepo ports.VariantRepository
}

// NewReviewService creates and returns a new ReviewServiceImpl.
func NewReviewService(
	reviewRepo ports.ReviewRepository,
	orderRepo ports.OrderRepository,
	variantRepo ports.VariantRepository,
) ports.ReviewService {
	return &ReviewServiceImpl{
		reviewRepo:  reviewRepo,
		orderRepo:   orderRepo,
		variantRepo: variantRepo,
	}
}

// GetReviews returns all reviews for the given product.
func (s *ReviewServiceImpl) GetReviews(productID string) ([]*domain.Review, error) {
	reviews, err := s.reviewRepo.FindByProductID(productID)
	if err != nil {
		return nil, err
	}
	if reviews == nil {
		return []*domain.Review{}, nil
	}
	return reviews, nil
}

// SubmitReview creates a new product review for a user who has a delivered order.
func (s *ReviewServiceImpl) SubmitReview(userID, productID, orderID string, rating int, comment string) (*domain.Review, error) {
	// Validate rating
	if rating < 1 || rating > 5 {
		return nil, fmt.Errorf("VALIDATION_ERROR: rating must be between 1 and 5")
	}

	// Check for duplicate review
	existing, err := s.reviewRepo.FindByUserAndProduct(userID, productID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("REVIEW_ALREADY_SUBMITTED: you have already reviewed this product")
	}

	// Check for delivered order containing this product
	deliveredOrder, err := s.reviewRepo.FindDeliveredOrderForUserProduct(userID, productID)
	if err != nil {
		return nil, err
	}
	if deliveredOrder == nil {
		return nil, fmt.Errorf("REVIEW_NO_DELIVERED_ORDER: no delivered order found for this product")
	}

	review := &domain.Review{
		ID:        uuid.NewString(),
		UserID:    userID,
		ProductID: productID,
		OrderID:   orderID,
		Rating:    rating,
		Comment:   comment,
		CreatedAt: time.Now(),
	}
	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}
	return review, nil
}

// DeleteReview removes a review if the user owns it.
func (s *ReviewServiceImpl) DeleteReview(userID, reviewID string) error {
	review, err := s.reviewRepo.FindByID(reviewID)
	if err != nil {
		return fmt.Errorf("REVIEW_NOT_FOUND: review not found")
	}
	if review.UserID != userID {
		return fmt.Errorf("AUTH_UNAUTHORIZED: you do not own this review")
	}
	return s.reviewRepo.Delete(reviewID)
}
