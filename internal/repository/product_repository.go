package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"

	"github.com/wms/internal/domain"
	"github.com/wms/pkg/database"
	"go.uber.org/zap"
)

type productRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewProductRepository(db *database.PostgresDB, logger *zap.Logger) domain.ProductRepository {
	return &productRepository{
		db:     db,
		logger: logger,
	}
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
	query := `
		INSERT INTO products (sku, product_name, category_id, unit, current_stock, min_stock_level, description, image_url, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING product_id, created_at, updated_at
	`

	err := r.db.Pool.QueryRow(ctx, query, product.SKU, product.ProductName, product.CategoryID, product.Unit, product.CurrentStock, product.MinStockLevel, product.Description, product.ImageURL, product.IsActive, product.CreatedBy).Scan(&product.ProductID, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *productRepository) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	query := `
		SELECT product_id, sku, product_name, category_id, unit, current_stock, min_stock_level, description, image_url, is_active, created_by, created_at, updated_at
		FROM products
		WHERE product_id = $1 AND is_active = $2
	`

	product := &domain.Product{}
	err := r.db.Pool.QueryRow(ctx, query, id, true).Scan(&product.ProductID, &product.SKU, &product.ProductName, &product.CategoryID, &product.Unit, &product.CurrentStock, &product.MinStockLevel, &product.Description, &product.ImageURL, &product.IsActive, &product.CreatedBy, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return product, nil
}

func (r *productRepository) GetBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	query := `
		SELECT product_id, sku, product_name, category_id, unit, current_stock, min_stock_level, description, image_url, is_active, created_by, created_at, updated_at
		FROM products
		WHERE sku = $1 AND is_active = $2
	`

	product := &domain.Product{}
	err := r.db.Pool.QueryRow(ctx, query, sku, true).Scan(&product.ProductID, &product.SKU, &product.ProductName, &product.CategoryID, &product.Unit, &product.CurrentStock, &product.MinStockLevel, &product.Description, &product.ImageURL, &product.IsActive, &product.CreatedBy, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("product", err)
		}
		return nil, err
	}
	return product, nil
}

func (r *productRepository) Update(ctx context.Context, product *domain.Product) error {
	query := `
		UPDATE products
		SET sku = $1, product_name = $2, category_id = $3, unit = $4, current_stock = $5, min_stock_level = $6, description = $7, image_url = $8, is_active = $9, created_by = $10
		WHERE product_id = $11
	`

	_, err := r.db.Pool.Exec(ctx, query, product.SKU, product.ProductName, product.CategoryID, product.Unit, product.CurrentStock, product.MinStockLevel, product.Description, product.ImageURL, product.IsActive, product.CreatedBy, product.ProductID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NewNotFoundError("product", err)
		}
		return err
	}
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM products
		WHERE product_id = $1
	`

	_, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.NewNotFoundError("product", err)
		}
		return err
	}
	return nil
}

func (r *productRepository) List(ctx context.Context, filter domain.ProductFilter, pagination domain.Pagination) ([]domain.Product, int64, error) {
	// Build query using QueryBuilder
	qb := database.NewQueryBuilder()

	// Apply filters
	r.applyProductFilters(qb, filter)

	// Count total
	total, err := r.countProducts(ctx, qb)
	if err != nil {
		return nil, 0, err
	}

	// Fetch paginated results
	products, err := r.fetchProducts(ctx, qb, pagination)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// applyProductFilters builds WHERE conditions from filter
func (r *productRepository) applyProductFilters(qb *database.QueryBuilder, filter domain.ProductFilter) {
	// Category filter
	if filter.CategoryID != nil {
		qb.Where("category_id", *filter.CategoryID)
	}

	// Active filter (default: true)
	if filter.IsActive != nil {
		qb.Where("is_active", *filter.IsActive)
	} else {
		qb.Where("is_active", true)
	}

	// Search across multiple columns
	qb.WhereLikeIf(filter.Search, "sku", "product_name", "description")

	// Stock range filters
	if filter.MinStock != nil {
		qb.WhereOp("current_stock", ">=", *filter.MinStock)
	}
	if filter.MaxStock != nil {
		qb.WhereOp("current_stock", "<=", *filter.MaxStock)
	}
}

// countProducts returns total count matching filters
func (r *productRepository) countProducts(ctx context.Context, qb *database.QueryBuilder) (int64, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM products WHERE %s", qb.WhereClause())

	var total int64
	if err := r.db.Pool.QueryRow(ctx, query, qb.Args()...).Scan(&total); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.NewNotFoundError("product", err)
		}
		return 0, err
	}
	return total, nil
}

// fetchProducts returns paginated product list
func (r *productRepository) fetchProducts(ctx context.Context, qb *database.QueryBuilder, pagination domain.Pagination) ([]domain.Product, error) {
	limitIdx := qb.AppendArg(pagination.PageSize)
	offsetIdx := qb.AppendArg(pagination.GetOffset())

	query := fmt.Sprintf(`
		SELECT product_id, sku, product_name, category_id, unit, current_stock, 
		       min_stock_level, description, image_url, is_active, created_by, 
		       created_at, updated_at
		FROM products
		WHERE %s
		ORDER BY product_id ASC
		LIMIT $%d OFFSET $%d
	`, qb.WhereClause(), limitIdx, offsetIdx)

	rows, err := r.db.Pool.Query(ctx, query, qb.Args()...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewNotFoundError("product", err)
		}
		return nil, err
	}
	defer rows.Close()

	return r.scanProducts(rows)
}

// scanProducts scans rows into Product slice
func (r *productRepository) scanProducts(rows interface {
	Next() bool
	Scan(dest ...interface{}) error
}) ([]domain.Product, error) {
	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(
			&p.ProductID, &p.SKU, &p.ProductName, &p.CategoryID, &p.Unit,
			&p.CurrentStock, &p.MinStockLevel, &p.Description, &p.ImageURL,
			&p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, domain.NewNotFoundError("product", err)
			}
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *productRepository) ExistsBySKU(ctx context.Context, sku string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM products WHERE sku = $1 AND is_active = $2
	`

	var count int64
	err := r.db.Pool.QueryRow(ctx, query, sku, true).Scan(&count)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, domain.NewNotFoundError("product", err)
		}
		return false, err
	}
	return count > 0, nil
}

func (r *productRepository) SetStock(ctx context.Context, id int64, quantity float64) error {
	query := `
		UPDATE products
		SET current_stock = $1
		WHERE product_id = $2 AND is_active = $3
	`
	_, err := r.db.Pool.Exec(ctx, query, quantity, id, true)
	if err != nil {
		return err
	}
	return nil
}
