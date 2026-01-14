package domain

import "time"

// Category represents a product category
type Category struct {
	ID           int64     `json:"id" db:"category_id"`
	CategoryName string    `json:"category_name" db:"category_name"`       // unique, max 100
	Description  *string   `json:"description,omitempty" db:"description"` // nullable
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// CreateCategoryRequest represents category creation payload
type CreateCategoryRequest struct {
	CategoryName string  `json:"category_name" binding:"required,min=1,max=100"`
	Description  *string `json:"description,omitempty"`
	IsActive     *bool   `json:"is_active,omitempty"`
}

// UpdateCategoryRequest represents category update payload
type UpdateCategoryRequest struct {
	CategoryName *string `json:"category_name,omitempty" binding:"omitempty,min=1,max=100"`
	Description  *string `json:"description,omitempty"`
	IsActive     *bool   `json:"is_active,omitempty"`
}
