package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// WishlistHandler handles all wishlist-related HTTP endpoints.
type WishlistHandler struct {
	wishlistService ports.WishlistService
}

// NewWishlistHandler creates a new WishlistHandler.
func NewWishlistHandler(wishlistService ports.WishlistService) *WishlistHandler {
	return &WishlistHandler{wishlistService: wishlistService}
}

// GetWishlist handles GET /wishlist
func (h *WishlistHandler) GetWishlist(c *gin.Context) {
	userID := c.GetString("userID")
	wishlist, items, err := h.wishlistService.GetWishlist(c.Request.Context(), userID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(gin.H{
		"wishlist": wishlist,
		"items":    items,
	}, ""))
}

// AddItem handles POST /wishlist/items
func (h *WishlistHandler) AddItem(c *gin.Context) {
	userID := c.GetString("userID")
	var body struct {
		ProductID string `json:"product_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	item, err := h.wishlistService.AddItem(c.Request.Context(), userID, body.ProductID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.SuccessResponse(item, "Item added to wishlist"))
}

// RemoveItem handles DELETE /wishlist/items/:itemId
func (h *WishlistHandler) RemoveItem(c *gin.Context) {
	userID := c.GetString("userID")
	itemID := c.Param("itemId")
	if err := h.wishlistService.RemoveItem(c.Request.Context(), userID, itemID); err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(nil, "Item removed"))
}
