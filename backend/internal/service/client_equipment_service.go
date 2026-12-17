package service

import (
	"context"
	"errors"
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

// UpdateClientEquipmentInput — изменение привязки оборудования к клиенту.
type UpdateClientEquipmentInput struct {
	ClientID *uuid.UUID
}

// Update меняет клиента у существующей привязки.
func (s *ClientEquipmentService) Update(
	ctx context.Context,
	id uint64,
	input UpdateClientEquipmentInput,
) (*domain.ClientEquipment, error) {
	if input.ClientID == nil {
		return nil, invalid("выберите клиента")
	}
	client, err := s.users.FindByID(ctx, *input.ClientID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if client.Role != domain.RoleClient {
		return nil, invalid("пользователь не является клиентом")
	}
	item, err := s.items.FindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	item.ClientID = input.ClientID
	item.ClientName = ""
	item.ClientPhone = ""
	if err := s.items.Update(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	equipmentItem, err := s.equipment.FindByID(ctx, item.EquipmentID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	equipmentItem.OwnerType = domain.EquipmentOwnerClient
	if err := s.equipment.Update(ctx, equipmentItem); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.items.FindByID(ctx, id)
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
	existing, err := s.items.FindByBarcode(ctx, barcode)
	if err == nil && existing != nil {
		return nil, invalid("штрихкод %q уже используется", barcode)
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, mapRepositoryError(err)
	}
	clientName := strings.TrimSpace(input.ClientName)
	clientPhone := strings.TrimSpace(input.ClientPhone)
	if input.ClientID == nil {
		if clientName == "" || clientPhone == "" {
			return nil, invalid("для незарегистрированного клиента укажите имя и телефон")
		}
	}

	equipmentItem, err := s.equipment.FindByID(ctx, input.EquipmentID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	equipmentBarcode := ""
	if equipmentItem.Barcode != nil {
		equipmentBarcode = strings.TrimSpace(*equipmentItem.Barcode)
	}
	switch {
	case equipmentBarcode == "":
		// У клиентского картриджа должен быть один штрихкод: если у
		// оборудования его ещё нет, берём штрихкод привязки.
		equipmentBarcode = barcode
		equipmentItem.Barcode = &equipmentBarcode
	case equipmentBarcode != barcode:
		return nil, invalid(
			"штрихкод клиентского оборудования должен совпадать со штрихкодом оборудования %q",
			equipmentBarcode,
		)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = equipmentItem.Name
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
		Name:        name,
		Barcode:     barcode,
		EquipmentID: input.EquipmentID,
		ClientID:    input.ClientID,
		ClientName:  clientName,
		ClientPhone: clientPhone,
	}
	if err := s.items.Create(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	equipmentItem.OwnerType = domain.EquipmentOwnerClient
	if err := s.equipment.Update(ctx, equipmentItem); err != nil {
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
