package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wms/internal/domain"
	"go.uber.org/zap"
)

type ProductHandler struct {
	productService domain.ProductService
	logger         *zap.Logger
}

func NewProductHandler(productService domain.ProductService, logger *zap.Logger) *ProductHandler {
	return &ProductHandler{
		productService: productService,
		logger:         logger,
	}
}

// @Summary Create a new product
// @Description Create a new product
// @Tags products
// @Accept json
// @Produce json
// @Param product body domain.CreateProductRequest true "Product"
// @Success 201 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products [post]
// @Security BearerAuth
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req domain.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		HandleError(c, domain.NewValidationError("invalid request body", err), h.logger)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Success: false,
			Error: &ErrorInfo{
				Code:    "UNAUTHORIZED",
				Message: "missing user context",
			},
		})
		return
	}

	var userIDUUID uuid.UUID
	switch v := userID.(type) {
	case uuid.UUID:
		userIDUUID = v
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			HandleError(c, domain.NewAppError(domain.ErrCodeUnauthorized, "invalid user ID", errors.New("invalid user ID type")), h.logger)
			return
		}
		userIDUUID = parsed
	default:
		HandleError(c, domain.NewAppError(domain.ErrCodeUnauthorized, "invalid user ID", errors.New("invalid user ID type")), h.logger)
		return
	}

	product, err := h.productService.Create(c.Request.Context(), req, userIDUUID)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusCreated, SuccessResponse{
		Success: true,
		Data:    product,
	})
}

// @Summary Get a product by ID
// @Description Get a product by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/{id} [get]
// @Security BearerAuth
func (h *ProductHandler) GetProduct(c *gin.Context) {
	productID := c.Param("id")
	productIDInt64, err := strconv.ParseInt(productID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid product ID", errors.New("invalid product ID type")), h.logger)
		return
	}
	product, err := h.productService.GetByID(c.Request.Context(), productIDInt64)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    product,
	})
}

// @Summary Update a product
// @Description Update a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param product body domain.UpdateProductRequest true "Product"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/{id} [put]
// @Security BearerAuth
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productID := c.Param("id")
	productIDInt64, err := strconv.ParseInt(productID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid product ID", errors.New("invalid product ID type")), h.logger)
		return
	}
	var req domain.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		HandleError(c, domain.NewValidationError("invalid request body", err), h.logger)
		return
	}
	product, err := h.productService.Update(c.Request.Context(), productIDInt64, req)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    product,
	})
}

// @Summary Delete a product
// @Description Delete a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/{id} [delete]
// @Security BearerAuth
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productID := c.Param("id")
	productIDInt64, err := strconv.ParseInt(productID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid product ID", errors.New("invalid product ID type")), h.logger)
		return
	}
	err = h.productService.Delete(c.Request.Context(), productIDInt64)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    nil,
	})
}

// @Summary List products
// @Description List products
// @Tags products
// @Accept json
// @Produce json
// @Param filter query domain.ProductFilter true "Filter"
// @Param pagination query domain.Pagination true "Pagination"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products [get]
// @Security BearerAuth
func (h *ProductHandler) ListProducts(c *gin.Context) {
	var filter domain.ProductFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		HandleError(c, domain.NewValidationError("invalid filter", err), h.logger)
		return
	}
	pagination := domain.Pagination{
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}
	products, err := h.productService.List(c.Request.Context(), filter, pagination)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    products,
	})
}

// @Summary Set stock for a product
// @Description Set stock for a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param quantity query float64 true "Quantity"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/{id}/stock [post]
// @Security BearerAuth
func (h *ProductHandler) SetStock(c *gin.Context) {
	productID := c.Param("id")
	productIDInt64, err := strconv.ParseInt(productID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid product ID", errors.New("invalid product ID type")), h.logger)
		return
	}
	quantity := c.Query("quantity")
	quantityFloat64, err := strconv.ParseFloat(quantity, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid quantity", errors.New("invalid quantity type")), h.logger)
		return
	}
	err = h.productService.SetStock(c.Request.Context(), productIDInt64, quantityFloat64)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    "Stock set successfully",
	})
}

// @Summary Get stock for a product
// @Description Get stock for a product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/{id}/stock [get]
// @Security BearerAuth
func (h *ProductHandler) GetStock(c *gin.Context) {
	productID := c.Param("id")
	productIDInt64, err := strconv.ParseInt(productID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid product ID", errors.New("invalid product ID type")), h.logger)
		return
	}
	stock, err := h.productService.GetStock(c.Request.Context(), productIDInt64)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    stock,
	})
}

// @Summary Get stock by SKU
// @Description Get stock by SKU
// @Tags products
// @Accept json
// @Produce json
// @Param sku path string true "SKU"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/stock/sku/{sku} [get]
// @Security BearerAuth
func (h *ProductHandler) GetStockBySKU(c *gin.Context) {
	sku := c.Param("sku")
	stock, err := h.productService.GetStockBySKU(c.Request.Context(), sku)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    stock,
	})
}

// @Summary Get stock by category
// @Description Get stock by category
// @Tags products
// @Accept json
// @Produce json
// @Param category_id path int true "Category ID"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/stock/category/{category_id} [get]
// @Security BearerAuth
func (h *ProductHandler) GetStockByCategory(c *gin.Context) {
	categoryID := c.Param("category_id")
	categoryIDInt64, err := strconv.ParseInt(categoryID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid category ID", errors.New("invalid category ID type")), h.logger)
		return
	}
	stock, err := h.productService.GetStockByCategory(c.Request.Context(), categoryIDInt64)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    stock,
	})
}

// @Summary Get stock by category and SKU
// @Description Get stock by category and SKU
// @Tags products
// @Accept json
// @Produce json
// @Param category_id path int true "Category ID"
// @Param sku path string true "SKU"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/stock/category/{category_id}/sku/{sku} [get]
// @Security BearerAuth
func (h *ProductHandler) GetStockByCategoryAndSKU(c *gin.Context) {
	categoryID := c.Param("category_id")
	categoryIDInt64, err := strconv.ParseInt(categoryID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid category ID", errors.New("invalid category ID type")), h.logger)
		return
	}
	sku := c.Param("sku")
	stock, err := h.productService.GetStockByCategoryAndSKU(c.Request.Context(), categoryIDInt64, sku)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    stock,
	})
}

// @Summary Get stock by category and product name
// @Description Get stock by category and product name
// @Tags products
// @Accept json
// @Produce json
// @Param category_id path int true "Category ID"
// @Param product_name path string true "Product Name"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/products/stock/category/{category_id}/product-name/{product_name} [get]
// @Security BearerAuth
func (h *ProductHandler) GetStockByCategoryAndProductName(c *gin.Context) {
	categoryID := c.Param("category_id")
	categoryIDInt64, err := strconv.ParseInt(categoryID, 10, 64)
	if err != nil {
		HandleError(c, domain.NewAppError(domain.ErrCodeInvalidInput, "invalid category ID", errors.New("invalid category ID type")), h.logger)
		return
	}
	productName := c.Param("product_name")
	stock, err := h.productService.GetStockByCategoryAndProductName(c.Request.Context(), categoryIDInt64, productName)
	if err != nil {
		HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Data:    stock,
	})
}
