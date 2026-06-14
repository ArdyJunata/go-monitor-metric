package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// OrderHandler handles all order-related HTTP endpoints.
type OrderHandler struct {
	orderService ports.OrderService
}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler(orderService ports.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// ListOrders handles GET /orders
func (h *OrderHandler) ListOrders(c *gin.Context) {
	userID := c.GetString("userID")
	orders, err := h.orderService.ListOrders(c.Request.Context(), userID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(orders, ""))
}

// GetOrder handles GET /orders/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID := c.GetString("userID")
	order, items, err := h.orderService.GetOrder(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(gin.H{
		"order": order,
		"items": items,
	}, ""))
}

// Checkout handles POST /orders
func (h *OrderHandler) Checkout(c *gin.Context) {
	userID := c.GetString("userID")
	order, err := h.orderService.Checkout(c.Request.Context(), userID)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.SuccessResponse(order, "Order created"))
}

// Pay handles POST /orders/:id/pay
func (h *OrderHandler) Pay(c *gin.Context) {
	userID := c.GetString("userID")
	order, err := h.orderService.Pay(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(order, "Payment successful"))
}

// CancelOrder handles PUT /orders/:id/cancel
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	userID := c.GetString("userID")
	order, err := h.orderService.CancelOrder(c.Request.Context(), userID, c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(order, "Order cancelled"))
}
