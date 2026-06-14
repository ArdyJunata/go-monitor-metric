package response

import "math"

// Error code constants
const (
	ErrAuthInvalidCredentials = "AUTH_INVALID_CREDENTIALS"
	ErrAuthEmailTaken         = "AUTH_EMAIL_TAKEN"
	ErrAuthUnauthorized       = "AUTH_UNAUTHORIZED"

	ErrProductNotFound   = "PRODUCT_NOT_FOUND"
	ErrVariantOutOfStock = "VARIANT_OUT_OF_STOCK"
	ErrVariantNotFound   = "VARIANT_NOT_FOUND"

	ErrCartItemNotFound = "CART_ITEM_NOT_FOUND"

	ErrOrderNotFound    = "ORDER_NOT_FOUND"
	ErrOrderCannotCancel = "ORDER_CANNOT_CANCEL"
	ErrOrderAlreadyPaid = "ORDER_ALREADY_PAID"

	ErrReviewAlreadySubmitted = "REVIEW_ALREADY_SUBMITTED"
	ErrReviewNoDeliveredOrder = "REVIEW_NO_DELIVERED_ORDER"

	ErrValidation = "VALIDATION_ERROR"
)

// SuccessResponse returns a standard success envelope.
func SuccessResponse(data any, message string) map[string]any {
	return map[string]any{
		"success": true,
		"data":    data,
		"message": message,
	}
}

// PaginatedResponse returns a paginated success envelope with meta.
func PaginatedResponse(data any, total, page, limit int) map[string]any {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if limit == 0 {
		totalPages = 0
	}
	return map[string]any{
		"success": true,
		"data":    data,
		"meta": map[string]any{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": totalPages,
		},
	}
}

// ErrorResponse returns a standard error envelope.
func ErrorResponse(code string, message string) map[string]any {
	return map[string]any{
		"success": false,
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	}
}
