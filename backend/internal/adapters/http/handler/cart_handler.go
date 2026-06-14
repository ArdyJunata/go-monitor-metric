package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// CartHandler handles all cart-related HTTP endpoints.
type CartHandler struct {
	cartService ports.CartService
}

// NewCartHandler creates a new CartHandler.
func NewCartHandler(cartService ports.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

// GetCart handles GET /cart
func (h *CartHandler) GetCart(c *gin.Context) {
	userID := c.GetString("userID")
	cart, items, err := h.cartService.GetCart(c.Request.Context(), userID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(gin.H{
		"cart":  cart,
		"items": items,
	}, ""))
}

// AddItem handles POST /cart/items
func (h *CartHandler) AddItem(c *gin.Context) {
	userID := c.GetString("userID")
	var body struct {
		VariantID string `json:"variant_id"`
		Quantity  int    `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}
	if body.Quantity < 1 {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Quantity must be at least 1"))
		return
	}

	item, err := h.cartService.AddItem(c.Request.Context(), userID, body.VariantID, body.Quantity)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.SuccessResponse(item, "Item added to cart"))
}

// UpdateItem handles PUT /cart/items/:itemId
func (h *CartHandler) UpdateItem(c *gin.Context) {
	userID := c.GetString("userID")
	itemID := c.Param("itemId")
	var body struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse(response.ErrValidation, "Invalid request body"))
		return
	}

	item, err := h.cartService.UpdateItem(c.Request.Context(), userID, itemID, body.Quantity)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(item, "Cart item updated"))
}

// RemoveItem handles DELETE /cart/items/:itemId
func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID := c.GetString("userID")
	itemID := c.Param("itemId")
	if err := h.cartService.RemoveItem(c.Request.Context(), userID, itemID); err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(nil, "Item removed"))
}

// ClearCart handles DELETE /cart
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID := c.GetString("userID")
	if err := h.cartService.ClearCart(c.Request.Context(), userID); err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(nil, "Cart cleared"))
}
