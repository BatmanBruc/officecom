package importer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

const nomenclatureClientTimeout = 60 * time.Second

var ErrNomenclatureImportInProgress = errors.New("загрузка номенклатуры уже выполняется")

type barcodeGenerator interface {
	Generate(ctx context.Context, entityType string) (string, string, error)
}

// NomenclatureImporter забирает номенклатуру с внешнего сервера по запросу.
type NomenclatureImporter struct {
	db       *gorm.DB
	url      string
	client   *http.Client
	log      *slog.Logger
	barcodes barcodeGenerator
	mu       sync.Mutex
}

func NewNomenclature(
	db *gorm.DB,
	url string,
	log *slog.Logger,
	barcodes barcodeGenerator,
) *NomenclatureImporter {
	if log == nil {
		log = slog.Default()
	}
	return &NomenclatureImporter{
		db:       db,
		url:      strings.TrimSpace(url),
		client:   &http.Client{Timeout: nomenclatureClientTimeout},
		log:      log,
		barcodes: barcodes,
	}
}

type nomenclatureItem struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Barcode   string  `json:"barcode"`
	GroupID   string  `json:"group_id"`
	GroupName string  `json:"group_name"`
	IsService bool    `json:"is_service"`
	Price     float64 `json:"price"`
}

type NomenclatureStats struct {
	Products int `json:"products"`
	Services int `json:"services"`
	Types    int `json:"types"`
	Skipped  int `json:"skipped"`
}

func (i *NomenclatureImporter) Import(ctx context.Context) (NomenclatureStats, error) {
	if !i.mu.TryLock() {
		return NomenclatureStats{}, ErrNomenclatureImportInProgress
	}
	defer i.mu.Unlock()

	stats, err := i.importOnce(ctx)
	if err != nil {
		i.log.Warn("upload nomenclature import failed", "url", i.url, "error", err)
	}
	return stats, err
}

func (i *NomenclatureImporter) importOnce(ctx context.Context) (NomenclatureStats, error) {
	if i.url == "" {
		return NomenclatureStats{}, errors.New("не задан адрес источника номенклатуры")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, i.url, nil)
	if err != nil {
		return NomenclatureStats{}, fmt.Errorf("не удалось сформировать запрос номенклатуры: %w", err)
	}

	response, err := i.client.Do(request)
	if err != nil {
		return NomenclatureStats{}, fmt.Errorf("не удалось запросить номенклатуру: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return NomenclatureStats{}, fmt.Errorf(
			"источник номенклатуры вернул статус %d",
			response.StatusCode,
		)
	}

	var raw json.RawMessage
	decoder := json.NewDecoder(io.LimitReader(response.Body, 50<<20))
	if err := decoder.Decode(&raw); err != nil {
		return NomenclatureStats{}, fmt.Errorf("не удалось разобрать JSON номенклатуры: %w", err)
	}

	items, err := parseNomenclaturePayload(raw)
	if err != nil {
		return NomenclatureStats{}, fmt.Errorf("некорректная структура номенклатуры: %w", err)
	}

	stats, err := i.importItems(ctx, items)
	if err != nil {
		return NomenclatureStats{}, fmt.Errorf("не удалось сохранить номенклатуру: %w", err)
	}
	i.log.Info(
		"upload nomenclature import completed",
		"products", stats.Products,
		"services", stats.Services,
		"types", stats.Types,
		"skipped", stats.Skipped,
	)
	return stats, nil
}

