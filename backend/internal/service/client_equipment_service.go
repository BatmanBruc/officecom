package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// CreateClientEquipmentInput — привязка оборудования к клиенту.
type CreateClientEquipmentInput struct {
	Name        string
	Barcode     string
	EquipmentID uint64
	ClientID    *uuid.UUID
	ClientName  string
	ClientPhone string
}

// ClientEquipmentService — оборудование клиентов.
type ClientEquipmentService struct {
	items     repository.ClientEquipmentRepository
	equipment repository.EquipmentRepository
	users     repository.UserRepository
}

// NewClientEquipmentService создаёт сервис оборудования клиентов.
func NewClientEquipmentService(
	items repository.ClientEquipmentRepository,
	equipment repository.EquipmentRepository,
	users repository.UserRepository,
) *ClientEquipmentService {
	return &ClientEquipmentService{items: items, equipment: equipment, users: users}
}

// Create привязывает оборудование к клиенту.
func (s *ClientEquipmentService) Create(
	ctx context.Context,
	input CreateClientEquipmentInput,
) (*domain.ClientEquipment, error) {
	barcode := strings.TrimSpace(input.Barcode)
	if barcode == "" {
		return nil, invalid("штрихкод обязателен")
	}
	if input.EquipmentID == 0 {
		return nil, invalid("выберите оборудование")
	}
	clientName := strings.TrimSpace(input.ClientName)
	clientPhone := strings.TrimSpace(input.ClientPhone)
	if input.ClientID == nil {
		if clientName == "" || clientPhone == "" {
			return nil, invalid("для незарегистрированного клиента укажите имя и телефон")
		}
	}

	if _, err := s.equipment.FindByID(ctx, input.EquipmentID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if input.ClientID != nil {
		client, err := s.users.FindByID(ctx, *input.ClientID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if client.Role != domain.RoleClient {
			return nil, invalid("пользователь не является клиентом")
		}
	}

	item := &domain.ClientEquipment{
		Name:        strings.TrimSpace(input.Name),
		Barcode:     barcode,
		EquipmentID: input.EquipmentID,
		ClientID:    input.ClientID,
		ClientName:  clientName,
		ClientPhone: clientPhone,
	}
	if err := s.items.Create(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.items.FindByID(ctx, item.ID)
}

// List возвращает привязки оборудования.
func (s *ClientEquipmentService) List(
	ctx context.Context,
	filter repository.ClientEquipmentFilter,
) ([]domain.ClientEquipment, int64, error) {
	items, total, err := s.items.List(ctx, filter)
	if err != nil {
		return nil, 0, mapRepositoryError(err)
	}
	return items, total, nil
}

// Get возвращает привязку по ID.
func (s *ClientEquipmentService) Get(
	ctx context.Context,
	id uint64,
) (*domain.ClientEquipment, error) {
	item, err := s.items.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return item, nil
}

// Delete удаляет привязку.
func (s *ClientEquipmentService) Delete(ctx context.Context, id uint64) error {
	if err := s.items.Delete(ctx, id); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}
