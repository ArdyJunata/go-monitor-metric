package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"sneakfeet/pkg/response"
)

// AppError is a typed application error that carries an HTTP status code and error code.
type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
}

// Error implements the error interface.
func (e *AppError) Error() string {
	return e.Message
}

// NewAppError creates a new AppError.
func NewAppError(code, message string, httpStatus int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: httpStatus}
}

// HandleServiceError writes an appropriate JSON error response for a service-layer error.
// It handles both *AppError (typed) and generic errors.
func HandleServiceError(c *gin.Context, err error) {
	if appErr, ok := err.(*AppError); ok {
		c.JSON(appErr.HTTPStatus, response.ErrorResponse(appErr.Code, appErr.Message))
		c.Abort()
		return
	}

	// Parse string-prefix errors from services (e.g., "AUTH_EMAIL_TAKEN: ...")
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "AUTH_INVALID_CREDENTIALS"):
		c.JSON(http.StatusUnauthorized, response.ErrorResponse(response.ErrAuthInvalidCredentials, extractMessage(msg)))
	case strings.HasPrefix(msg, "AUTH_EMAIL_TAKEN"):
		c.JSON(http.StatusConflict, response.ErrorResponse(response.ErrAuthEmailTaken, extractMessage(msg)))
	case strings.HasPrefix(msg, "AUTH_UNAUTHORIZED"):
		c.JSON(http.StatusForbidden, response.ErrorResponse(response.ErrAuthUnauthorized, extractMessage(msg)))
	case strings.HasPrefix(msg, "PRODUCT_NOT_FOUND"):
		c.JSON(http.StatusNotFound, response.ErrorResponse(response.ErrProductNotFound, extractMessage(msg)))
	case strings.HasPrefix(msg, "VARIANT_OUT_OF_STOCK"):
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrVariantOutOfStock, extractMessage(msg)))
	case strings.HasPrefix(msg, "VARIANT_NOT_FOUND"):
		c.JSON(http.StatusNotFound, response.ErrorResponse(response.ErrVariantNotFound, extractMessage(msg)))
	case strings.HasPrefix(msg, "CART_ITEM_NOT_FOUND"):
		c.JSON(http.StatusNotFound, response.ErrorResponse(response.ErrCartItemNotFound, extractMessage(msg)))
	case strings.HasPrefix(msg, "ORDER_NOT_FOUND"):
		c.JSON(http.StatusNotFound, response.ErrorResponse(response.ErrOrderNotFound, extractMessage(msg)))
	case strings.HasPrefix(msg, "ORDER_CANNOT_CANCEL"):
		c.JSON(http.StatusForbidden, response.ErrorResponse(response.ErrOrderCannotCancel, extractMessage(msg)))
	case strings.HasPrefix(msg, "ORDER_ALREADY_PAID"):
		c.JSON(http.StatusConflict, response.ErrorResponse(response.ErrOrderAlreadyPaid, extractMessage(msg)))
	case strings.HasPrefix(msg, "REVIEW_NOT_FOUND"):
		c.JSON(http.StatusNotFound, response.ErrorResponse("REVIEW_NOT_FOUND", extractMessage(msg)))
	case strings.HasPrefix(msg, "REVIEW_ALREADY_SUBMITTED"):
		c.JSON(http.StatusConflict, response.ErrorResponse(response.ErrReviewAlreadySubmitted, extractMessage(msg)))
	case strings.HasPrefix(msg, "REVIEW_NO_DELIVERED_ORDER"):
		c.JSON(http.StatusForbidden, response.ErrorResponse(response.ErrReviewNoDeliveredOrder, extractMessage(msg)))
	case strings.HasPrefix(msg, "VALIDATION_ERROR"):
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, extractMessage(msg)))
	default:
		c.JSON(http.StatusInternalServerError, response.ErrorResponse("INTERNAL_ERROR", msg))
	}
	c.Abort()
}

// extractMessage strips the "CODE: " prefix from an error message string.
func extractMessage(msg string) string {
	parts := strings.SplitN(msg, ": ", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return msg
}

// Pre-built AppError factories

func ErrAuthInvalidCredentials() *AppError {
	return NewAppError(response.ErrAuthInvalidCredentials, "Invalid email or password", http.StatusUnauthorized)
}
func ErrAuthEmailTaken() *AppError {
	return NewAppError(response.ErrAuthEmailTaken, "Email already registered", http.StatusConflict)
}
func ErrAuthUnauthorized() *AppError {
	return NewAppError(response.ErrAuthUnauthorized, "Unauthorized", http.StatusUnauthorized)
}
func ErrProductNotFound() *AppError {
	return NewAppError(response.ErrProductNotFound, "Product not found", http.StatusNotFound)
}
func ErrVariantOutOfStock() *AppError {
	return NewAppError(response.ErrVariantOutOfStock, "Variant is out of stock", http.StatusBadRequest)
}
func ErrVariantNotFound() *AppError {
	return NewAppError(response.ErrVariantNotFound, "Variant not found", http.StatusNotFound)
}
func ErrCartItemNotFound() *AppError {
	return NewAppError(response.ErrCartItemNotFound, "Cart item not found", http.StatusNotFound)
}
func ErrOrderNotFound() *AppError {
	return NewAppError(response.ErrOrderNotFound, "Order not found", http.StatusNotFound)
}
func ErrOrderCannotCancel() *AppError {
	return NewAppError(response.ErrOrderCannotCancel, "Order cannot be cancelled at this stage", http.StatusForbidden)
}
func ErrOrderAlreadyPaid() *AppError {
	return NewAppError(response.ErrOrderAlreadyPaid, "Order has already been paid", http.StatusConflict)
}
func ErrReviewAlreadySubmitted() *AppError {
	return NewAppError(response.ErrReviewAlreadySubmitted, "You have already submitted a review for this product", http.StatusConflict)
}
func ErrReviewNoDeliveredOrder() *AppError {
	return NewAppError(response.ErrReviewNoDeliveredOrder, "No delivered order found for this product", http.StatusForbidden)
}
func ErrReviewNotFound() *AppError {
	return NewAppError("REVIEW_NOT_FOUND", "Review not found", http.StatusNotFound)
}
func ErrValidation(message string) *AppError {
	return NewAppError(response.ErrValidation, message, http.StatusBadRequest)
}
