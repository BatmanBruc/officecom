package service

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

func TestCashRegisterEquipmentAttributes(t *testing.T) {
	input := map[string]any{
		"model":                  "АТОЛ 30Ф",
		"organization":           "ООО «Тест»",
		"address":                "ул. Тестовая, 1",
		"place":                  "Кассовая зона",
		"fn_term":                "15 месяцев",
		"ofd_term":               "36 месяцев",
		"taxation":               "УСН «Доходы»",
		"excise":                 true,
		"marked":                 false,
		"ffd":                    "1.2",
		"phone":                  "+7 (900) 000-00-00",
		"registratsionnyy_nomer": "1234567890123",
		"zavodskoy_nomer_fn":     "9876543210987",
		"workflow_steps":         `{"step2":{"mode":"client_equipment"}}`,
	}

	got := cashRegisterEquipmentAttributes(
		cashRegisterTaskTypeForTest(),
		cashRegisterEquipmentTypeForTest(),
		input,
	)

	want := map[string]any{
		"model_kassy":            "АТОЛ 30Ф",
		"organizatsiya":          "ООО «Тест»",
		"adres_ustanovki":        "ул. Тестовая, 1",
		"mesto_ustanovki":        "Кассовая зона",
		"srok_fn":                "15 месяцев",
		"srok_fd":                "36 месяцев",
		"nalogooblozhenie":       "УСН «Доходы»",
		"aktsiz":                 true,
		"markirovannyy_tovar":    false,
		"registratsionnyy_nomer": "1234567890123",
		"zavodskoy_nomer_fn":     "9876543210987",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("attributes = %#v, want %#v", got, want)
	}
}

func cashRegisterTaskTypeForTest() *domain.TaskType {
	return &domain.TaskType{
		Code: "cash_register_registration",
		Fields: []domain.TaskTypeField{
			{FieldKey: "model", Label: "Модель кассы", IsActive: true},
			{FieldKey: "organization", Label: "Организация", IsActive: true},
			{FieldKey: "address", Label: "Адрес установки", IsActive: true},
			{FieldKey: "place", Label: "Место установки", IsActive: true},
			{FieldKey: "fn_term", Label: "Срок ФН", IsActive: true},
			{FieldKey: "ofd_term", Label: "Срок ОФД", IsActive: true},
			{FieldKey: "taxation", Label: "Налогообложение", IsActive: true},
			{FieldKey: "excise", Label: "Акцизные товары", IsActive: true},
			{FieldKey: "marked", Label: "Маркированные товары", IsActive: true},
			{FieldKey: "ffd", Label: "ФФД", IsActive: true},
			{FieldKey: "phone", Label: "Телефон", IsActive: true},
			{FieldKey: "registratsionnyy_nomer", Label: "Регистрационный номер", IsActive: true},
			{FieldKey: "zavodskoy_nomer_fn", Label: "Заводской номер ФН", IsActive: true},
		},
	}
}

func cashRegisterEquipmentTypeForTest() *domain.EquipmentType {
	return &domain.EquipmentType{
		ID: 107,
		Fields: []domain.EquipmentTypeField{
			{
				FieldKey: "model_kassy",
				Label:    "Модель кассы",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "organizatsiya",
				Label:    "Организация",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "adres_ustanovki",
				Label:    "Адрес установки",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "mesto_ustanovki",
				Label:    "Место установки",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "srok_fn",
				Label:    "Срок фн",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "srok_fd",
				Label:    "Срок фд",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "nalogooblozhenie",
				Label:    "Налогообложение",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "aktsiz",
				Label:    "Акциз",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "markirovannyy_tovar",
				Label:    "Маркированный товар",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "registratsionnyy_nomer",
				Label:    "Регистрационный номер",
				Scope:    domain.EquipmentFieldScopeBoth,
				IsActive: true,
			},
			{
				FieldKey: "zavodskoy_nomer_fn",
				Label:    "Заводской номер ФН",
				Scope:    domain.EquipmentFieldScopeEquipment,
				IsActive: true,
			},
		},
	}
}

type cashRegisterTaskTypeRepo struct {
	repository.TaskTypeRepository
	taskType *domain.TaskType
}

func (r *cashRegisterTaskTypeRepo) FindByID(
	context.Context,
	uuid.UUID,
) (*domain.TaskType, error) {
	return r.taskType, nil
}

type cashRegisterClientEquipmentRepo struct {
	repository.ClientEquipmentRepository
	item *domain.ClientEquipment
}

func (r *cashRegisterClientEquipmentRepo) FindByID(
	context.Context,
	uint64,
) (*domain.ClientEquipment, error) {
	return r.item, nil
}

type cashRegisterEquipmentRepo struct {
	repository.EquipmentRepository
	updated *domain.Equipment
}

func (r *cashRegisterEquipmentRepo) Update(
	_ context.Context,
	equipment *domain.Equipment,
) error {
	r.updated = equipment
	return nil
}

type cashRegisterEquipmentTypeRepo struct {
	repository.EquipmentTypeRepository
	equipmentType *domain.EquipmentType
}

func (r *cashRegisterEquipmentTypeRepo) FindTypeByID(
	context.Context,
	uint64,
) (*domain.EquipmentType, error) {
	return r.equipmentType, nil
}

