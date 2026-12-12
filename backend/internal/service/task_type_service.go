package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

var taskTypeCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ProductTypeManagement — чтение групп товаров.
type ProductTypeManagement struct {
	types repository.ProductTypeRepository
}

// NewProductTypeService создаёт сервис групп товаров.
func NewProductTypeService(types repository.ProductTypeRepository) *ProductTypeManagement {
	return &ProductTypeManagement{types: types}
}

// List возвращает группы товаров.
func (s *ProductTypeManagement) List(ctx context.Context) ([]domain.ProductType, error) {
	items, err := s.types.List(ctx)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

// TaskTypeManagement — управление шаблонами задач.
type TaskTypeManagement struct {
	types        repository.TaskTypeRepository
	services     repository.ServiceRepository
	equipment    repository.EquipmentTypeRepository
	productTypes repository.ProductTypeRepository
}

// NewTaskTypeService создаёт сервис типов задач.
func NewTaskTypeService(
	types repository.TaskTypeRepository,
	services repository.ServiceRepository,
	equipment repository.EquipmentTypeRepository,
	productTypes repository.ProductTypeRepository,
) *TaskTypeManagement {
	return &TaskTypeManagement{
		types: types, services: services, equipment: equipment, productTypes: productTypes,
	}
}

// List возвращает типы задач.
func (s *TaskTypeManagement) List(ctx context.Context, role domain.Role, includeInactive bool) ([]domain.TaskType, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin && includeInactive {
		return nil, fmt.Errorf("%w: неактивные типы доступны только менеджеру", ErrForbidden)
	}
	items, err := s.types.List(ctx, !includeInactive)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

// Get возвращает тип задачи.
func (s *TaskTypeManagement) Get(ctx context.Context, role domain.Role, id uuid.UUID) (*domain.TaskType, error) {
	item, err := s.types.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !item.IsActive && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, ErrNotFound
	}
	return item, nil
}

// Create создаёт тип задачи.
func (s *TaskTypeManagement) Create(
	ctx context.Context,
	role domain.Role,
	input domain.TaskType,
) (*domain.TaskType, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать типы задач может менеджер или администратор", ErrForbidden)
	}
	if err := s.prepare(ctx, &input); err != nil {
		return nil, err
	}
	if err := s.types.Create(ctx, &input); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindByID(ctx, input.ID)
}

// Update заменяет шаблон типа задачи.
func (s *TaskTypeManagement) Update(
	ctx context.Context,
	role domain.Role,
	id uuid.UUID,
	input domain.TaskType,
) (*domain.TaskType, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	existing, err := s.types.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	input.ID = existing.ID
	input.CreatedAt = existing.CreatedAt
	if err := s.prepare(ctx, &input); err != nil {
		return nil, err
	}
	if err := s.types.Update(ctx, &input); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindByID(ctx, id)
}

func (s *TaskTypeManagement) prepare(ctx context.Context, input *domain.TaskType) error {
	input.Code = strings.TrimSpace(strings.ToLower(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if !taskTypeCodePattern.MatchString(input.Code) {
		return invalid("код типа задачи должен содержать латиницу, цифры и _")
	}
	if input.Name == "" || len(input.Name) > 200 {
		return invalid("название типа задачи обязательно")
	}
	if input.ID == uuid.Nil {
		input.ID = uuid.New()
	}

	equipmentSeen := make(map[uint64]struct{}, len(input.Equipment))
	for index := range input.Equipment {
		item := &input.Equipment[index]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.TaskTypeID = input.ID
		if _, exists := equipmentSeen[item.EquipmentTypeID]; exists {
			return invalid("тип оборудования указан дважды")
		}
		equipmentSeen[item.EquipmentTypeID] = struct{}{}
		if _, err := s.equipment.FindTypeByID(ctx, item.EquipmentTypeID); err != nil {
			return mapRepositoryError(err)
		}
		if item.MinQuantity < 0 || item.MaxQuantity < 1 || item.MinQuantity > item.MaxQuantity {
			return invalid("некорректное количество оборудования")
		}
	}

	groupByCode := make(map[string]*domain.TaskTypeServiceGroup, len(input.ServiceGroups))
	for index := range input.ServiceGroups {
		item := &input.ServiceGroups[index]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.TaskTypeID = input.ID
		item.Code = strings.TrimSpace(strings.ToLower(item.Code))
		item.Name = strings.TrimSpace(item.Name)
		if item.Code == "" || item.Name == "" {
			return invalid("код и название группы услуг обязательны")
		}
		if _, exists := groupByCode[item.Code]; exists {
			return invalid("группа услуг %q указана дважды", item.Code)
		}
		if item.MinSelect < 0 || item.MaxSelect < 1 || item.MinSelect > item.MaxSelect {
			return invalid("некорректное количество выбора в группе %q", item.Name)
		}
		groupByCode[item.Code] = item
	}

	defaults := make(map[uuid.UUID]int)
	for index := range input.Services {
		item := &input.Services[index]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.TaskTypeID = input.ID
		if item.Quantity < 1 {
			return invalid("количество услуги должно быть больше нуля")
		}
		service, err := s.services.FindByID(ctx, item.ServiceID)
		if err != nil {
			return mapRepositoryError(err)
		}
		if !service.IsActive {
			return invalid("услуга %q недоступна", service.Name)
		}
		if item.GroupCode != "" {
			group, ok := groupByCode[item.GroupCode]
			if !ok {
				return invalid("группа услуг %q не найдена", item.GroupCode)
			}
			item.GroupID = &group.ID
		} else if item.GroupID != nil {
			found := false
			for _, group := range groupByCode {
				if group.ID == *item.GroupID {
					found = true
					break
				}
			}
			if !found {
				return invalid("группа услуги не принадлежит типу задачи")
			}
		}
		if item.IsDefault && item.GroupID != nil {
			defaults[*item.GroupID]++
			if defaults[*item.GroupID] > 1 {
				return invalid("в группе услуг может быть только одна услуга по умолчанию")
			}
		}
	}

	productSeen := make(map[uint64]struct{}, len(input.Products))
	for index := range input.Products {
		item := &input.Products[index]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.TaskTypeID = input.ID
		if item.Quantity < 1 {
			return invalid("количество товара должно быть больше нуля")
		}
		if _, exists := productSeen[item.ProductTypeID]; exists {
			return invalid("группа товаров указана дважды")
		}
		productSeen[item.ProductTypeID] = struct{}{}
		if _, err := s.productTypes.FindByID(ctx, item.ProductTypeID); err != nil {
			return mapRepositoryError(err)
		}
	}
	return nil
}
