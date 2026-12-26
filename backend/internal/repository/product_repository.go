package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type productRepository struct {
	db *gorm.DB
}

func newProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
	return wrapError("create product", r.db.WithContext(ctx).Create(product).Error)
}

func (r *productRepository) Update(ctx context.Context, product *domain.Product) error {
	return wrapError(
		"update product",
		r.db.WithContext(ctx).Omit("ProductType").Save(product).Error,
	)
}

func (r *productRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var product domain.Product
	if err := r.db.WithContext(ctx).
		Preload("ProductType").
		First(&product, "id = ?", id).
		Error; err != nil {
		return nil, wrapError("find product by id", err)
	}
	return &product, nil
}

func (r *productRepository) FindByBarcode(ctx context.Context, barcode string) (*domain.Product, error) {
	var product domain.Product
	err := r.db.WithContext(ctx).
		Preload("ProductType").
		Where("barcode = ?", strings.TrimSpace(barcode)).
		First(&product).
		Error
	if err != nil {
		return nil, wrapError("find product by barcode", err)
	}
	return &product, nil
}

func (r *productRepository) FindByAnyBarcode(
	ctx context.Context,
	barcode string,
) (*domain.Product, error) {
	var product domain.Product
	err := r.db.WithContext(ctx).
		Preload("ProductType").
		Where("barcode = ? OR external_barcode = ?", strings.TrimSpace(barcode), strings.TrimSpace(barcode)).
		First(&product).
		Error
	if err != nil {
		return nil, wrapError("find product by any barcode", err)
	}
	return &product, nil
}

func (r *productRepository) List(
	ctx context.Context,
	filter ProductFilter,
) ([]domain.Product, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).Model(&domain.Product{})
		if search := strings.TrimSpace(filter.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.Where(
				`(name ILIKE ? OR barcode ILIKE ? OR external_barcode ILIKE ? OR manufacturer ILIKE ? OR vendor ILIKE ? OR external_id ILIKE ?)`,
				pattern, pattern, pattern, pattern, pattern, pattern,
			)
		}
		if filter.ProductTypeID != nil {
			query = query.Where("product_type_id = ?", *filter.ProductTypeID)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count products", err)
	}

	limit, offset := filter.Page.normalize()
	var products []domain.Product
	if err := base().
		Preload("ProductType").
		Order("name ASC, barcode ASC").
		Limit(limit).
		Offset(offset).
		Find(&products).
		Error; err != nil {
		return nil, 0, wrapError("list products", err)
	}
	return products, total, nil
}

func (r *productRepository) AssignTypeByExternalIDs(
	ctx context.Context,
	externalIDs []string,
	productTypeID uint64,
) (matched, updated int64, err error) {
	if len(externalIDs) == 0 {
		return 0, 0, nil
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Product{}).
			Where("external_id IN ?", externalIDs).
			Count(&matched).Error; err != nil {
			return err
		}
		result := tx.Model(&domain.Product{}).
			Where(
				"external_id IN ? AND (product_type_id IS NULL OR product_type_id <> ?)",
				externalIDs,
				productTypeID,
			).
			Update("product_type_id", productTypeID)
		if result.Error != nil {
			return result.Error
		}
		updated = result.RowsAffected
		return nil
	})
	return matched, updated, wrapError("assign product type by external IDs", err)
}

func (r *productRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.Product{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete product", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
