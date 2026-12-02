package service

import (
	"context"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// ProductService — чтение справочника комплектующих.
type ProductService struct {
	products repository.ProductRepository
}

// NewProductService создаёт сервис комплектующих.
func NewProductService(products repository.ProductRepository) *ProductService {
	return &ProductService{products: products}
}

// ListProducts возвращает комплектующие с поиском и пагинацией.
func (s *ProductService) ListProducts(
	ctx context.Context,
	filter repository.ProductFilter,
) ([]domain.Product, int64, error) {
	products, total, err := s.products.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return products, total, nil
}

// GetProduct возвращает комплектующую по ID.
func (s *ProductService) GetProduct(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Product, error) {
	product, err := s.products.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return product, nil
}
