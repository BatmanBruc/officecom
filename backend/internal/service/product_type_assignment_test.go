package service

import (
	"context"
	"reflect"
	"testing"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

type assignProductTypeRepo struct {
	repository.ProductRepository
	codes     []string
	typeID    uint64
	matched   int64
	updated   int64
	updateErr error
}

func (r *assignProductTypeRepo) AssignTypeByExternalIDs(
	_ context.Context,
	externalIDs []string,
	productTypeID uint64,
) (int64, int64, error) {
	r.codes = append([]string(nil), externalIDs...)
	r.typeID = productTypeID
	return r.matched, r.updated, r.updateErr
}

type assignProductTypeTypesRepo struct {
	repository.EquipmentTypeRepository
	types map[string]*domain.EquipmentType
}

func (r *assignProductTypeTypesRepo) FindTypeByCode(
	_ context.Context,
	code string,
) (*domain.EquipmentType, error) {
	typeItem, exists := r.types[code]
	if !exists {
		return nil, repository.ErrNotFound
	}
	return typeItem, nil
}

func TestAssignProductTypeByCodes(t *testing.T) {
	products := &assignProductTypeRepo{matched: 2, updated: 2}
	service := &ProductService{
		products: products,
		productTypes: &assignProductTypeTypesRepo{
			types: map[string]*domain.EquipmentType{
				"toner": {ID: 96, Code: "toner", Name: "Тонер"},
			},
		},
	}

	result, err := service.AssignProductTypeByCodes(context.Background(), "toner", []ProductTypeAssignment{
		{
			Code:       " 00000002000 ",
			Name:       "Тонер HP",
			CategoryID: "wrong-category",
			Confidence: 0.9,
			Reason:     "информационное поле",
		},
		{Code: "00000002000", CategoryID: "another-category"},
		{Code: "00000002001"},
		{Code: "   "},
	})
	if err != nil {
		t.Fatalf("AssignProductTypeByCodes() error = %v", err)
	}
	if !reflect.DeepEqual(products.codes, []string{"00000002000", "00000002001"}) {
		t.Fatalf("codes = %#v", products.codes)
	}
	if products.typeID != 96 {
		t.Fatalf("typeID = %d, want 96", products.typeID)
	}
	if result.TypeCode != "toner" ||
		result.Requested != 2 ||
		result.Matched != 2 ||
		result.Updated != 2 ||
		result.NotFound != 0 {
		t.Fatalf("result = %#v", result)
	}
}

func TestAssignProductTypeByCodesRejectsUnknownType(t *testing.T) {
	service := &ProductService{
		productTypes: &assignProductTypeTypesRepo{types: map[string]*domain.EquipmentType{}},
	}
	if _, err := service.AssignProductTypeByCodes(
		context.Background(),
		"missing",
		[]ProductTypeAssignment{{Code: "00000002000"}},
	); err == nil {
		t.Fatal("AssignProductTypeByCodes() error = nil, want unknown type error")
	}
}
