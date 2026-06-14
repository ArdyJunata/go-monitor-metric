package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// ReviewHandler handles all review-related HTTP endpoints.
type ReviewHandler struct {
	reviewService ports.ReviewService
}

// NewReviewHandler creates a new ReviewHandler.
func NewReviewHandler(reviewService ports.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewService: reviewService}
}

// GetReviews handles GET /products/:id/reviews
func (h *ReviewHandler) GetReviews(c *gin.Context) {
	reviews, err := h.reviewService.GetReviews(c.Request.Context(), c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(reviews, ""))
}

// SubmitReview handles POST /products/:id/reviews
func (h *ReviewHandler) SubmitReview(c *gin.Context) {
	userID := c.GetString("userID")
	productID := c.Param("id")

	var body struct {
		OrderID string `json:"order_id"`
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	review, err := h.reviewService.SubmitReview(c.Request.Context(), userID, productID, body.OrderID, body.Rating, body.Comment)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.SuccessResponse(review, "Review submitted"))
}

// DeleteReview handles DELETE /reviews/:id
func (h *ReviewHandler) DeleteReview(c *gin.Context) {
	userID := c.GetString("userID")
	if err := h.reviewService.DeleteReview(c.Request.Context(), userID, c.Param("id")); err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(nil, "Review deleted"))
}
