package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

var equipmentFieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// CreateEquipmentTypeInput — создание типа оборудования.
type CreateEquipmentTypeInput struct {
	Code        string
	Name        string
	Description string
	ExternalID  string
}

// UpdateEquipmentTypeInput — изменение типа оборудования.
type UpdateEquipmentTypeInput struct {
	ID          uint64
	Name        string
	Description string
	ExternalID  string
}

// CreateEquipmentFieldInput — создание поля типа.
type CreateEquipmentFieldInput struct {
	TypeID           uint64
	FieldKey         string
	Label            string
	DataType         string
	Scope            string
	OptionsKind      string
	Required         bool
	AllowCustom      bool
	SortOrder        int
	DependsOnFieldID *uint64
}

// UpdateEquipmentFieldInput — изменение назначения или активности поля.
type UpdateEquipmentFieldInput struct {
	FieldID     uint64
	Scope       *string
	OptionsKind *string
	IsActive    *bool
}

// CreateEquipmentOptionInput — создание варианта поля.
type CreateEquipmentOptionInput struct {
	FieldID   uint64
	ParentID  *uint64
	Value     string
	Label     string
	SortOrder int
	Meta      domain.JSONB
}

// EquipmentInput — создание экземпляра.
type EquipmentInput struct {
	TypeID     uint64
	Name       string
	Barcode    string
	OwnerType  domain.EquipmentOwnerType
	SalePrice  float64
	Attributes map[string]any
}

// UpdateEquipmentInput — изменение экземпляра.
type UpdateEquipmentInput struct {
	TypeID     *uint64
	Name       *string
	Barcode    *string
	OwnerType  *domain.EquipmentOwnerType
	SalePrice  *float64
	Attributes *map[string]any
}

// CreateEquipmentExemplarInput — создание экземпляра оборудования.
type CreateEquipmentExemplarInput struct {
	TypeID     uint64
	Name       string
	Attributes map[string]any
}

// UpdateEquipmentExemplarInput — изменение экземпляра оборудования.
type UpdateEquipmentExemplarInput struct {
	ID         uint64
	TypeID     *uint64
	Name       *string
	Attributes *map[string]any
}

// EquipmentService — подсистема номенклатуры оборудования.
type EquipmentService struct {
	types           repository.EquipmentTypeRepository
	equipment       repository.EquipmentRepository
	exemplars       repository.EquipmentExemplarRepository
	clientEquipment repository.ClientEquipmentRepository
	dictionaries    repository.DictionaryRepository
}

// NewEquipmentService создаёт сервис оборудования.
func NewEquipmentService(
	types repository.EquipmentTypeRepository,
	equipment repository.EquipmentRepository,
) *EquipmentService {
	return &EquipmentService{types: types, equipment: equipment}
}

// WithClientEquipment подключает репозиторий клиентского оборудования, чтобы
// синхронизировать штрихкод привязки при изменении штрихкода оборудования.
func (s *EquipmentService) WithClientEquipment(
	clientEquipment repository.ClientEquipmentRepository,
) *EquipmentService {
	s.clientEquipment = clientEquipment
	return s
}

// WithDictionaries подключает справочники для полей типа.
func (s *EquipmentService) WithDictionaries(
	dictionaries repository.DictionaryRepository,
) *EquipmentService {
	s.dictionaries = dictionaries
	return s
}

// WithExemplars подключает репозиторий экземпляров оборудования.
func (s *EquipmentService) WithExemplars(
	exemplars repository.EquipmentExemplarRepository,
) *EquipmentService {
	s.exemplars = exemplars
	return s
}

