package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user persistence
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByUserID(ctx context.Context, id uuid.UUID) (*User, error)
}

// AuthService defines authentication use cases
type AuthService interface {
	Login(ctx context.Context, req LoginRequest) (*AuthResult, error)
	Logout(ctx context.Context, token string) error
	GetProfile(ctx context.Context, userID uuid.UUID) (*UserResponse, error)
}

// AuthResult contains auth output
type AuthResult struct {
	User        UserResponse
	AccessToken string
	ExpiresAt   int64
}

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id int64) (*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ProductFilter, pagination Pagination) ([]Product, int64, error)
	// Check if SKU exists
	ExistsBySKU(ctx context.Context, sku string) (bool, error)
	SetStock(ctx context.Context, id int64, quantity float64) error
}

// ProductService defines the interface for product business logic
type ProductService interface {
	Create(ctx context.Context, req CreateProductRequest, createdBy uuid.UUID) (*Product, error)
	GetByID(ctx context.Context, id int64) (*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	Update(ctx context.Context, id int64, req UpdateProductRequest) (*Product, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ProductFilter, pagination Pagination) (ProductListResponse, error)
	// Stock management
	AdjustStock(ctx context.Context, id int64, delta float64) error
	SetStock(ctx context.Context, id int64, quantity float64) error
	GetStock(ctx context.Context, id int64) (float64, error)
	GetStockBySKU(ctx context.Context, sku string) (float64, error)
	GetStockByCategory(ctx context.Context, categoryID int64) (float64, error)
	GetStockByCategoryAndSKU(ctx context.Context, categoryID int64, sku string) (float64, error)
	GetStockByCategoryAndProductName(ctx context.Context, categoryID int64, productName string) (float64, error)
}

// CategoryRepository defines the interface for category data access
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetAll(ctx context.Context, includeInactive bool) ([]Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id int64) error
}
