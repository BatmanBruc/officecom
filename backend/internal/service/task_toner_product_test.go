package service

import (
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
)

func TestAddTonerProductToTask(t *testing.T) {
	productTypeID := uint64(96)
	productID := uuid.New()
	product := &domain.Product{
		ID:            productID,
		Name:          "Тонер HP",
		ProductTypeID: &productTypeID,
	}
	template := &domain.TaskTypeProduct{
		ID:            uuid.New(),
		ProductTypeID: productTypeID,
	}
	otherProduct := domain.TaskProductItem{
		ProductName: "Картридж",
		Quantity:    1,
		UnitPrice:   1000,
		TotalPrice:  1000,
	}
	oldToner := domain.TaskProductItem{
		TaskTypeProductID: &template.ID,
		ProductName:       "Старый тонер",
		Quantity:          1,
		UnitPrice:         500,
		TotalPrice:        500,
	}
	task := &domain.Task{
		Products: []domain.TaskProductItem{otherProduct, oldToner},
	}

	addTonerProductToTask(task, template, product)

	if len(task.Products) != 2 {
		t.Fatalf("products = %#v", task.Products)
	}
	if task.Products[0].ProductName != "Картридж" {
		t.Fatalf("other product changed: %#v", task.Products[0])
	}
	toner := task.Products[1]
	if toner.ProductName != product.Name ||
		toner.ProductID == nil ||
		*toner.ProductID != productID ||
		toner.TaskTypeProductID == nil ||
		*toner.TaskTypeProductID != template.ID {
		t.Fatalf("toner product = %#v", toner)
	}
	if toner.UnitPrice != 0 || toner.TotalPrice != 0 {
		t.Fatalf("toner price must be zero: %#v", toner)
	}

	addTonerProductToTask(task, template, product)
	if len(task.Products) != 2 {
		t.Fatalf("duplicate toner added: %#v", task.Products)
	}
}

func TestTaskValueExcludesTonerProducts(t *testing.T) {
	task := &domain.Task{
		Services: []domain.TaskServiceItem{
			{TotalPrice: 500},
		},
		Products: []domain.TaskProductItem{
			{
				ProductType: &domain.EquipmentType{Code: "toner"},
				TotalPrice:  1400,
			},
			{
				ProductType: &domain.EquipmentType{Code: "roller"},
				TotalPrice:  300,
			},
		},
	}
	if got, want := taskValue(task), 800.0; got != want {
		t.Fatalf("taskValue() = %v, want %v", got, want)
	}
}
