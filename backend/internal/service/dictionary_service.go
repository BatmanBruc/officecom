package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

var dictionarySlugPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// DictionaryService — управление видами справочников и их значениями.
type DictionaryService struct {
	dictionaries repository.DictionaryRepository
}

func NewDictionaryService(dictionaries repository.DictionaryRepository) *DictionaryService {
	return &DictionaryService{dictionaries: dictionaries}
}

type CreateDictionaryKindInput struct {
	Slug        string
	Name        string
	Description string
}

type UpdateDictionaryKindInput struct {
	ID          uint64
	Name        string
	Description string
	IsActive    *bool
}

type CreateDictionaryItemInput struct {
	KindID    uint64
	ParentID  *uint64
	Value     string
	Label     string
	SortOrder int
	IsActive  bool
}

type UpdateDictionaryItemInput struct {
	KindID      uint64
	ItemID      uint64
	ParentID    *uint64
	ParentIDSet bool
	Value       *string
	Label       *string
	SortOrder   *int
	IsActive    *bool
}

func (s *DictionaryService) ListKinds(ctx context.Context) ([]domain.DictionaryKind, error) {
	kinds, err := s.dictionaries.ListKinds(ctx)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return kinds, nil
}

func (s *DictionaryService) GetKind(
	ctx context.Context,
	id uint64,
) (*domain.DictionaryKind, error) {
	kind, err := s.dictionaries.FindKindByID(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return kind, nil
}

func (s *DictionaryService) CreateKind(
	ctx context.Context,
	input CreateDictionaryKindInput,
) (*domain.DictionaryKind, error) {
	slug := strings.ToLower(strings.TrimSpace(input.Slug))
	name := strings.TrimSpace(input.Name)
	if slug == "" || len(slug) > 80 || !dictionarySlugPattern.MatchString(slug) {
		return nil, invalid("slug справочника обязателен и может содержать латиницу, цифры и _")
	}
	if name == "" || len(name) > 200 {
		return nil, invalid("название справочника обязательно и не должно превышать 200 символов")
	}
	if _, err := s.dictionaries.FindKindBySlug(ctx, slug); err == nil {
		return nil, conflict("справочник с таким slug уже существует")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, mapRepositoryError(err)
	}

	kind := &domain.DictionaryKind{
		Slug:        slug,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		IsActive:    true,
	}
	if err := s.dictionaries.CreateKind(ctx, kind); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.dictionaries.FindKindByID(ctx, kind.ID)
}

func (s *DictionaryService) UpdateKind(
	ctx context.Context,
	input UpdateDictionaryKindInput,
) (*domain.DictionaryKind, error) {
	kind, err := s.dictionaries.FindKindByID(ctx, input.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 200 {
		return nil, invalid("название справочника обязательно и не должно превышать 200 символов")
	}
	kind.Name = name
	kind.Description = strings.TrimSpace(input.Description)
	if input.IsActive != nil {
		kind.IsActive = *input.IsActive
	}
	if err := s.dictionaries.UpdateKind(ctx, kind); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.dictionaries.FindKindByID(ctx, kind.ID)
}

func (s *DictionaryService) ListItems(
	ctx context.Context,
	kindID uint64,
) ([]domain.DictionaryItem, error) {
	if _, err := s.dictionaries.FindKindByID(ctx, kindID); err != nil {
		return nil, mapRepositoryError(err)
	}
	items, err := s.dictionaries.ListItems(ctx, kindID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return items, nil
}

func (s *DictionaryService) CreateItem(
	ctx context.Context,
	input CreateDictionaryItemInput,
) (*domain.DictionaryItem, error) {
	if _, err := s.dictionaries.FindKindByID(ctx, input.KindID); err != nil {
		return nil, mapRepositoryError(err)
	}
	value := strings.TrimSpace(input.Value)
	label := strings.TrimSpace(input.Label)
	if value == "" || len(value) > 200 {
		return nil, invalid("значение обязательно и не должно превышать 200 символов")
	}
	if label == "" || len(label) > 500 {
		return nil, invalid("название значения обязательно и не должно превышать 500 символов")
	}
	if err := s.ensureUniqueValue(ctx, input.KindID, value, nil); err != nil {
		return nil, err
	}
	if err := s.validateParent(ctx, nil, input.ParentID); err != nil {
		return nil, err
	}

	item := &domain.DictionaryItem{
		KindID:    input.KindID,
		ParentID:  input.ParentID,
		Value:     value,
		Label:     label,
		SortOrder: input.SortOrder,
		IsActive:  input.IsActive,
		Meta:      domain.JSONB([]byte(`{}`)),
	}
	if err := s.dictionaries.CreateItem(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.dictionaries.FindItemByID(ctx, item.ID)
}

func (s *DictionaryService) UpdateItem(
	ctx context.Context,
	input UpdateDictionaryItemInput,
) (*domain.DictionaryItem, error) {
	item, err := s.dictionaries.FindItemByID(ctx, input.ItemID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if item.KindID != input.KindID {
		return nil, ErrNotFound
	}

	if input.Value != nil {
		value := strings.TrimSpace(*input.Value)
		if value == "" || len(value) > 200 {
			return nil, invalid("значение обязательно и не должно превышать 200 символов")
		}
		if value != item.Value {
			if err := s.ensureUniqueValue(ctx, item.KindID, value, &item.ID); err != nil {
				return nil, err
			}
			item.Value = value
		}
	}
	if input.Label != nil {
		label := strings.TrimSpace(*input.Label)
		if label == "" || len(label) > 500 {
			return nil, invalid("название значения обязательно и не должно превышать 500 символов")
		}
		item.Label = label
	}
	if input.ParentIDSet {
		if err := s.validateParent(ctx, &item.ID, input.ParentID); err != nil {
			return nil, err
		}
		item.ParentID = input.ParentID
	}
	if input.SortOrder != nil {
		item.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		item.IsActive = *input.IsActive
	}
	if err := s.dictionaries.UpdateItem(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	return s.dictionaries.FindItemByID(ctx, item.ID)
}

func (s *DictionaryService) ensureUniqueValue(
	ctx context.Context,
	kindID uint64,
	value string,
	exceptID *uint64,
) error {
	existing, err := s.dictionaries.FindItemByValue(ctx, kindID, value)
	if err == nil && (exceptID == nil || existing.ID != *exceptID) {
		return conflict("значение %q уже существует в этом справочнике", value)
	}
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return mapRepositoryError(err)
	}
	return nil
}

func (s *DictionaryService) validateParent(
	ctx context.Context,
	itemID *uint64,
	parentID *uint64,
) error {
	if parentID == nil {
		return nil
	}
	if itemID != nil && *itemID == *parentID {
		return invalid("значение не может быть родителем самого себя")
	}
	parent, err := s.dictionaries.FindItemByID(ctx, *parentID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if itemID == nil {
		return nil
	}
	seen := map[uint64]bool{parent.ID: true}
	current := parent
	for current.ParentID != nil {
		if *current.ParentID == *itemID || seen[*current.ParentID] {
			return invalid("значение не может быть вложено в собственного потомка")
		}
		seen[*current.ParentID] = true
		current, err = s.dictionaries.FindItemByID(ctx, *current.ParentID)
		if err != nil {
			return mapRepositoryError(err)
		}
	}
	return nil
}
