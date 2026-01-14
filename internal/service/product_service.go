package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/wms/internal/domain"
	"github.com/wms/pkg/cache"
	"go.uber.org/zap"
)

type productService struct {
	productRepository domain.ProductRepository
	cache             *cache.RedisCache
	logger            *zap.Logger
}

func NewProductService(productRepository domain.ProductRepository, cache *cache.RedisCache) domain.ProductService {
	return &productService{productRepository: productRepository, cache: cache}
}

func (s *productService) Create(ctx context.Context, req domain.CreateProductRequest, createdBy uuid.UUID) (*domain.Product, error) {
	product := &domain.Product{
		SKU:           req.SKU,
		ProductName:   req.ProductName,
		CategoryID:    req.CategoryID,
		Unit:          req.Unit,
		MinStockLevel: req.MinStockLevel,
		Description:   req.Description,
		ImageURL:      req.ImageURL,
		IsActive:      *req.IsActive,
		CreatedBy:     createdBy,
	}

	exists, err := s.productRepository.ExistsBySKU(ctx, req.SKU)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.NewAlreadyExistsError("product SKU", domain.ErrDupKey)
	}

	err = s.productRepository.Create(ctx, product)
	if err != nil {
		return nil, err
	}

	err = s.cache.Set(ctx, "product:"+req.SKU, product)
	if err != nil {
		return nil, domain.NewCacheError("failed to set product in cache", err)
	}

	return product, nil
}

func (s *productService) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) GetBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	product, err := s.productRepository.GetBySKU(ctx, sku)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) Update(ctx context.Context, id int64, req domain.UpdateProductRequest) (*domain.Product, error) {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	product.ProductName = *req.ProductName
	if req.CategoryID != nil {
		product.CategoryID = req.CategoryID
	}
	if req.Unit != nil {
		product.Unit = *req.Unit
	}
	if req.MinStockLevel != nil {
		product.MinStockLevel = *req.MinStockLevel
	}
	if req.Description != nil {
		product.Description = req.Description
	}
	if req.ImageURL != nil {
		product.ImageURL = req.ImageURL
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}
	err = s.productRepository.Update(ctx, product)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) Delete(ctx context.Context, id int64) error {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if product.CurrentStock > 0 {
		return domain.NewBadRequestError("product has stock", nil)
	}

	err = s.productRepository.Delete(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *productService) List(ctx context.Context, filter domain.ProductFilter, pagination domain.Pagination) (domain.ProductListResponse, error) {
	products, total, err := s.productRepository.List(ctx, filter, pagination)
	if err != nil {
		return domain.ProductListResponse{}, err
	}
	return domain.ProductListResponse{
		Data:       products,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		TotalItems: total,
		TotalPages: int((total + int64(pagination.PageSize) - 1) / int64(pagination.PageSize)),
	}, nil
}

func (s *productService) SetStock(ctx context.Context, id int64, quantity float64) error {
	err := s.productRepository.SetStock(ctx, id, quantity)
	if err != nil {
		return err
	}
	return nil
}

func (s *productService) AdjustStock(ctx context.Context, id int64, delta float64) error {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return err
	}
	err = s.productRepository.SetStock(ctx, id, product.CurrentStock+delta)
	if err != nil {
		return err
	}
	return nil
}

func (s *productService) GetStock(ctx context.Context, id int64) (float64, error) {
	product, err := s.productRepository.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	return product.CurrentStock, nil
}

func (s *productService) GetStockBySKU(ctx context.Context, sku string) (float64, error) {
	product, err := s.productRepository.GetBySKU(ctx, sku)
	if err != nil {
		return 0, err
	}
	return product.CurrentStock, nil
}

func (s *productService) GetStockByCategory(ctx context.Context, categoryID int64) (float64, error) {
	products, _, err := s.productRepository.List(ctx, domain.ProductFilter{CategoryID: &categoryID}, domain.Pagination{Page: 1, PageSize: 1000000})
	if err != nil {
		return 0, err
	}
	var totalStock float64
	for _, product := range products {
		totalStock += product.CurrentStock
	}
	return totalStock, nil
}

func (s *productService) GetStockByCategoryAndSKU(ctx context.Context, categoryID int64, sku string) (float64, error) {
	products, _, err := s.productRepository.List(ctx, domain.ProductFilter{CategoryID: &categoryID, Search: sku}, domain.Pagination{Page: 1, PageSize: 1000000})
	if err != nil {
		return 0, err
	}
	var totalStock float64
	for _, product := range products {
		totalStock += product.CurrentStock
	}
	return totalStock, nil
}

func (s *productService) GetStockByCategoryAndProductName(ctx context.Context, categoryID int64, productName string) (float64, error) {
	products, _, err := s.productRepository.List(ctx, domain.ProductFilter{CategoryID: &categoryID, Search: productName}, domain.Pagination{Page: 1, PageSize: 1000000})
	if err != nil {
		return 0, err
	}
	var totalStock float64
	for _, product := range products {
		totalStock += product.CurrentStock
	}
	return totalStock, nil
}
