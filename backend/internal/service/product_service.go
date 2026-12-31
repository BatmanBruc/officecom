package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// ProductService — управление справочником комплектующих.
type ProductService struct {
	products     repository.ProductRepository
	productTypes repository.EquipmentTypeRepository
}

// NewProductService создаёт сервис комплектующих.
func NewProductService(
	products repository.ProductRepository,
	productTypes repository.EquipmentTypeRepository,
) *ProductService {
	return &ProductService{products: products, productTypes: productTypes}
}

// CreateProductInput — создание товара.
type CreateProductInput struct {
	ActorRole domain.Role

	Barcode         string
	Name            string
	Price           float64
	Unit            string
	Manufacturer    string
	ExternalID      string
	ExternalBarcode string
	ProductTypeID   *uint64
	Attributes      map[string]any
}

// UpdateProductInput — частичное изменение товара.
type UpdateProductInput struct {
	ActorRole domain.Role
	ProductID uuid.UUID

	Barcode         *string
	Name            *string
	Price           *float64
	Unit            *string
	Manufacturer    *string
	ExternalID      *string
	ExternalBarcode *string
	ProductTypeID   *uint64
	Attributes      *map[string]any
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

// CreateProduct создаёт товар в справочнике.
func (s *ProductService) CreateProduct(
	ctx context.Context,
	input CreateProductInput,
) (*domain.Product, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: добавлять товары может менеджер или администратор", ErrForbidden)
	}
	if input.ProductTypeID == nil {
		return nil, invalid("выберите группу товара")
	}
	productType, err := s.ensureProductType(ctx, *input.ProductTypeID)
	if err != nil {
		return nil, err
	}
	barcode := strings.TrimSpace(input.Barcode)
	name := strings.TrimSpace(input.Name)
	unit := strings.TrimSpace(input.Unit)
	if unit == "" {
		unit = "шт"
	}
	if utf8.RuneCountInString(unit) > 30 {
		return nil, invalid("единица измерения слишком длинная")
	}
	manufacturer := strings.TrimSpace(input.Manufacturer)
	externalID := strings.TrimSpace(input.ExternalID)
	externalBarcode := strings.TrimSpace(input.ExternalBarcode)
	if err := validateProduct(barcode, name, input.Price, manufacturer, externalID); err != nil {
		return nil, err
	}
	if err := s.ensureUniqueBarcode(ctx, barcode, uuid.Nil); err != nil {
		return nil, err
	}
	attributes := input.Attributes
	if attributes == nil {
		attributes = map[string]any{}
	}
	normalizedAttributes, err := validateTypeAttributes(
		ctx, s.productTypes, productType.ID, attributes, nil,
		domain.EquipmentFieldScopeProduct,
	)
	if err != nil {
		return nil, err
	}
	rawAttributes, err := json.Marshal(normalizedAttributes)
	if err != nil {
		return nil, err
	}
	product := &domain.Product{
		Barcode:         barcode,
		Name:            name,
		Price:           input.Price,
		Unit:            unit,
		Manufacturer:    manufacturer,
		ExternalID:      externalID,
		ExternalBarcode: externalBarcode,
		ProductTypeID:   input.ProductTypeID,
		Attributes:      domain.JSONB(rawAttributes),
	}
	if err := s.products.Create(ctx, product); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.GetProduct(ctx, product.ID)
}

// UpdateProduct изменяет товар в справочнике.
func (s *ProductService) UpdateProduct(
	ctx context.Context,
	input UpdateProductInput,
) (*domain.Product, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять товары может менеджер или администратор", ErrForbidden)
	}
	product, err := s.products.FindByID(ctx, input.ProductID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.ProductTypeID != nil {
		if _, err := s.ensureProductType(ctx, *input.ProductTypeID); err != nil {
			return nil, err
		}
		product.ProductTypeID = input.ProductTypeID
	}
	if input.Barcode != nil {
		product.Barcode = strings.TrimSpace(*input.Barcode)
	}
	if input.Name != nil {
		product.Name = strings.TrimSpace(*input.Name)
	}
	if input.Price != nil {
		product.Price = *input.Price
	}
	if input.Unit != nil {
		unit := strings.TrimSpace(*input.Unit)
		if unit == "" {
			unit = "шт"
		}
		if utf8.RuneCountInString(unit) > 30 {
			return nil, invalid("единица измерения слишком длинная")
		}
		product.Unit = unit
	}
	if input.Manufacturer != nil {
		product.Manufacturer = strings.TrimSpace(*input.Manufacturer)
	}
	if input.ExternalID != nil {
		product.ExternalID = strings.TrimSpace(*input.ExternalID)
	}
	if input.ExternalBarcode != nil {
		product.ExternalBarcode = strings.TrimSpace(*input.ExternalBarcode)
	}
	if product.ProductTypeID == nil {
		return nil, invalid("выберите группу товара")
	}
	attributes := map[string]any{}
	if len(product.Attributes) > 0 {
		if err := json.Unmarshal(product.Attributes, &attributes); err != nil {
			return nil, err
		}
	}
	existingAttributes := attributes
	if input.Attributes != nil {
		attributes = *input.Attributes
	}
	normalizedAttributes, err := validateTypeAttributes(
		ctx, s.productTypes, *product.ProductTypeID, attributes, existingAttributes,
		domain.EquipmentFieldScopeProduct,
	)
	if err != nil {
		return nil, err
	}
	rawAttributes, err := json.Marshal(normalizedAttributes)
	if err != nil {
		return nil, err
	}
	product.Attributes = domain.JSONB(rawAttributes)
	if err := validateProduct(
		product.Barcode, product.Name, product.Price, product.Manufacturer, product.ExternalID,
	); err != nil {
		return nil, err
	}
	if err := s.ensureUniqueBarcode(ctx, product.Barcode, product.ID); err != nil {
		return nil, err
	}
	if err := s.products.Update(ctx, product); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.GetProduct(ctx, product.ID)
}

func (s *ProductService) ensureProductType(
	ctx context.Context,
	id uint64,
) (*domain.EquipmentType, error) {
	productType, err := s.productTypes.FindTypeByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, invalid("тип товара не найден")
		}
		return nil, mapRepositoryError(err)
	}
	return productType, nil
}

func (s *ProductService) ensureUniqueBarcode(
	ctx context.Context,
	barcode string,
	productID uuid.UUID,
) error {
	existing, err := s.products.FindByBarcode(ctx, barcode)
	if err == nil && existing != nil && existing.ID != productID {
		return conflict("товар с таким штрихкодом уже существует")
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return mapRepositoryError(err)
	}
	return nil
}

func validateProduct(barcode, name string, price float64, manufacturer, externalID string) error {
	if !domain.IsValidEAN13WithPrefix(barcode, "20") {
		return invalid("штрихкод товара должен быть корректным EAN-13 с префиксом 20")
	}
	if name == "" {
		return invalid("укажите название товара")
	}
	if len(name) > 200 {
		return invalid("название товара слишком длинное")
	}
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return invalid("цена товара не может быть отрицательной")
	}
	if len(manufacturer) > 200 {
		return invalid("производитель слишком длинный")
	}
	if len(externalID) > 200 {
		return invalid("внешний ID товара слишком длинный")
	}
	return nil
}
