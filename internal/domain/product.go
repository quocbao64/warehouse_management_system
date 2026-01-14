package domain

import (
	"time"

	"github.com/google/uuid"
)

// Product represents a product in the warehouse
type Product struct {
	ProductID     int64     `json:"product_id" db:"product_id"`
	SKU           string    `json:"sku" db:"sku"`
	ProductName   string    `json:"product_name" db:"product_name"`
	CategoryID    *int64    `json:"category_id,omitempty" db:"category_id"` // nullable FK
	Category      *Category `json:"category,omitempty"`                     // joined data
	Unit          string    `json:"unit" db:"unit"`
	CurrentStock  float64   `json:"current_stock,omitempty" db:"current_stock"`
	MinStockLevel float64   `json:"min_stock_level" db:"min_stock_level"`   // nullable
	Description   *string   `json:"description,omitempty" db:"description"` // nullable
	ImageURL      *string   `json:"image_url,omitempty" db:"image_url"`     // nullable
	IsActive      bool      `json:"is_active" db:"is_active"`
	CreatedBy     uuid.UUID `json:"created_by" db:"created_by"` // FK to users.user_id (UUID)
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// CreateProductRequest represents product creation payload
type CreateProductRequest struct {
	SKU           string  `json:"sku" binding:"required,min=1,max=50"`
	ProductName   string  `json:"product_name" binding:"required,min=1,max=200"`
	CategoryID    *int64  `json:"category_id,omitempty"`
	Unit          string  `json:"unit" binding:"required,max=20"`
	MinStockLevel float64 `json:"min_stock_level" binding:"required,gte=0"`
	Description   *string `json:"description,omitempty"`
	ImageURL      *string `json:"image_url,omitempty"`
	IsActive      *bool   `json:"is_active,omitempty"`
}

// UpdateProductRequest represents product update payload
type UpdateProductRequest struct {
	ProductName   *string  `json:"product_name,omitempty" binding:"omitempty,min=1,max=200"`
	CategoryID    *int64   `json:"category_id,omitempty"`
	Unit          *string  `json:"unit,omitempty" binding:"omitempty,max=20"`
	MinStockLevel *float64 `json:"min_stock_level,omitempty" binding:"omitempty,gte=0"`
	Description   *string  `json:"description,omitempty"`
	ImageURL      *string  `json:"image_url,omitempty"`
	IsActive      *bool    `json:"is_active,omitempty"`
}

// ProductFilter represents filtering options for product listing
type ProductFilter struct {
	CategoryID *int64   `form:"category_id"`
	IsActive   *bool    `form:"is_active"`
	Search     string   `form:"search"` // search in SKU, product_name, description
	MinStock   *float64 `form:"min_stock"`
	MaxStock   *float64 `form:"max_stock"`
	Pagination
}

// ProductListResponse represents paginated product list
type ProductListResponse struct {
	Data       []Product `json:"data"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalItems int64     `json:"total_items"`
	TotalPages int       `json:"total_pages"`
}

// Pagination represents pagination parameters
type Pagination struct {
	Page     int `form:"page" binding:"gte=1"`
	PageSize int `form:"page_size" binding:"gte=1,lte=100"`
}

func (p *Pagination) GetOffset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	return (p.Page - 1) * p.PageSize
}

func (p *Pagination) SetDefaults() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.PageSize == 0 {
		p.PageSize = 10
	}
}

// NewProductListResponse creates a paginated product list response
func NewProductListResponse(data []Product, page, pageSize int, totalItems int64) ProductListResponse {
	totalPages := int(totalItems) / pageSize
	if int(totalItems)%pageSize != 0 {
		totalPages++
	}

	return ProductListResponse{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

// IsLowStock checks if product stock is below minimum level
func (p *Product) IsLowStock() bool {
	return p.CurrentStock < p.MinStockLevel
}

// IsOutOfStock checks if product has no stock
func (p *Product) IsOutOfStock() bool {
	return p.CurrentStock <= 0
}

// CanFulfill checks if product can fulfill requested quantity
func (p *Product) CanFulfill(quantity float64) bool {
	return p.CurrentStock >= quantity
}