// CreateType создаёт тип оборудования.
func (s *EquipmentService) CreateType(
	ctx context.Context,
	input CreateEquipmentTypeInput,
) (*domain.EquipmentType, error) {
	code := strings.ToLower(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	if code == "" || !regexp.MustCompile(`^[a-z0-9_-]+$`).MatchString(code) {
		return nil, invalid("код типа обязателен и может содержать латиницу, цифры, _ и -")
	}
	if name == "" {
		return nil, invalid("название типа обязательно")
	}
	externalID := strings.TrimSpace(input.ExternalID)
	if len(externalID) > 200 {
		return nil, invalid("внешний ID типа слишком длинный")
	}

	item := &domain.EquipmentType{
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		ExternalID:  externalID,
	}
	if err := s.types.CreateType(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindTypeByID(ctx, item.ID)
}

// UpdateType изменяет название, описание и внешний ID типа.
func (s *EquipmentService) UpdateType(
	ctx context.Context,
	input UpdateEquipmentTypeInput,
) (*domain.EquipmentType, error) {
	item, err := s.types.FindTypeByID(ctx, input.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, invalid("название типа обязательно")
	}
	item.Name = name
	item.Description = strings.TrimSpace(input.Description)
	item.ExternalID = strings.TrimSpace(input.ExternalID)
	if len(item.ExternalID) > 200 {
		return nil, invalid("внешний ID типа слишком длинный")
	}
	if err := s.types.UpdateType(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindTypeByID(ctx, item.ID)
}

// ListTypes возвращает типы оборудования вместе с полями и вариантами.
func (s *EquipmentService) ListTypes(ctx context.Context) ([]domain.EquipmentType, error) {
	types, err := s.types.ListTypes(ctx)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return types, nil
}

// GetType возвращает тип оборудования.
func (s *EquipmentService) GetType(ctx context.Context, id uint64) (*domain.EquipmentType, error) {
	item, err := s.types.FindTypeByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// CreateField создаёт поле типа. Изменение field_key/data_type запрещено.
func (s *EquipmentService) CreateField(
	ctx context.Context,
	input CreateEquipmentFieldInput,
) (*domain.EquipmentTypeField, error) {
	if _, err := s.types.FindTypeByID(ctx, input.TypeID); err != nil {
		return nil, mapRepositoryError(err)
	}

	fieldKey := strings.TrimSpace(input.FieldKey)
	label := strings.TrimSpace(input.Label)
	if !equipmentFieldKeyPattern.MatchString(fieldKey) {
		return nil, invalid("field_key должен начинаться с латинской буквы и содержать только a-z, 0-9 и _")
	}
	if label == "" {
		return nil, invalid("название поля обязательно")
	}
	dataType, err := normalizeEquipmentFieldDataType(input.DataType)
	if err != nil {
		return nil, err
	}
	scope, err := normalizeEquipmentFieldScope(input.Scope)
	if err != nil {
		return nil, err
	}
	optionsKind, err := s.normalizeOptionsKind(ctx, input.OptionsKind)
	if err != nil {
		return nil, err
	}
	if input.DependsOnFieldID != nil {
		parent, err := s.types.FindFieldByID(ctx, *input.DependsOnFieldID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if parent.TypeID != input.TypeID {
			return nil, invalid("зависимое поле должно принадлежать тому же типу")
		}
		if !equipmentFieldParentAllows(parent.Scope, scope) {
			return nil, invalid("зависимое поле должно быть доступно в той же области применения")
		}
	}

	field := &domain.EquipmentTypeField{
		TypeID:           input.TypeID,
		FieldKey:         fieldKey,
		Label:            label,
		DataType:         dataType,
		Scope:            scope,
		OptionsKind:      optionsKind,
		Required:         input.Required,
		AllowCustom:      input.AllowCustom,
		SortOrder:        input.SortOrder,
		IsActive:         true,
		DependsOnFieldID: input.DependsOnFieldID,
	}
	if err := s.types.CreateField(ctx, field); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindFieldByID(ctx, field.ID)
}

// UpdateField изменяет область применения, справочник или активность поля.
func (s *EquipmentService) UpdateField(
	ctx context.Context,
	input UpdateEquipmentFieldInput,
) (*domain.EquipmentTypeField, error) {
	field, err := s.types.FindFieldByID(ctx, input.FieldID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.Scope != nil {
		scope, err := normalizeEquipmentFieldScope(*input.Scope)
		if err != nil {
			return nil, err
		}
		if err := s.validateFieldScopeTransition(ctx, field, scope); err != nil {
			return nil, err
		}
		field.Scope = scope
	}
	if input.OptionsKind != nil {
		optionsKind, err := s.normalizeOptionsKind(ctx, *input.OptionsKind)
		if err != nil {
			return nil, err
		}
		field.OptionsKind = optionsKind
	}
	if input.IsActive != nil {
		field.IsActive = *input.IsActive
	}
	if !field.Scope.Valid() {
		field.Scope = domain.EquipmentFieldScopeBoth
	}
	if err := s.types.UpdateField(ctx, field); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindFieldByID(ctx, field.ID)
}

func (s *EquipmentService) DeleteField(ctx context.Context, fieldID uint64) error {
	if err := s.types.DeleteField(ctx, fieldID); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

func normalizeEquipmentFieldDataType(raw string) (string, error) {
	dataType := strings.ToLower(strings.TrimSpace(raw))
	switch dataType {
	case "text", "int", "number", "date", "bool":
		return dataType, nil
	default:
		return "", invalid("data_type должен быть text, int, number, date или bool")
	}
}

func (s *EquipmentService) normalizeOptionsKind(
	ctx context.Context,
	raw string,
) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" {
		return "", nil
	}
	if s.dictionaries == nil {
		return "", invalid("справочники не настроены")
	}
	if _, err := s.dictionaries.FindKindBySlug(ctx, slug); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", invalid("справочник %q не найден", slug)
		}
		return "", mapRepositoryError(err)
	}
	return slug, nil
}

func (s *EquipmentService) validateFieldScopeTransition(
	ctx context.Context,
	field *domain.EquipmentTypeField,
	scope domain.EquipmentFieldScope,
) error {
	if field.DependsOnFieldID != nil {
		parent, err := s.types.FindFieldByID(ctx, *field.DependsOnFieldID)
		if err != nil {
			return mapRepositoryError(err)
		}
		if !equipmentFieldParentAllows(parent.Scope, scope) {
			return invalid("нельзя изменить область: родительское поле недоступно в этой области")
		}
	}
	equipmentType, err := s.types.FindTypeByID(ctx, field.TypeID)
	if err != nil {
		return mapRepositoryError(err)
	}
	for _, child := range equipmentType.Fields {
		if child.DependsOnFieldID == nil || *child.DependsOnFieldID != field.ID {
			continue
		}
		if !equipmentFieldParentAllows(scope, child.Scope) {
			return invalid("нельзя изменить область: от поля зависит %q", child.Label)
		}
	}
	return nil
}

func normalizeEquipmentFieldScope(raw string) (domain.EquipmentFieldScope, error) {
	scope := domain.EquipmentFieldScope(strings.ToLower(strings.TrimSpace(raw)))
	if scope == "" {
		scope = domain.EquipmentFieldScopeBoth
	}
	if !scope.Valid() {
		return "", invalid("область применения поля должна быть equipment, product или both")
	}
	return scope, nil
}

func effectiveEquipmentFieldScope(scope domain.EquipmentFieldScope) domain.EquipmentFieldScope {
	if scope.Valid() {
		return scope
	}
	return domain.EquipmentFieldScopeBoth
}

func equipmentFieldParentAllows(
	parent domain.EquipmentFieldScope,
	child domain.EquipmentFieldScope,
) bool {
	return effectiveEquipmentFieldScope(parent).AppliesTo(effectiveEquipmentFieldScope(child))
}

// SetFieldActive мягко удаляет или восстанавливает поле.
func (s *EquipmentService) SetFieldActive(
	ctx context.Context,
	fieldID uint64,
	active bool,
) (*domain.EquipmentTypeField, error) {
	return s.UpdateField(ctx, UpdateEquipmentFieldInput{
		FieldID:  fieldID,
		IsActive: &active,
	})
}

// CreateOption добавляет вариант значения поля.
func (s *EquipmentService) CreateOption(
	ctx context.Context,
	input CreateEquipmentOptionInput,
) (*domain.EquipmentFieldOption, error) {
	field, err := s.types.FindFieldByID(ctx, input.FieldID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	value := strings.TrimSpace(input.Value)
	label := strings.TrimSpace(input.Label)
	if value == "" || label == "" {
		return nil, invalid("value и label варианта обязательны")
	}
	if input.ParentID != nil {
		parent, err := s.types.FindOptionByID(ctx, *input.ParentID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if parent.FieldID == field.ID {
			return nil, invalid("родительский вариант должен принадлежать другому полю")
		}
	}

	meta := input.Meta
	if len(meta) == 0 {
		meta = domain.JSONB([]byte(`{}`))
	}
	option := &domain.EquipmentFieldOption{
		FieldID:   input.FieldID,
		ParentID:  input.ParentID,
		Value:     value,
		Label:     label,
		SortOrder: input.SortOrder,
		IsActive:  true,
		Meta:      meta,
	}
	if err := s.types.CreateOption(ctx, option); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.types.FindOptionByID(ctx, option.ID)
}

// ListOptions возвращает варианты поля.
func (s *EquipmentService) ListOptions(
	ctx context.Context,
	fieldID uint64,
	activeOnly bool,
) ([]domain.EquipmentFieldOption, error) {
	if _, err := s.types.FindFieldByID(ctx, fieldID); err != nil {
		return nil, mapRepositoryError(err)
	}
	options, err := s.types.ListOptions(ctx, fieldID, activeOnly)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return options, nil
}

// CreateEquipment создаёт экземпляр оборудования.
func (s *EquipmentService) CreateEquipment(
	ctx context.Context,
	input EquipmentInput,
) (*domain.Equipment, error) {
	barcodeValue := strings.TrimSpace(input.Barcode)
	var barcode *string
	if barcodeValue != "" {
		barcode = &barcodeValue
	}
	name := strings.TrimSpace(input.Name)
	if len(name) > 200 {
		return nil, invalid("наименование оборудования слишком длинное")
	}
	if barcode != nil {
		existing, err := s.equipment.FindByBarcode(ctx, *barcode)
		if err == nil && existing != nil {
			return nil, invalid("оборудование со штрихкодом %q уже существует", *barcode)
		}
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, mapRepositoryError(err)
		}
	}
	attrs, err := s.validateAttributes(
		ctx, input.TypeID, input.Attributes, nil, domain.EquipmentFieldScopeEquipment,
	)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(attrs)
	if err != nil {
		return nil, err
	}

	item := &domain.Equipment{
		TypeID:     input.TypeID,
		Name:       name,
		Barcode:    barcode,
		OwnerType:  input.OwnerType,
		SalePrice:  input.SalePrice,
		Attributes: domain.JSONB(raw),
	}
	if item.SalePrice < 0 {
		return nil, invalid("цена продажи не может быть отрицательной")
	}
	if item.OwnerType == "" {
		item.OwnerType = domain.EquipmentOwnerCompany
	}
	if !item.OwnerType.Valid() {
		return nil, invalid("владелец оборудования должен быть client или company")
	}
	if err := s.equipment.Create(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if item.Name == "" {
		equipmentType, err := s.types.FindTypeByID(ctx, item.TypeID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		item.Name = fmt.Sprintf("%s#%d", equipmentType.Name, item.ID)
		if err := s.equipment.Update(ctx, item); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	return s.equipment.FindByID(ctx, item.ID)
}

// UpdateEquipment изменяет экземпляр.
//
// При смене типа значения перепроверяются. Несовместимые/неизвестные поля
// отклоняются, а не очищаются: это не даёт незаметно потерять данные клиента.
func (s *EquipmentService) UpdateEquipment(
	ctx context.Context,
	id uint64,
	input UpdateEquipmentInput,
) (*domain.Equipment, error) {
	item, err := s.equipment.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	typeID := item.TypeID
	if input.TypeID != nil {
		typeID = *input.TypeID
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if len(name) > 200 {
			return nil, invalid("наименование оборудования слишком длинное")
		}
		item.Name = name
	}
	if input.Barcode != nil {
		barcode := strings.TrimSpace(*input.Barcode)
		if barcode == "" {
			item.Barcode = nil
		} else {
			existing, err := s.equipment.FindByBarcode(ctx, barcode)
			if err == nil && existing != nil && existing.ID != id {
				return nil, invalid("оборудование со штрихкодом %q уже существует", barcode)
			}
			if err != nil && !errors.Is(err, repository.ErrNotFound) {
				return nil, mapRepositoryError(err)
			}
			item.Barcode = &barcode
		}
	}
	if input.OwnerType != nil {
		if !input.OwnerType.Valid() {
			return nil, invalid("владелец оборудования должен быть client или company")
		}
		item.OwnerType = *input.OwnerType
	}
	if input.SalePrice != nil {
		if *input.SalePrice < 0 {
			return nil, invalid("цена продажи не может быть отрицательной")
		}
		item.SalePrice = *input.SalePrice
	}
	if item.Name == "" {
		equipmentType, err := s.types.FindTypeByID(ctx, typeID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		item.Name = fmt.Sprintf("%s#%d", equipmentType.Name, item.ID)
	}

	existingAttrs := decodeAttributes(item.Attributes)
	attrs := existingAttrs
	if input.Attributes != nil {
		attrs = *input.Attributes
	}
	normalized, err := s.validateAttributes(
		ctx, typeID, attrs, existingAttrs, domain.EquipmentFieldScopeEquipment,
	)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	item.TypeID = typeID
	item.Attributes = domain.JSONB(raw)
	var linkedClientEquipment *domain.ClientEquipment
	if s.clientEquipment != nil && input.Barcode != nil &&
		item.OwnerType == domain.EquipmentOwnerClient {
		items, _, err := s.clientEquipment.List(ctx, repository.ClientEquipmentFilter{
			EquipmentID: &id,
			Page:        repository.Page{Limit: 100},
		})
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if len(items) > 1 {
			return nil, invalid("к оборудованию привязано несколько клиентских карточек")
		}
		if len(items) == 1 {
			if item.Barcode == nil || strings.TrimSpace(*item.Barcode) == "" {
				return nil, invalid("нельзя очистить штрихкод оборудования, привязанного к клиенту")
			}
			barcode := strings.TrimSpace(*item.Barcode)
			if items[0].Barcode != barcode {
				existing, err := s.clientEquipment.FindByBarcode(ctx, barcode)
				if err == nil && existing != nil && existing.ID != items[0].ID {
					return nil, invalid("штрихкод %q уже используется", barcode)
				}
				if err != nil && !errors.Is(err, repository.ErrNotFound) {
					return nil, mapRepositoryError(err)
				}
				items[0].Barcode = barcode
				linkedClientEquipment = &items[0]
			}
		}
	}
	if err := s.equipment.Update(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if linkedClientEquipment != nil {
		if err := s.clientEquipment.Update(ctx, linkedClientEquipment); err != nil {
			return nil, mapRepositoryError(err)
		}
	}
	return s.equipment.FindByID(ctx, item.ID)
}

// GetEquipment возвращает экземпляр.
func (s *EquipmentService) GetEquipment(ctx context.Context, id uint64) (*domain.Equipment, error) {
	item, err := s.equipment.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// ListEquipment возвращает экземпляры.
func (s *EquipmentService) ListEquipment(
	ctx context.Context,
	filter repository.EquipmentFilter,
) ([]domain.Equipment, int64, error) {
	items, total, err := s.equipment.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return items, total, nil
}

// ListEquipmentExemplars возвращает экземпляры для выбора в форме оборудования.
func (s *EquipmentService) ListEquipmentExemplars(
	ctx context.Context,
	filter repository.EquipmentExemplarFilter,
) ([]domain.EquipmentExemplar, error) {
	if s.exemplars == nil {
		return nil, fmt.Errorf("exemplar repository is not configured")
	}
	items, err := s.exemplars.List(ctx, filter)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

// CreateEquipmentExemplar сохраняет экземпляр с общими полями типа.
func (s *EquipmentService) CreateEquipmentExemplar(
	ctx context.Context,
	input CreateEquipmentExemplarInput,
) (*domain.EquipmentExemplar, error) {
	if s.exemplars == nil {
		return nil, fmt.Errorf("exemplar repository is not configured")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, invalid("укажите название экземпляра")
	}
	if len(name) > 200 {
		return nil, invalid("название экземпляра слишком длинное")
	}
	attrs, err := s.validateAttributes(
		ctx, input.TypeID, input.Attributes, nil, domain.EquipmentFieldScopeBoth,
	)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(attrs)
	if err != nil {
		return nil, err
	}
	item := &domain.EquipmentExemplar{
		TypeID:     input.TypeID,
		Name:       name,
		Attributes: domain.JSONB(raw),
	}
	if err := s.exemplars.Create(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// GetEquipmentExemplar возвращает экземпляр.
func (s *EquipmentService) GetEquipmentExemplar(
	ctx context.Context,
	id uint64,
) (*domain.EquipmentExemplar, error) {
	if s.exemplars == nil {
		return nil, fmt.Errorf("exemplar repository is not configured")
	}
	item, err := s.exemplars.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// UpdateEquipmentExemplar изменяет экземпляр.
func (s *EquipmentService) UpdateEquipmentExemplar(
	ctx context.Context,
	input UpdateEquipmentExemplarInput,
) (*domain.EquipmentExemplar, error) {
	if s.exemplars == nil {
		return nil, fmt.Errorf("exemplar repository is not configured")
	}
	item, err := s.exemplars.FindByID(ctx, input.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.TypeID != nil {
		item.TypeID = *input.TypeID
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, invalid("укажите название экземпляра")
		}
		if len(name) > 200 {
			return nil, invalid("название экземпляра слишком длинное")
		}
		item.Name = name
	}
	attrs := decodeAttributes(item.Attributes)
	if input.Attributes != nil {
		attrs = *input.Attributes
	}
	normalized, err := s.validateAttributes(
		ctx, item.TypeID, attrs, nil, domain.EquipmentFieldScopeBoth,
	)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	item.Attributes = domain.JSONB(raw)
	if err := s.exemplars.Update(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// DeleteEquipmentExemplar удаляет экземпляр.
func (s *EquipmentService) DeleteEquipmentExemplar(ctx context.Context, id uint64) error {
	if s.exemplars == nil {
		return fmt.Errorf("exemplar repository is not configured")
	}
	if _, err := s.exemplars.FindByID(ctx, id); err != nil {
		return mapRepositoryError(err)
	}
	if err := s.exemplars.Delete(ctx, id); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}

type fieldWithOptions struct {
	domain.EquipmentTypeField
}

func (s *EquipmentService) validateAttributes(
	ctx context.Context,
	typeID uint64,
	input map[string]any,
	existing map[string]any,
	scope domain.EquipmentFieldScope,
) (map[string]any, error) {
	return validateTypeAttributes(ctx, s.types, typeID, input, existing, scope)
}

func validateTypeAttributes(
	ctx context.Context,
	types repository.EquipmentTypeRepository,
	typeID uint64,
	input map[string]any,
	existing map[string]any,
	scope domain.EquipmentFieldScope,
) (map[string]any, error) {
	equipmentType, err := types.FindTypeByID(ctx, typeID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	allFields := make(map[string]domain.EquipmentTypeField)
	fields := make(map[string]domain.EquipmentTypeField)
	fieldsByID := make(map[uint64]domain.EquipmentTypeField)
	for _, field := range equipmentType.Fields {
		if !field.IsActive {
			continue
		}
		allFields[field.FieldKey] = field
		fieldsByID[field.ID] = field
		if effectiveEquipmentFieldScope(field.Scope).AppliesTo(scope) {
			fields[field.FieldKey] = field
		}
	}
	for key := range input {
		if _, ok := allFields[key]; !ok {
			return nil, invalid("поле %q отсутствует в активной схеме типа", key)
		}
	}

	for key, field := range fields {
		value, exists := input[key]
		if !exists || value == nil || strings.TrimSpace(fmt.Sprint(value)) == "" {
			continue
		}
		if field.DependsOnFieldID == nil {
			continue
		}
		parent, ok := fieldsByID[*field.DependsOnFieldID]
		if !ok {
			return nil, invalid("родительское поле для %q отключено или отсутствует", key)
		}
		if strings.TrimSpace(fmt.Sprint(input[parent.FieldKey])) == "" {
			return nil, invalid("сначала заполните поле %q", parent.Label)
		}
	}

	// Ручные значения сохраняются как есть и не добавляются автоматически
	// в справочник вариантов: добавление меняло бы каталог без явного решения
	// администратора и требовало бы отдельного label/meta.
	result := make(map[string]any, len(fields))
	for key, value := range existing {
		field, ok := allFields[key]
		if !ok || effectiveEquipmentFieldScope(field.Scope).AppliesTo(scope) {
			continue
		}
		result[key] = value
	}
	for key, field := range fields {
		raw, exists := input[key]
		if !exists || raw == nil {
			continue
		}
		normalized, err := normalizeFieldValue(field.DataType, raw)
		if err != nil {
			return nil, invalid("поле %q: %s", key, err)
		}
		if len(field.Options) > 0 {
			normalized, err = normalizeOptionValue(equipmentType, field, input, normalized)
			if err != nil {
				return nil, err
			}
		}
		result[key] = normalized
	}
	return result, nil
}

func normalizeOptionValue(
	equipmentType *domain.EquipmentType,
	field domain.EquipmentTypeField,
	allValues map[string]any,
	value any,
) (any, error) {
	text := fmt.Sprint(value)
	var matched *domain.EquipmentFieldOption
	for index := range field.Options {
		option := &field.Options[index]
		if !option.IsActive {
			continue
		}
		if option.Value == text || option.Label == text {
			matched = option
			break
		}
	}
	if matched == nil {
		if !field.AllowCustom {
			return nil, invalid("для поля %q недопустимое значение", field.FieldKey)
		}
		return value, nil
	}

	if matched.ParentID != nil {
		var parentField *domain.EquipmentTypeField
		var parentOption *domain.EquipmentFieldOption
		for index := range equipmentType.Fields {
			for optionIndex := range equipmentType.Fields[index].Options {
				if equipmentType.Fields[index].Options[optionIndex].ID == *matched.ParentID {
					parentField = &equipmentType.Fields[index]
					parentOption = &equipmentType.Fields[index].Options[optionIndex]
					break
				}
			}
			if parentField != nil {
				break
			}
		}
		if parentField == nil || parentOption == nil {
			return nil, invalid("родительское поле варианта не найдено")
		}
		parentValue := strings.TrimSpace(fmt.Sprint(allValues[parentField.FieldKey]))
		if !parentOption.IsActive ||
			(parentOption.Value != parentValue && parentOption.Label != parentValue) {
			return nil, invalid(
				"для поля %q вариант %q не соответствует родительскому значению",
				field.FieldKey,
				matched.Value,
			)
		}
	}

	return matched.Value, nil
}

func normalizeFieldValue(dataType string, value any) (any, error) {
	switch dataType {
	case "text":
		text, ok := value.(string)
		if !ok {
			return nil, invalid("ожидалась строка")
		}
		return text, nil
	case "int":
		number, err := numericValue(value)
		if err != nil || math.Trunc(number) != number {
			return nil, invalid("ожидалось целое число")
		}
		return int64(number), nil
	case "number":
		number, err := numericValue(value)
		if err != nil {
			return nil, invalid("ожидалось число")
		}
		return number, nil
	case "bool":
		if boolean, ok := value.(bool); ok {
			return boolean, nil
		}
		text, ok := value.(string)
		if !ok {
			return nil, invalid("ожидалось true или false")
		}
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "true", "1", "да":
			return true, nil
		case "false", "0", "нет":
			return false, nil
		default:
			return nil, invalid("ожидалось true или false")
		}
	case "date":
		text, ok := value.(string)
		if !ok {
			return nil, invalid("ожидалась дата")
		}
		for _, layout := range []string{"2006-01-02", time.RFC3339} {
			if parsed, err := time.Parse(layout, text); err == nil {
				return parsed.Format("2006-01-02"), nil
			}
		}
		return nil, invalid("дата должна быть в формате YYYY-MM-DD")
	default:
		return nil, invalid("неизвестный data_type")
	}
}

func numericValue(value any) (float64, error) {
	switch typed := value.(type) {
	case float64:
		return typed, nil
	case float32:
		return float64(typed), nil
	case int:
		return float64(typed), nil
	case int64:
		return float64(typed), nil
	case json.Number:
		return typed.Float64()
	case string:
		parsed, err := strconv.ParseFloat(strings.ReplaceAll(typed, ",", "."), 64)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("unsupported numeric type %T", value)
	}
}

func decodeAttributes(raw domain.JSONB) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	var attributes map[string]any
	if err := json.Unmarshal(raw, &attributes); err != nil || attributes == nil {
		return map[string]any{}
	}
	return attributes
}