type cashRegisterProductRepo struct {
	repository.ProductRepository
	item    *domain.Product
	updated *domain.Product
}

func (r *cashRegisterProductRepo) FindByID(
	context.Context,
	uuid.UUID,
) (*domain.Product, error) {
	return r.item, nil
}

func (r *cashRegisterProductRepo) Update(
	_ context.Context,
	product *domain.Product,
) error {
	r.updated = product
	return nil
}

func TestSyncCashRegisterEquipment(t *testing.T) {
	taskTypeID := uuid.New()
	clientEquipmentID := uint64(45)
	taskAttributes, err := json.Marshal(map[string]any{
		"model":          "АТОЛ 30Ф",
		"organization":   "ООО «Тест»",
		"fn_term":        "15 месяцев",
		"ofd_term":       "36 месяцев",
		"workflow_steps": "{}",
	})
	if err != nil {
		t.Fatalf("marshal task attributes: %v", err)
	}

	equipment := &domain.Equipment{
		ID:         10,
		TypeID:     107,
		Attributes: domain.JSONB(`{"existing":"keep"}`),
	}
	equipmentRepo := &cashRegisterEquipmentRepo{}
	service := &TaskManagement{
		taskTypes: &cashRegisterTaskTypeRepo{
			taskType: cashRegisterTaskTypeForTest(),
		},
		clientEquipment: &cashRegisterClientEquipmentRepo{
			item: &domain.ClientEquipment{
				ID:          clientEquipmentID,
				EquipmentID: equipment.ID,
				Equipment:   equipment,
			},
		},
		equipment:      equipmentRepo,
		equipmentTypes: &cashRegisterEquipmentTypeRepo{equipmentType: cashRegisterEquipmentTypeForTest()},
	}
	task := &domain.Task{
		TaskTypeID: &taskTypeID,
		Attributes: domain.JSONB(taskAttributes),
		Equipment: []domain.TaskEquipment{
			{ClientEquipmentID: &clientEquipmentID},
		},
	}

	if err := service.syncCashRegisterRequisites(context.Background(), task); err != nil {
		t.Fatalf("syncCashRegisterRequisites() error = %v", err)
	}

	attributes := decodeAttributes(equipment.Attributes)
	if attributes["existing"] != "keep" {
		t.Fatalf("existing attribute lost: %#v", attributes)
	}
	if attributes["model_kassy"] != "АТОЛ 30Ф" {
		t.Fatalf("model_kassy = %#v", attributes["model_kassy"])
	}
	if attributes["srok_fn"] != "15 месяцев" || attributes["srok_fd"] != "36 месяцев" {
		t.Fatalf("terms not copied: %#v", attributes)
	}
	if _, exists := attributes["model"]; exists {
		t.Fatal("task field model must not be copied as a raw attribute")
	}
	if _, exists := attributes["workflow_steps"]; exists {
		t.Fatal("workflow_steps must not be copied")
	}
	if equipmentRepo.updated == nil {
		t.Fatal("equipment repository Update was not called")
	}
}

func TestSyncCashRegisterProduct(t *testing.T) {
	taskTypeID := uuid.New()
	productID := uuid.New()
	workflow, err := json.Marshal(map[string]any{
		"step2": map[string]any{
			"mode": "product",
			"selection": map[string]any{
				"kind": "product",
				"id":   productID.String(),
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal workflow: %v", err)
	}
	taskAttributes, err := json.Marshal(map[string]any{
		"registratsionnyy_nomer": "1234567890123",
		"zavodskoy_nomer_fn":     "9876543210987",
		"workflow_steps":         string(workflow),
	})
	if err != nil {
		t.Fatalf("marshal task attributes: %v", err)
	}

	productRepo := &cashRegisterProductRepo{
		item: &domain.Product{
			ID:         productID,
			Attributes: domain.JSONB(`{"existing":"keep"}`),
		},
	}
	service := &TaskManagement{
		taskTypes: &cashRegisterTaskTypeRepo{
			taskType: cashRegisterTaskTypeForTest(),
		},
		clientEquipment: &cashRegisterClientEquipmentRepo{},
		equipment:       &cashRegisterEquipmentRepo{},
		equipmentTypes:  &cashRegisterEquipmentTypeRepo{equipmentType: cashRegisterEquipmentTypeForTest()},
		products:        productRepo,
	}
	task := &domain.Task{
		TaskTypeID: &taskTypeID,
		Attributes: domain.JSONB(taskAttributes),
		Products: []domain.TaskProductItem{
			{ProductID: &productID},
		},
	}

	if err := service.syncCashRegisterRequisites(context.Background(), task); err != nil {
		t.Fatalf("syncCashRegisterRequisites() error = %v", err)
	}
	if productRepo.updated == nil {
		t.Fatal("product repository Update was not called")
	}
	attributes := decodeAttributes(productRepo.updated.Attributes)
	if attributes["existing"] != "keep" {
		t.Fatalf("existing product attribute lost: %#v", attributes)
	}
	if attributes["registratsionnyy_nomer"] != "1234567890123" {
		t.Fatalf("registration number = %#v", attributes["registratsionnyy_nomer"])
	}
	if attributes["zavodskoy_nomer_fn"] != "9876543210987" {
		t.Fatalf("FN serial = %#v", attributes["zavodskoy_nomer_fn"])
	}
}
