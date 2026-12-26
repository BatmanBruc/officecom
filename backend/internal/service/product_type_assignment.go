package service

import (
	"context"
	"errors"
	"strings"

	"officecom/backend/internal/repository"
)

// ProductTypeAssignment — элемент результата классификации товара.
// При применении используется только Code; остальные поля являются
// информационными и не участвуют в поиске товара.
type ProductTypeAssignment struct {
	Code       string  `json:"code"`
	Name       string  `json:"name,omitempty"`
	CategoryID string  `json:"category_id,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Reason     string  `json:"reason,omitempty"`
}

// ProductTypeAssignmentResult — итог массового назначения типа.
type ProductTypeAssignmentResult struct {
	TypeCode  string `json:"type_code"`
	Requested int    `json:"requested"`
	Matched   int64  `json:"matched"`
	Updated   int64  `json:"updated"`
	NotFound  int64  `json:"not_found"`
}

// AssignProductTypeByCodes массово меняет тип товаров, найденных по коду
// номенклатуры (products.external_id). Тип задаётся отдельным кодом типа
// товара; category_id из входных элементов не используется.
func (s *ProductService) AssignProductTypeByCodes(
	ctx context.Context,
	typeCode string,
	assignments []ProductTypeAssignment,
) (ProductTypeAssignmentResult, error) {
	result := ProductTypeAssignmentResult{
		TypeCode: strings.TrimSpace(typeCode),
	}
	if result.TypeCode == "" {
		return result, invalid("не указан код типа товара")
	}

	productType, err := s.productTypes.FindTypeByCode(ctx, result.TypeCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return result, invalid("тип товара с кодом %q не найден", result.TypeCode)
		}
		return result, mapRepositoryError(err)
	}

	codes := make([]string, 0, len(assignments))
	seen := make(map[string]struct{}, len(assignments))
	for _, item := range assignments {
		code := strings.TrimSpace(item.Code)
		if code == "" {
			continue
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	result.Requested = len(codes)
	if len(codes) == 0 {
		return result, nil
	}

	matched, updated, err := s.products.AssignTypeByExternalIDs(
		ctx,
		codes,
		productType.ID,
	)
	if err != nil {
		return result, mapRepositoryError(err)
	}
	result.Matched = matched
	result.Updated = updated
	if notFound := int64(len(codes)) - matched; notFound > 0 {
		result.NotFound = notFound
	}
	return result, nil
}
