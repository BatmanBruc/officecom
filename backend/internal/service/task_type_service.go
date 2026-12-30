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
var taskTypeFieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var taskTypeFieldTypes = map[string]struct{}{
	"text":                {},
	"select":              {},
	"bool":                {},
	"number":              {},
	"date":                {},
	"cash_register_model": {},
	"phone":               {},
}

// UpdateTaskTypeMetaInput — изменение названия и параметров типа задачи.
type UpdateTaskTypeMetaInput struct {
	Code        string
	Name        string
	Description string
	IsActive    bool
}

// CreateTaskTypeFieldInput — создание кастомного поля типа задачи.
type CreateTaskTypeFieldInput struct {
	FieldKey  string
	Label     string
	DataType  string
	Required  bool
	SortOrder int
	Options   []CreateTaskTypeFieldOptionInput
}

// CreateTaskTypeFieldOptionInput — вариант выбора для поля задачи.
type CreateTaskTypeFieldOptionInput struct {
	Value     string
	Label     string
	SortOrder int
}

// TaskTypeManagement — управление шаблонами задач.
type TaskTypeManagement struct {
	types     repository.TaskTypeRepository
	services  repository.ServiceRepository
	equipment repository.EquipmentTypeRepository
	products  repository.ProductRepository
}

// WithProducts подключает репозиторий товаров.
func (s *TaskTypeManagement) WithProducts(products repository.ProductRepository) *TaskTypeManagement {
	s.products = products
	return s
}

