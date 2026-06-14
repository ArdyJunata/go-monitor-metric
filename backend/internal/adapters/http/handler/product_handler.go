package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"sneakfeet/internal/adapters/http/middleware"
	"sneakfeet/internal/ports"
	"sneakfeet/pkg/response"
)

// ProductHandler handles all product, category, and search endpoints.
type ProductHandler struct {
	productService ports.ProductService
}

// NewProductHandler creates a new ProductHandler.
func NewProductHandler(productService ports.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// ListProducts handles GET /products
func (h *ProductHandler) ListProducts(c *gin.Context) {
	filter := buildProductFilter(c)
	products, total, err := h.productService.ListProducts(c.Request.Context(), filter)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.PaginatedResponse(products, total, filter.Page, filter.Limit))
}

// GetFeatured handles GET /products/featured
func (h *ProductHandler) GetFeatured(c *gin.Context) {
	products, err := h.productService.GetFeatured(c.Request.Context())
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(products, ""))
}

// GetProduct handles GET /products/:id
func (h *ProductHandler) GetProduct(c *gin.Context) {
	product, err := h.productService.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(product, ""))
}

// GetVariants handles GET /products/:id/variants
func (h *ProductHandler) GetVariants(c *gin.Context) {
	variants, err := h.productService.GetVariants(c.Request.Context(), c.Param("id"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(variants, ""))
}

// ListCategories handles GET /categories
func (h *ProductHandler) ListCategories(c *gin.Context) {
	categories, err := h.productService.GetCategories(c.Request.Context())
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(categories, ""))
}

// GetProductsByCategory handles GET /categories/:slug/products
func (h *ProductHandler) GetProductsByCategory(c *gin.Context) {
	products, err := h.productService.GetProductsByCategory(c.Request.Context(), c.Param("slug"))
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.SuccessResponse(products, ""))
}

// Search handles GET /search
func (h *ProductHandler) Search(c *gin.Context) {
	filter := buildProductFilter(c)
	// Override Search from "q" param
	if q := c.Query("q"); q != "" {
		filter.Search = q
	}
	products, total, err := h.productService.ListProducts(c.Request.Context(), filter)
	if err != nil {
		middleware.HandleServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.PaginatedResponse(products, total, filter.Page, filter.Limit))
}

// buildProductFilter constructs a ProductFilter from Gin query parameters.
func buildProductFilter(c *gin.Context) ports.ProductFilter {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))
	minPrice, _ := strconv.ParseFloat(c.Query("minPrice"), 64)
	maxPrice, _ := strconv.ParseFloat(c.Query("maxPrice"), 64)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 12
	}

	return ports.ProductFilter{
		Category: c.Query("category"),
		Color:    c.Query("color"),
		Size:     c.Query("size"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		Search:   c.Query("search"),
		Page:     page,
		Limit:    limit,
	}
}