func parseNomenclaturePayload(raw json.RawMessage) ([]nomenclatureItem, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("пустой ответ")
	}

	switch trimmed[0] {
	case '[':
		var items []nomenclatureItem
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, err
		}
		return items, nil
	case '{':
		var wrapper struct {
			Items []nomenclatureItem `json:"items"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err == nil && wrapper.Items != nil {
			return wrapper.Items, nil
		}
		var item nomenclatureItem
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return nil, err
		}
		if item.Code == "" && item.Name == "" {
			return nil, fmt.Errorf("не найдена номенклатура в JSON")
		}
		return []nomenclatureItem{item}, nil
	default:
		return nil, fmt.Errorf("ожидался объект или массив номенклатуры")
	}
}

func (i *NomenclatureImporter) importItems(
	ctx context.Context,
	raw []nomenclatureItem,
) (NomenclatureStats, error) {
	var stats NomenclatureStats
	itemsByCode := make(map[string]nomenclatureItem, len(raw))
	order := make([]string, 0, len(raw))

	for _, item := range raw {
		item.Code = strings.TrimSpace(item.Code)
		item.Name = strings.TrimSpace(item.Name)
		if item.Code == "" || item.Name == "" {
			stats.Skipped++
			continue
		}
		if math.IsNaN(item.Price) || math.IsInf(item.Price, 0) || item.Price < 0 {
			stats.Skipped++
			continue
		}
		item.Name = truncateRunes(item.Name, 200)
		item.Barcode = strings.TrimSpace(item.Barcode)
		item.GroupID = strings.TrimSpace(item.GroupID)
		item.GroupName = strings.TrimSpace(item.GroupName)

		if _, exists := itemsByCode[item.Code]; !exists {
			order = append(order, item.Code)
		}
		itemsByCode[item.Code] = item
	}

	now := time.Now().UTC()
	err := i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existingTypes []domain.EquipmentType
		if err := tx.Find(&existingTypes).Error; err != nil {
			return err
		}
		typeByCode := make(map[string]*domain.EquipmentType, len(existingTypes))
		typeByExternalID := make(map[string]*domain.EquipmentType, len(existingTypes))
		for index := range existingTypes {
			item := &existingTypes[index]
			typeByCode[strings.ToLower(strings.TrimSpace(item.Code))] = item
			if externalID := strings.TrimSpace(item.ExternalID); externalID != "" {
				typeByExternalID[externalID] = item
			}
		}

		groupNames := make(map[string]string)
		for _, code := range order {
			item := itemsByCode[code]
			if item.IsService || item.GroupID == "" {
				continue
			}
			groupNames[item.GroupID] = item.GroupName
		}
		groupIDs := make([]string, 0, len(groupNames))
		for groupID := range groupNames {
			groupIDs = append(groupIDs, groupID)
		}
		sort.Strings(groupIDs)

		groupTypeIDs := make(map[string]uint64, len(groupIDs))
		for _, groupID := range groupIDs {
			groupName := groupNames[groupID]
			if groupName == "" {
				groupName = groupID
			}
			equipmentType := typeByCode[strings.ToLower(groupID)]
			if equipmentType == nil {
				equipmentType = typeByExternalID[groupID]
			}
			if equipmentType == nil {
				equipmentType = &domain.EquipmentType{
					Code:        groupID,
					Name:        groupName,
					Description: "",
					ExternalID:  groupID,
				}
				if err := tx.Create(equipmentType).Error; err != nil {
					return fmt.Errorf("create equipment type %q: %w", groupID, err)
				}
				typeByCode[strings.ToLower(groupID)] = equipmentType
				typeByExternalID[groupID] = equipmentType
				stats.Types++
			} else {
				updates := make(map[string]any)
				if groupName != "" && equipmentType.Name != groupName {
					updates["name"] = groupName
					equipmentType.Name = groupName
				}
				if strings.TrimSpace(equipmentType.ExternalID) == "" {
					updates["external_id"] = groupID
					equipmentType.ExternalID = groupID
				}
				if len(updates) > 0 {
					if err := tx.Model(&domain.EquipmentType{}).
						Where("id = ?", equipmentType.ID).
						Updates(updates).Error; err != nil {
						return fmt.Errorf("update equipment type %q: %w", groupID, err)
					}
				}
			}
			groupTypeIDs[groupID] = equipmentType.ID
		}

		var existingProducts []domain.Product
		if err := tx.Find(&existingProducts).Error; err != nil {
			return err
		}
		productByExternalID := make(map[string]*domain.Product, len(existingProducts))
		productByExternalBarcode := make(map[string]*domain.Product, len(existingProducts))
		usedInternalBarcodes := make(map[string]bool, len(existingProducts))
		for index := range existingProducts {
			product := &existingProducts[index]
			usedInternalBarcodes[product.Barcode] = true
			if externalID := strings.TrimSpace(product.ExternalID); externalID != "" {
				productByExternalID[externalID] = product
			}
			if externalBarcode := strings.TrimSpace(product.ExternalBarcode); externalBarcode != "" {
				productByExternalBarcode[externalBarcode] = product
			}
		}

		var existingServices []domain.Service
		if err := tx.Find(&existingServices).Error; err != nil {
			return err
		}
		serviceByExternalID := make(map[string]*domain.Service, len(existingServices))
		usedSlugs := make(map[string]bool, len(existingServices))
		for index := range existingServices {
			service := &existingServices[index]
			usedSlugs[service.Slug] = true
			if externalID := strings.TrimSpace(service.ExternalID); externalID != "" {
				serviceByExternalID[externalID] = service
			}
		}

		for _, code := range order {
			item := itemsByCode[code]
			price := roundPrice(item.Price)

			if item.IsService {
				service := serviceByExternalID[code]
				if service == nil {
					slug := uniqueServiceSlug(code, usedSlugs)
					service = &domain.Service{
						ID:           uuid.New(),
						Slug:         slug,
						Name:         item.Name,
						ExternalID:   code,
						BasePrice:    price,
						WithoutPrice: false,
						Currency:     "RUB",
						Options:      domain.ServiceOptions{},
						IsActive:     true,
					}
					if err := tx.Create(service).Error; err != nil {
						return fmt.Errorf("create service %q: %w", code, err)
					}
					serviceByExternalID[code] = service
					usedSlugs[slug] = true
				} else {
					updates := make(map[string]any)
					if service.Name != item.Name {
						updates["name"] = item.Name
						service.Name = item.Name
					}
					if service.BasePrice != price {
						updates["base_price"] = price
						service.BasePrice = price
					}
					if service.Currency != "RUB" {
						updates["currency"] = "RUB"
						service.Currency = "RUB"
					}
					if service.WithoutPrice {
						updates["without_price"] = false
						service.WithoutPrice = false
					}
					if !service.IsActive {
						updates["is_active"] = true
						service.IsActive = true
					}
					if len(updates) > 0 {
						updates["updated_at"] = now
						if err := tx.Model(&domain.Service{}).
							Where("id = ?", service.ID).
							Updates(updates).Error; err != nil {
							return fmt.Errorf("update service %q: %w", code, err)
						}
					}
				}
				stats.Services++
				continue
			}

			product := productByExternalID[code]
			if product == nil && item.Barcode != "" {
				candidate := productByExternalBarcode[item.Barcode]
				if candidate != nil &&
					(candidate.ExternalID == "" || candidate.ExternalID == code) {
					product = candidate
				}
			}

			var productTypeID *uint64
			if item.GroupID != "" {
				if typeID, ok := groupTypeIDs[item.GroupID]; ok {
					value := typeID
					productTypeID = &value
				}
			}

			if product != nil {
				updates := make(map[string]any)
				if product.Name != item.Name {
					updates["name"] = item.Name
					product.Name = item.Name
				}
				if product.Price != price {
					updates["price"] = price
					product.Price = price
				}
				if product.ExternalBarcode != item.Barcode {
					updates["external_barcode"] = item.Barcode
					product.ExternalBarcode = item.Barcode
				}
				if product.ExternalID != code {
					updates["external_id"] = code
					product.ExternalID = code
				}
				if productTypeID != nil && product.ProductTypeID == nil {
					updates["product_type_id"] = *productTypeID
					product.ProductTypeID = productTypeID
				}
				if len(updates) > 0 {
					updates["updated_at"] = now
					if err := tx.Model(&domain.Product{}).
						Where("id = ?", product.ID).
						Updates(updates).Error; err != nil {
						return fmt.Errorf("update product %q: %w", code, err)
					}
				}
				productByExternalID[code] = product
				if item.Barcode != "" {
					productByExternalBarcode[item.Barcode] = product
				}
				stats.Products++
				continue
			}

			internalBarcode := ""
			if item.Barcode != "" &&
				domain.IsValidEAN13WithPrefix(item.Barcode, "20") &&
				!usedInternalBarcodes[item.Barcode] {
				internalBarcode = item.Barcode
			}
			if internalBarcode == "" {
				if i.barcodes == nil {
					return fmt.Errorf("генератор штрихкодов не настроен")
				}
				generated, _, err := i.barcodes.Generate(ctx, "product")
				if err != nil {
					return fmt.Errorf("generate barcode for product %q: %w", code, err)
				}
				internalBarcode = generated
			}
			usedInternalBarcodes[internalBarcode] = true

			product = &domain.Product{
				ID:              uuid.New(),
				Barcode:         internalBarcode,
				Name:            item.Name,
				Price:           price,
				Unit:            "шт",
				ExternalID:      code,
				ExternalBarcode: item.Barcode,
				ProductTypeID:   productTypeID,
				Attributes:      domain.JSONB([]byte(`{}`)),
			}
			if err := tx.Create(product).Error; err != nil {
				return fmt.Errorf("create product %q: %w", code, err)
			}
			productByExternalID[code] = product
			if item.Barcode != "" {
				productByExternalBarcode[item.Barcode] = product
			}
			stats.Products++
		}

		return nil
	})
	return stats, err
}

func roundPrice(value float64) float64 {
	return math.Round(value*100) / 100
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func uniqueServiceSlug(code string, used map[string]bool) string {
	base := strings.ToLower(strings.TrimSpace(code))
	var builder strings.Builder
	for _, char := range base {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '-' || char == '_':
			builder.WriteRune(char)
		default:
			builder.WriteRune('-')
		}
	}
	value := strings.Trim(builder.String(), "-_")
	if value == "" {
		value = "item"
	}
	value = "1c-" + value
	if len(value) > 70 {
		value = value[:70]
	}

	candidate := value
	for index := 2; used[candidate]; index++ {
		candidate = fmt.Sprintf("%s-%d", value, index)
	}
	used[candidate] = true
	return candidate
}