// NewTaskTypeService создаёт сервис типов задач.
func NewTaskTypeService(
	types repository.TaskTypeRepository,
	services repository.ServiceRepository,
	equipment repository.EquipmentTypeRepository,
) *TaskTypeManagement {
	return &TaskTypeManagement{types: types, services: services, equipment: equipment}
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

// UpdateMeta изменяет только реквизиты типа задачи, не затрагивая его шаблон.
func (s *TaskTypeManagement) UpdateMeta(
	ctx context.Context,
	role domain.Role,
	id uuid.UUID,
	input UpdateTaskTypeMetaInput,
) (*domain.TaskType, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	existing, err := s.types.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	code := strings.ToLower(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if !taskTypeCodePattern.MatchString(code) {
		return nil, invalid("код типа задачи должен содержать латиницу, цифры и _")
	}
	if name == "" || len(name) > 200 {
		return nil, invalid("название типа задачи обязательно")
	}
	existing.Code = code
	existing.Name = name
	existing.Description = description
	existing.IsActive = input.IsActive
	if err := s.types.UpdateMeta(ctx, existing); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindByID(ctx, id)
}

// AttachEquipmentInput — добавление требования к оборудованию в тип задачи.
type AttachEquipmentInput struct {
	EquipmentTypeID uint64
	MinQuantity     int
	MaxQuantity     int
}

// AttachEquipment прикрепляет требование к оборудованию к типу задачи.
func (s *TaskTypeManagement) AttachEquipment(
	ctx context.Context,
	role domain.Role,
	taskTypeID uuid.UUID,
	input AttachEquipmentInput,
) (*domain.TaskTypeEquipment, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять оборудование типа задачи может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.EquipmentTypeID == 0 {
		return nil, invalid("выберите тип оборудования")
	}
	for _, existing := range taskType.Equipment {
		if existing.EquipmentTypeID == input.EquipmentTypeID {
			return nil, invalid("тип оборудования уже привязан к типу задачи")
		}
	}
	equipmentType, err := s.equipment.FindTypeByID(ctx, input.EquipmentTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.MinQuantity < 0 || input.MaxQuantity < 1 || input.MinQuantity > input.MaxQuantity {
		return nil, invalid("некорректное количество оборудования")
	}
	maxSort := -10
	for _, existing := range taskType.Equipment {
		if existing.SortOrder > maxSort {
			maxSort = existing.SortOrder
		}
	}
	item := &domain.TaskTypeEquipment{
		ID:              uuid.New(),
		TaskTypeID:      taskTypeID,
		EquipmentTypeID: input.EquipmentTypeID,
		MinQuantity:     input.MinQuantity,
		MaxQuantity:     input.MaxQuantity,
		SortOrder:       maxSort + 10,
	}
	if err := s.types.CreateEquipment(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	item.EquipmentType = equipmentType
	return item, nil
}

// DetachEquipment убирает требование к оборудованию из типа задачи.
func (s *TaskTypeManagement) DetachEquipment(
	ctx context.Context,
	role domain.Role,
	taskTypeID, equipmentID uuid.UUID,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: изменять оборудование типа задачи может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	for _, existing := range taskType.Equipment {
		if existing.ID == equipmentID {
			if err := s.types.DeleteEquipment(ctx, equipmentID); err != nil {
				return mapRepositoryError(err)
			}
			return nil
		}
	}
	return ErrNotFound
}

// AttachProduct добавляет конкретный товар в список товаров типа задачи.
func (s *TaskTypeManagement) AttachProduct(
	ctx context.Context,
	role domain.Role,
	taskTypeID uuid.UUID,
	productID uuid.UUID,
) (*domain.TaskTypeProduct, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if s.products == nil {
		return nil, fmt.Errorf("product repository is not configured")
	}
	product, err := s.products.FindByID(ctx, productID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if product.ProductTypeID == nil {
		return nil, invalid("у товара не указан тип")
	}
	sortOrder := 0
	for _, existing := range taskType.Products {
		if existing.ProductID != nil && *existing.ProductID == product.ID {
			return nil, conflict("товар уже добавлен в тип задачи")
		}
		if existing.SortOrder >= sortOrder {
			sortOrder = existing.SortOrder + 1
		}
	}
	item := &domain.TaskTypeProduct{
		TaskTypeID:    taskType.ID,
		ProductTypeID: *product.ProductTypeID,
		ProductID:     &product.ID,
		Product:       product,
		Quantity:      1,
		SortOrder:     sortOrder,
	}
	if err := s.types.CreateProduct(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// DetachProduct убирает конкретный товар из списка товаров типа задачи.
func (s *TaskTypeManagement) DetachProduct(
	ctx context.Context,
	role domain.Role,
	taskTypeID, taskTypeProductID uuid.UUID,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	for _, item := range taskType.Products {
		if item.ID == taskTypeProductID && item.ProductID != nil {
			return mapRepositoryError(s.types.DeleteProduct(ctx, item.ID))
		}
	}
	return ErrNotFound
}

var protectedTaskTypeCodes = map[string]struct{}{
	"cartridge_work":             {},
	"ordinary":                   {},
	"cash_register_registration": {},
}

// Delete удаляет тип задачи, если он не системный и по нему ещё нет задач.
func (s *TaskTypeManagement) Delete(
	ctx context.Context,
	role domain.Role,
	id uuid.UUID,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: удалять типы задач может менеджер или администратор", ErrForbidden)
	}
	existing, err := s.types.FindByID(ctx, id)
	if err != nil {
		return mapRepositoryError(err)
	}
	if _, protected := protectedTaskTypeCodes[existing.Code]; protected {
		return conflict("системный тип задачи нельзя удалить")
	}
	count, err := s.types.CountTasks(ctx, id)
	if err != nil {
		return mapRepositoryError(err)
	}
	if count > 0 {
		return conflict("нельзя удалить тип задачи: по нему есть задачи")
	}
	if err := s.types.Delete(ctx, id); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

// AttachService прикрепляет услугу к типу задачи как вариант выбора.
// Если группа не указана, услуга попадает в первую группу типа задачи;
// при отсутствии групп создаётся группа «Услуги».
func (s *TaskTypeManagement) AttachService(
	ctx context.Context,
	role domain.Role,
	taskTypeID, serviceID uuid.UUID,
	groupID *uuid.UUID,
) (*domain.TaskTypeService, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять услуги типа задачи может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	service, err := s.services.FindByID(ctx, serviceID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !service.IsActive {
		return nil, invalid("услуга %q недоступна", service.Name)
	}
	for _, existing := range taskType.Services {
		if existing.ServiceID == serviceID {
			return nil, invalid("услуга %q уже привязана к типу задачи", service.Name)
		}
	}

	var group *domain.TaskTypeServiceGroup
	if groupID != nil {
		for index := range taskType.ServiceGroups {
			if taskType.ServiceGroups[index].ID == *groupID {
				group = &taskType.ServiceGroups[index]
				break
			}
		}
		if group == nil {
			return nil, invalid("группа услуг не найдена")
		}
	} else if len(taskType.ServiceGroups) > 0 {
		group = &taskType.ServiceGroups[0]
	} else {
		group = &domain.TaskTypeServiceGroup{
			ID:         uuid.New(),
			TaskTypeID: taskTypeID,
			Code:       "services",
			Name:       "Услуги",
			MinSelect:  0,
			MaxSelect:  100,
			SortOrder:  0,
		}
		if err := s.types.CreateServiceGroup(ctx, group); err != nil {
			return nil, mapRepositoryError(err)
		}
	}

	maxSort := -10
	for _, existing := range taskType.Services {
		if existing.SortOrder > maxSort {
			maxSort = existing.SortOrder
		}
	}
	item := &domain.TaskTypeService{
		ID:         uuid.New(),
		TaskTypeID: taskTypeID,
		GroupID:    &group.ID,
		ServiceID:  serviceID,
		Quantity:   1,
		SortOrder:  maxSort + 10,
	}
	if err := s.types.CreateService(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	item.Service = service
	return item, nil
}

// DetachService убирает вариант услуги из типа задачи.
func (s *TaskTypeManagement) DetachService(
	ctx context.Context,
	role domain.Role,
	taskTypeID, taskTypeServiceID uuid.UUID,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: изменять услуги типа задачи может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	var target *domain.TaskTypeService
	for index := range taskType.Services {
		if taskType.Services[index].ID == taskTypeServiceID {
			target = &taskType.Services[index]
			break
		}
	}
	if target == nil {
		return ErrNotFound
	}
	if err := s.types.DeleteService(ctx, taskTypeServiceID); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

// CreateField добавляет кастомное поле в тип задачи.
func (s *TaskTypeManagement) CreateField(
	ctx context.Context,
	role domain.Role,
	taskTypeID uuid.UUID,
	input CreateTaskTypeFieldInput,
) (*domain.TaskTypeField, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	fieldKey := strings.ToLower(strings.TrimSpace(input.FieldKey))
	label := strings.TrimSpace(input.Label)
	dataType := strings.ToLower(strings.TrimSpace(input.DataType))
	if !taskTypeFieldKeyPattern.MatchString(fieldKey) {
		return nil, invalid("ключ поля должен содержать латиницу, цифры и _")
	}
	if label == "" || len(label) > 200 {
		return nil, invalid("название поля обязательно")
	}
	if _, ok := taskTypeFieldTypes[dataType]; !ok {
		return nil, invalid("неподдерживаемый тип поля %q", dataType)
	}
	for _, field := range taskType.Fields {
		if field.FieldKey == fieldKey {
			return nil, invalid("поле с ключом %q уже есть", fieldKey)
		}
	}
	field := &domain.TaskTypeField{
		ID:         uuid.New(),
		TaskTypeID: taskTypeID,
		FieldKey:   fieldKey,
		Label:      label,
		DataType:   dataType,
		Required:   input.Required,
		SortOrder:  input.SortOrder,
		IsActive:   true,
	}
	if dataType == "select" {
		seen := make(map[string]struct{}, len(input.Options))
		for _, optionInput := range input.Options {
			optionLabel := strings.TrimSpace(optionInput.Label)
			if optionLabel == "" {
				optionLabel = strings.TrimSpace(optionInput.Value)
			}
			if optionLabel == "" {
				return nil, invalid("вариант выбора не может быть пустым")
			}
			value := strings.TrimSpace(optionInput.Value)
			if value == "" {
				value = optionLabel
			}
			if _, exists := seen[value]; exists {
				return nil, invalid("вариант %q указан дважды", optionLabel)
			}
			seen[value] = struct{}{}
			field.Options = append(field.Options, domain.TaskTypeFieldOption{
				ID:        uuid.New(),
				FieldID:   field.ID,
				Value:     value,
				Label:     optionLabel,
				SortOrder: optionInput.SortOrder,
				IsActive:  true,
			})
		}
		if len(field.Options) == 0 {
			return nil, invalid("для поля выбора добавьте варианты")
		}
	}
	if err := s.types.CreateField(ctx, field); err != nil {
		return nil, mapRepositoryError(err)
	}
	return field, nil
}

// SetFieldActive включает или отключает кастомное поле.
func (s *TaskTypeManagement) SetFieldActive(
	ctx context.Context,
	role domain.Role,
	taskTypeID, fieldID uuid.UUID,
	active bool,
) error {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	if err := s.types.SetFieldActive(ctx, taskTypeID, fieldID, active); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

// CreateFieldOption добавляет вариант выбора в существующее поле.
func (s *TaskTypeManagement) CreateFieldOption(
	ctx context.Context,
	role domain.Role,
	taskTypeID, fieldID uuid.UUID,
	input CreateTaskTypeFieldOptionInput,
) (*domain.TaskTypeFieldOption, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять типы задач может менеджер или администратор", ErrForbidden)
	}
	taskType, err := s.types.FindByID(ctx, taskTypeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	var field *domain.TaskTypeField
	for index := range taskType.Fields {
		if taskType.Fields[index].ID == fieldID {
			field = &taskType.Fields[index]
			break
		}
	}
	if field == nil {
		return nil, ErrNotFound
	}
	if field.DataType != "select" {
		return nil, invalid("варианты можно добавлять только к полю выбора")
	}
	label := strings.TrimSpace(input.Label)
	if label == "" {
		label = strings.TrimSpace(input.Value)
	}
	if label == "" {
		return nil, invalid("вариант выбора не может быть пустым")
	}
	value := strings.TrimSpace(input.Value)
	if value == "" {
		value = label
	}
	for _, option := range field.Options {
		if option.Value == value {
			return nil, invalid("вариант %q уже есть", label)
		}
	}
	option := &domain.TaskTypeFieldOption{
		ID:        uuid.New(),
		FieldID:   fieldID,
		Value:     value,
		Label:     label,
		SortOrder: input.SortOrder,
		IsActive:  true,
	}
	if err := s.types.CreateOption(ctx, option); err != nil {
		return nil, mapRepositoryError(err)
	}
	return option, nil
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
	specificProductsSeen := make(map[uuid.UUID]struct{}, len(input.Products))
	for index := range input.Products {
		item := &input.Products[index]
		if item.ID == uuid.Nil {
			item.ID = uuid.New()
		}
		item.TaskTypeID = input.ID
		if item.Quantity < 1 {
			return invalid("количество товара должно быть больше нуля")
		}
		if item.ProductID != nil {
			if _, exists := specificProductsSeen[*item.ProductID]; exists {
				return invalid("товар указан дважды")
			}
			specificProductsSeen[*item.ProductID] = struct{}{}
			if s.products == nil {
				return fmt.Errorf("product repository is not configured")
			}
			product, err := s.products.FindByID(ctx, *item.ProductID)
			if err != nil {
				return mapRepositoryError(err)
			}
			if product.ProductTypeID == nil {
				return invalid("у товара не указан тип")
			}
			item.ProductTypeID = *product.ProductTypeID
			item.Product = product
			continue
		}
		if _, exists := productSeen[item.ProductTypeID]; exists {
			return invalid("группа товаров указана дважды")
		}
		productSeen[item.ProductTypeID] = struct{}{}
		if _, err := s.equipment.FindTypeByID(ctx, item.ProductTypeID); err != nil {
			return mapRepositoryError(err)
		}
	}
	return nil
}
