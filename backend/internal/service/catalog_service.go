package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// CatalogService — управление каталогом услуг.
type CatalogService struct {
	services  repository.ServiceRepository
	taskTypes repository.TaskTypeRepository
}

// NewCatalogService создаёт сервис каталога.
func NewCatalogService(services repository.ServiceRepository) *CatalogService {
	return &CatalogService{services: services}
}

// WithTaskTypes подключает типы задач, чтобы новые услуги попадали в «Общую»
// задачу.
func (s *CatalogService) WithTaskTypes(taskTypes repository.TaskTypeRepository) *CatalogService {
	s.taskTypes = taskTypes
	return s
}

// ListServicesInput — параметры списка услуг.
type ListServicesInput struct {
	ActorRole       domain.Role
	IncludeInactive bool
	Search          string
	Page            repository.Page
}

// CreateServiceInput — создание услуги.
type CreateServiceInput struct {
	ActorRole domain.Role

	Slug            string
	Name            string
	Description     string
	TechnicalDocURL string
	ExternalID      string
	BasePrice       float64
	WithoutPrice    bool
	Currency        string
	EquipmentTypeID *uint64
	Options         domain.ServiceOptions
	IsActive        *bool
	SortOrder       int
}

// UpdateServiceInput — частичное изменение услуги.
type UpdateServiceInput struct {
	ActorRole domain.Role
	ServiceID uuid.UUID

	Slug            *string
	Name            *string
	Description     *string
	TechnicalDocURL *string
	ExternalID      *string
	BasePrice       *float64
	WithoutPrice    *bool
	Currency        *string
	EquipmentTypeID *uint64
	Options         *domain.ServiceOptions
	IsActive        *bool
	SortOrder       *int
}

// ListServices возвращает каталог. Клиенты и инженеры видят только активные
// услуги; менеджер и администратор могут запросить и неактивные.
func (s *CatalogService) ListServices(
	ctx context.Context,
	input ListServicesInput,
) ([]domain.Service, int64, error) {
	if !input.ActorRole.Valid() {
		return nil, 0, fmt.Errorf("%w: неизвестная роль", ErrForbidden)
	}

	filter := repository.ServiceFilter{
		Search: input.Search,
		Page:   input.Page,
	}
	if input.ActorRole == domain.RoleManager || input.ActorRole == domain.RoleAdmin {
		if !input.IncludeInactive {
			active := true
			filter.IsActive = &active
		}
	} else {
		active := true
		filter.IsActive = &active
	}

	services, total, err := s.services.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return services, total, nil
}

// GetService возвращает услугу; неактивную видят только менеджер и админ.
func (s *CatalogService) GetService(
	ctx context.Context,
	role domain.Role,
	serviceID uuid.UUID,
) (*domain.Service, error) {
	service, err := s.services.FindByID(ctx, serviceID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if !service.IsActive && role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, ErrNotFound
	}
	return service, nil
}

