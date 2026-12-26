package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

type completionTaskTypesRepo struct {
	repository.TaskTypeRepository
	taskType *domain.TaskType
}

func (r *completionTaskTypesRepo) FindByID(
	context.Context,
	uuid.UUID,
) (*domain.TaskType, error) {
	return r.taskType, nil
}

func TestScanCompletionTextIncludesProductNames(t *testing.T) {
	tonerTypeID := uint64(96)
	bladeTypeID := uint64(100)
	service := &TaskManagement{
		taskTypes: &completionTaskTypesRepo{
			taskType: &domain.TaskType{
				Products: []domain.TaskTypeProduct{
					{ProductTypeID: tonerTypeID, ProductType: &domain.EquipmentType{Code: "toner"}},
					{ProductTypeID: bladeTypeID, ProductType: &domain.EquipmentType{Code: "blade"}},
				},
			},
		},
	}
	task := &domain.Task{
		TaskTypeID: uuidPtr(uuid.New()),
		Services: []domain.TaskServiceItem{
			{ServiceName: "Заправка картриджа"},
		},
		Products: []domain.TaskProductItem{
			{
				ProductTypeID: &bladeTypeID,
				ProductName:   "Ракель Samsung ML-1210 (HI-Black )",
			},
			{
				ProductTypeID: &tonerTypeID,
				ProductName:   "Тонер Brother Universal (TN-2075/2080/2090/2175/2235 1кг B&W",
			},
		},
	}

	got := service.scanCompletionText(context.Background(), task)
	want := "Установка: Ракель Samsung ML-1210 (HI-Black ), " +
		"Заправка: Тонер Brother Universal (TN-2075/2080/2090/2175/2235 1кг B&W"
	if got != want {
		t.Fatalf("completion text = %q, want %q", got, want)
	}
}

func uuidPtr(value uuid.UUID) *uuid.UUID {
	return &value
}
