package application

import (
	"context"
	"sneakfeet/pkg/logger"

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
func (s *ReviewServiceImpl) GetReviews(ctx context.Context, productID string) ([]*domain.Review, error) {
	logger.FromContext(ctx).Info("ReviewServiceImpl.GetReviews called")
	reviews, err := s.reviewRepo.FindByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if reviews == nil {
		return []*domain.Review{}, nil
	}
	return reviews, nil
}

// SubmitReview creates a new product review for a user who has a delivered order.
func (s *ReviewServiceImpl) SubmitReview(ctx context.Context, userID, productID, orderID string, rating int, comment string) (*domain.Review, error) {
	logger.FromContext(ctx).Info("ReviewServiceImpl.SubmitReview called")
	// Validate rating
	if rating < 1 || rating > 5 {
		return nil, fmt.Errorf("VALIDATION_ERROR: rating must be between 1 and 5")
	}

	// Check for duplicate review
	existing, err := s.reviewRepo.FindByUserAndProduct(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("REVIEW_ALREADY_SUBMITTED: you have already reviewed this product")
	}

	// Check for delivered order containing this product
	deliveredOrder, err := s.reviewRepo.FindDeliveredOrderForUserProduct(ctx, userID, productID)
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
	if err := s.reviewRepo.Create(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}

// DeleteReview removes a review if the user owns it.
func (s *ReviewServiceImpl) DeleteReview(ctx context.Context, userID, reviewID string) error {
	logger.FromContext(ctx).Info("ReviewServiceImpl.DeleteReview called")
	review, err := s.reviewRepo.FindByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("REVIEW_NOT_FOUND: review not found")
	}
	if review.UserID != userID {
		return fmt.Errorf("AUTH_UNAUTHORIZED: you do not own this review")
	}
	return s.reviewRepo.Delete(ctx, reviewID)
}
