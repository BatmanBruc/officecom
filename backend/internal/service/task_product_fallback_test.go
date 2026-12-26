package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

func TestTaskProductTemplateByCode(t *testing.T) {
	taskType := &domain.TaskType{
		Products: []domain.TaskTypeProduct{
			{
				ID:            uuid.New(),
				ProductTypeID: 101,
				ProductType:   &domain.EquipmentType{ID: 101, Code: "other"},
			},
		},
	}
	template, found := taskProductTemplateByCode(taskType, "other")
	if !found || template == nil || template.ProductTypeID != 101 {
		t.Fatalf("template = %#v, found = %v", template, found)
	}
}

type fallbackProductRepo struct {
	repository.ProductRepository
	product *domain.Product
}

func (r *fallbackProductRepo) FindByID(
	context.Context,
	uuid.UUID,
) (*domain.Product, error) {
	return r.product, nil
}

func TestBuildProductsAllowsAnyTypeInOtherGroup(t *testing.T) {
	productTypeID := uint64(999)
	product := &domain.Product{
		ID:            uuid.New(),
		Name:          "Произвольный товар",
		Price:         250,
		ProductTypeID: &productTypeID,
	}
	templateID := uuid.New()
	service := &TaskManagement{
		products: &fallbackProductRepo{product: product},
	}
	taskType := &domain.TaskType{
		Products: []domain.TaskTypeProduct{
			{
				ID:            templateID,
				ProductTypeID: 101,
				ProductType:   &domain.EquipmentType{ID: 101, Code: "other"},
				Quantity:      1,
			},
		},
	}
	items, err := service.buildProducts(
		context.Background(),
		taskType,
		[]TaskProductSelection{{
			TaskTypeProductID: templateID,
			ProductID:         product.ID,
		}},
	)
	if err != nil {
		t.Fatalf("buildProducts() error = %v", err)
	}
	if len(items) != 1 ||
		items[0].ProductTypeID == nil ||
		*items[0].ProductTypeID != productTypeID ||
		items[0].TotalPrice != 250 {
		t.Fatalf("items = %#v", items)
	}
}
