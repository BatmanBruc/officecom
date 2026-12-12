package service

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// BarcodeService генерирует внутренние EAN-13 штрихкоды.
type BarcodeService struct {
	db *gorm.DB
}

// NewBarcodeService создаёт сервис генерации штрихкодов.
func NewBarcodeService(db *gorm.DB) *BarcodeService {
	return &BarcodeService{db: db}
}

type barcodeKind struct {
	prefix   string
	sequence string
	tables   []string
}

var barcodeKinds = map[string]barcodeKind{
	"product": {
		prefix:   "20",
		sequence: "barcode_product_seq",
		tables:   []string{"products"},
	},
	"action": {
		prefix:   "21",
		sequence: "barcode_action_seq",
		tables:   []string{"actions"},
	},
	"cartridge": {
		prefix:   "24",
		sequence: "barcode_cartridge_seq",
		tables:   []string{"client_equipment", "equipment"},
	},
	"equipment": {
		prefix:   "24",
		sequence: "barcode_equipment_seq",
		tables:   []string{"equipment", "client_equipment"},
	},
}

// Generate создаёт новый EAN-13 для указанного типа сущности.
func (s *BarcodeService) Generate(ctx context.Context, entityType string) (string, string, error) {
	kindName := strings.ToLower(strings.TrimSpace(entityType))
	kind, ok := barcodeKinds[kindName]
	if !ok {
		return "", "", invalid("неизвестный тип штрихкода %q: ожидается product, action, cartridge или equipment", entityType)
	}

	for attempt := 0; attempt < 20; attempt++ {
		var sequence int64
		query := fmt.Sprintf("SELECT nextval('%s')", kind.sequence)
		if err := s.db.WithContext(ctx).Raw(query).Scan(&sequence).Error; err != nil {
			return "", "", err
		}
		base := fmt.Sprintf("%s%010d", kind.prefix, sequence)
		if len(base) != 12 {
			return "", "", fmt.Errorf("barcode sequence %s exhausted", kind.sequence)
		}
		code := base + string(rune('0'+ean13CheckDigit(base)))

		exists, err := s.barcodeExists(ctx, kind.tables, code)
		if err != nil {
			return "", "", err
		}
		if !exists {
			return code, kindName, nil
		}
	}

	return "", "", fmt.Errorf("не удалось сгенерировать уникальный штрихкод")
}

func (s *BarcodeService) barcodeExists(ctx context.Context, tables []string, code string) (bool, error) {
	for _, table := range tables {
		var exists bool
		query := fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s WHERE barcode = ?)", table)
		if err := s.db.WithContext(ctx).Raw(query, code).Scan(&exists).Error; err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

// ean13CheckDigit считает контрольную цифру для первых 12 цифр EAN-13.
func ean13CheckDigit(base string) int {
	sum := 0
	for index, char := range base {
		digit := int(char - '0')
		if index%2 == 0 {
			sum += digit
		} else {
			sum += digit * 3
		}
	}
	return (10 - (sum % 10)) % 10
}