// CreateService создаёт услугу.
func (s *CatalogService) CreateService(
	ctx context.Context,
	input CreateServiceInput,
) (*domain.Service, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: создавать услуги может менеджер или администратор", ErrForbidden)
	}

	slug, err := normalizeSlug(input.Slug)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 200 {
		return nil, invalid("название услуги обязательно и не должно превышать 200 символов")
	}
	if input.BasePrice < 0 {
		return nil, invalid("цена услуги не может быть отрицательной")
	}
	if input.WithoutPrice {
		input.BasePrice = 0
	}
	currency, err := normalizeCurrency(input.Currency)
	if err != nil {
		return nil, err
	}
	if err := input.Options.Validate(); err != nil {
		return nil, invalid("опции услуги: %s", err)
	}
	externalID := strings.TrimSpace(input.ExternalID)
	if len(externalID) > 200 {
		return nil, invalid("внешний ID услуги слишком длинный")
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	service := &domain.Service{
		ID:              uuid.New(),
		Slug:            slug,
		Name:            name,
		Description:     strings.TrimSpace(input.Description),
		TechnicalDocURL: strings.TrimSpace(input.TechnicalDocURL),
		ExternalID:      externalID,
		BasePrice:       input.BasePrice,
		WithoutPrice:    input.WithoutPrice,
		Currency:        currency,
		EquipmentTypeID: input.EquipmentTypeID,
		Options:         input.Options,
		IsActive:        isActive,
		SortOrder:       input.SortOrder,
	}

	if err := s.services.Create(ctx, service); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, conflict("услуга с таким slug уже существует")
		}
		return nil, mapRepositoryError(err)
	}

	created, err := s.services.FindByID(ctx, service.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.syncOrdinaryTaskService(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

// UpdateService изменяет услугу и/или её опции.
func (s *CatalogService) UpdateService(
	ctx context.Context,
	input UpdateServiceInput,
) (*domain.Service, error) {
	if input.ActorRole != domain.RoleManager && input.ActorRole != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять услуги может менеджер или администратор", ErrForbidden)
	}

	if input.Slug == nil && input.Name == nil && input.Description == nil &&
		input.TechnicalDocURL == nil && input.ExternalID == nil &&
		input.BasePrice == nil && input.Currency == nil &&
		input.WithoutPrice == nil && input.EquipmentTypeID == nil && input.Options == nil &&
		input.IsActive == nil && input.SortOrder == nil {
		return nil, invalid("нет полей для изменения")
	}

	service, err := s.services.FindByID(ctx, input.ServiceID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	if input.Slug != nil {
		slug, err := normalizeSlug(*input.Slug)
		if err != nil {
			return nil, err
		}
		service.Slug = slug
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" || len(name) > 200 {
			return nil, invalid("название услуги обязательно и не должно превышать 200 символов")
		}
		service.Name = name
	}
	if input.Description != nil {
		service.Description = strings.TrimSpace(*input.Description)
	}
	if input.TechnicalDocURL != nil {
		service.TechnicalDocURL = strings.TrimSpace(*input.TechnicalDocURL)
	}
	if input.ExternalID != nil {
		externalID := strings.TrimSpace(*input.ExternalID)
		if len(externalID) > 200 {
			return nil, invalid("внешний ID услуги слишком длинный")
		}
		service.ExternalID = externalID
	}
	if input.BasePrice != nil {
		if *input.BasePrice < 0 {
			return nil, invalid("цена услуги не может быть отрицательной")
		}
		service.BasePrice = *input.BasePrice
	}
	if input.WithoutPrice != nil {
		service.WithoutPrice = *input.WithoutPrice
		if service.WithoutPrice {
			service.BasePrice = 0
		}
	}
	if input.EquipmentTypeID != nil {
		service.EquipmentTypeID = input.EquipmentTypeID
	}
	if input.Currency != nil {
		currency, err := normalizeCurrency(*input.Currency)
		if err != nil {
			return nil, err
		}
		service.Currency = currency
	}
	if input.Options != nil {
		if err := input.Options.Validate(); err != nil {
			return nil, invalid("опции услуги: %s", err)
		}
		service.Options = *input.Options
	}
	if input.IsActive != nil {
		service.IsActive = *input.IsActive
	}
	if input.SortOrder != nil {
		service.SortOrder = *input.SortOrder
	}

	if err := s.services.Update(ctx, service); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, conflict("услуга с таким slug уже существует")
		}
		return nil, mapRepositoryError(err)
	}

	updated, err := s.services.FindByID(ctx, service.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.syncOrdinaryTaskService(ctx, updated); err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *CatalogService) syncOrdinaryTaskService(
	ctx context.Context,
	service *domain.Service,
) error {
	if s.taskTypes == nil || !service.IsActive {
		return nil
	}
	taskTypes, err := s.taskTypes.List(ctx, false)
	if err != nil {
		return mapRepositoryError(err)
	}
	for _, taskType := range taskTypes {
		if taskType.Code != "ordinary" {
			continue
		}
		var group *domain.TaskTypeServiceGroup
		for index := range taskType.ServiceGroups {
			if taskType.ServiceGroups[index].Code == "services" {
				group = &taskType.ServiceGroups[index]
				break
			}
		}
		if group == nil {
			return nil
		}
		for _, existing := range taskType.Services {
			if existing.ServiceID == service.ID {
				return nil
			}
		}
		maxSort := -10
		for _, existing := range taskType.Services {
			if existing.GroupID != nil && *existing.GroupID == group.ID && existing.SortOrder > maxSort {
				maxSort = existing.SortOrder
			}
		}
		if err := s.taskTypes.CreateService(ctx, &domain.TaskTypeService{
			ID:         uuid.New(),
			TaskTypeID: taskType.ID,
			GroupID:    &group.ID,
			ServiceID:  service.ID,
			Quantity:   1,
			SortOrder:  maxSort + 10,
		}); err != nil {
			return mapRepositoryError(err)
		}
		return nil
	}
	return nil
}

func normalizeSlug(raw string) (string, error) {
	slug := strings.ToLower(strings.TrimSpace(raw))
	if slug == "" || len(slug) > 80 || !slugPattern.MatchString(slug) {
		return "", invalid("slug обязателен: строчные латинские буквы, цифры и дефис")
	}
	return slug, nil
}

func normalizeCurrency(raw string) (string, error) {
	currency := strings.ToUpper(strings.TrimSpace(raw))
	if currency == "" {
		return "RUB", nil
	}
	if len(currency) != 3 {
		return "", invalid("валюта должна быть трёхбуквенным кодом")
	}
	for _, char := range currency {
		if char < 'A' || char > 'Z' {
			return "", invalid("валюта должна быть трёхбуквенным кодом")
		}
	}
	return currency, nil
}
